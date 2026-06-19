package realtime

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cbt-be/internal/auth"
	"cbt-be/internal/domain"
	"github.com/gorilla/websocket"
)

func TestHubRoutesSignalingOnlyWithinSession(t *testing.T) {
	hub := NewHub("http://test", nil)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role := domain.Role(r.URL.Query().Get("role"))
		userID := int64(3)
		if role == domain.RoleGuru {
			userID = 2
		}
		hub.ServeHTTP(w, r, auth.StreamClaims{UserID: userID, TeacherID: 1, SessionID: 11, ExamID: 5, Role: role, Expires: time.Now().Add(time.Minute).Unix()})
	}))
	defer server.Close()
	dial := func(role domain.Role) *websocket.Conn {
		u := "ws" + strings.TrimPrefix(server.URL, "http") + "?role=" + string(role)
		header := http.Header{"Origin": {"http://test"}}
		conn, _, err := websocket.DefaultDialer.Dial(u, header)
		if err != nil {
			t.Fatal(err)
		}
		return conn
	}
	student := dial(domain.RoleSiswa)
	defer student.Close()
	proctor := dial(domain.RoleGuru)
	defer proctor.Close()
	payload, _ := json.Marshal(map[string]any{"sdp": "offer"})
	if err := proctor.WriteJSON(Message{Type: "webrtc.offer", Payload: payload}); err != nil {
		t.Fatal(err)
	}
	_ = student.SetReadDeadline(time.Now().Add(time.Second))
	var received Message
	if err := student.ReadJSON(&received); err != nil {
		t.Fatal(err)
	}
	if received.Type != "webrtc.offer" || received.SessionID != 11 || received.ExamID != 5 {
		t.Fatalf("unexpected message: %+v", received)
	}
}

func TestViewerReservation(t *testing.T) {
	hub := NewHub("", nil)
	if err := hub.RequestViewer(1, 10); err != nil {
		t.Fatal(err)
	}
	if err := hub.RequestViewer(1, 11); err == nil {
		t.Fatal("expected conflict")
	}
	hub.ReleaseViewer(1, 10)
	if err := hub.RequestViewer(1, 11); err != nil {
		t.Fatal(err)
	}
}
