package realtime

import (
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"cbt-be/internal/auth"
	"cbt-be/internal/domain"
	"github.com/gorilla/websocket"
)

type Message struct {
	Type      string          `json:"type"`
	SessionID int64           `json:"session_id"`
	ExamID    int64           `json:"exam_id"`
	MessageID string          `json:"message_id,omitempty"`
	SentAt    string          `json:"sent_at,omitempty"`
	Payload   json.RawMessage `json:"payload,omitempty"`
}
type Client struct {
	claims    auth.StreamClaims
	conn      *websocket.Conn
	send      chan []byte
	closed    chan struct{}
	lastEvent string
}
type EventHandler func(auth.StreamClaims, Message)
type Hub struct {
	mu                sync.RWMutex
	students          map[int64]*Client
	proctors          map[int64]map[int64]*Client
	viewers           map[int64]int64
	handler           EventHandler
	allowedOrigin     string
	disconnectHandler func(auth.StreamClaims)
}

func NewHub(origin string, handler EventHandler) *Hub {
	return &Hub{students: map[int64]*Client{}, proctors: map[int64]map[int64]*Client{}, viewers: map[int64]int64{}, handler: handler, allowedOrigin: origin}
}
func (h *Hub) SetDisconnectHandler(handler func(auth.StreamClaims)) { h.disconnectHandler = handler }
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request, claims auth.StreamClaims) {
	up := websocket.Upgrader{ReadBufferSize: 4096, WriteBufferSize: 4096, CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		return origin == "" || origin == h.allowedOrigin
	}}
	conn, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := &Client{claims: claims, conn: conn, send: make(chan []byte, 64), closed: make(chan struct{})}
	h.register(client)
	go client.writeLoop()
	client.readLoop(h)
	h.unregister(client)
}
func (h *Hub) register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c.claims.Role == domain.RoleSiswa {
		if old := h.students[c.claims.SessionID]; old != nil {
			old.close()
		}
		h.students[c.claims.SessionID] = c
	} else {
		if h.proctors[c.claims.ExamID] == nil {
			h.proctors[c.claims.ExamID] = map[int64]*Client{}
		}
		if old := h.proctors[c.claims.ExamID][c.claims.SessionID]; old != nil {
			old.close()
		}
		h.proctors[c.claims.ExamID][c.claims.SessionID] = c
	}
}
func (h *Hub) unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c.claims.Role == domain.RoleSiswa {
		if h.students[c.claims.SessionID] == c {
			delete(h.students, c.claims.SessionID)
			if h.disconnectHandler != nil && c.lastEvent != "stream.stopped" && c.lastEvent != "stream.failed" && c.lastEvent != "stream.denied" {
				go h.disconnectHandler(c.claims)
			}
		}
	} else if clients := h.proctors[c.claims.ExamID]; clients != nil {
		if clients[c.claims.SessionID] == c {
			delete(clients, c.claims.SessionID)
		}
		if h.viewers[c.claims.SessionID] == c.claims.UserID {
			delete(h.viewers, c.claims.SessionID)
		}
	}
	c.close()
}
func (c *Client) close() {
	select {
	case <-c.closed:
	default:
		close(c.closed)
		_ = c.conn.Close()
	}
}
func (c *Client) readLoop(h *Hub) {
	defer c.close()
	c.conn.SetReadLimit(128 * 1024)
	_ = c.conn.SetReadDeadline(time.Now().Add(45 * time.Second))
	c.conn.SetPongHandler(func(string) error { return c.conn.SetReadDeadline(time.Now().Add(45 * time.Second)) })
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var msg Message
		if json.Unmarshal(data, &msg) != nil || msg.Type == "" {
			continue
		}
		msg.SessionID = c.claims.SessionID
		if c.claims.Role != domain.RoleSiswa && msg.SessionID == 0 {
			continue
		}
		msg.ExamID = c.claims.ExamID
		if !allowed(c.claims.Role, msg.Type) {
			continue
		}
		c.lastEvent = msg.Type
		normalized, _ := json.Marshal(msg)
		if h.handler != nil {
			h.handler(c.claims, msg)
		}
		if c.claims.Role == domain.RoleSiswa {
			h.sendProctors(c.claims.ExamID, c.claims.SessionID, normalized)
		} else {
			h.sendStudent(msg.SessionID, normalized)
		}
	}
}
func (c *Client) writeLoop() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case data := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if c.conn.WriteMessage(websocket.TextMessage, data) != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if c.conn.WriteMessage(websocket.PingMessage, nil) != nil {
				return
			}
		case <-c.closed:
			return
		}
	}
}
func allowed(role domain.Role, event string) bool {
	if role == domain.RoleSiswa {
		switch event {
		case "session.heartbeat", "stream.permission_required", "stream.started", "stream.live", "stream.reconnecting", "stream.stopped", "stream.failed", "stream.denied", "webrtc.answer", "webrtc.ice_candidate":
			return true
		}
	} else {
		switch event {
		case "stream.requested", "stream.stop", "stream.quality", "webrtc.offer", "webrtc.ice_candidate":
			return true
		}
	}
	return false
}
func (h *Hub) sendStudent(sessionID int64, data []byte) error {
	h.mu.RLock()
	client := h.students[sessionID]
	h.mu.RUnlock()
	if client == nil {
		return errors.New("student offline")
	}
	select {
	case client.send <- data:
		return nil
	default:
		return errors.New("student send queue full")
	}
}
func (h *Hub) sendProctors(examID, sessionID int64, data []byte) {
	h.mu.RLock()
	client := h.proctors[examID][sessionID]
	h.mu.RUnlock()
	if client != nil {
		select {
		case client.send <- data:
		default:
		}
	}
}
func (h *Hub) RequestViewer(sessionID, userID int64) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if viewer := h.viewers[sessionID]; viewer != 0 && viewer != userID {
		return errors.New("stream already viewed")
	}
	h.viewers[sessionID] = userID
	return nil
}
func (h *Hub) ReleaseViewer(sessionID, userID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.viewers[sessionID] == userID {
		delete(h.viewers, sessionID)
	}
}
func (h *Hub) SendStudentMessage(sessionID int64, msg Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return h.sendStudent(sessionID, data)
}
