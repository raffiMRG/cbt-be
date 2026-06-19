package domain

import "time"

type StreamStatus string

const (
	StreamIdle               StreamStatus = "idle"
	StreamPermissionRequired StreamStatus = "permission_required"
	StreamStarting           StreamStatus = "starting"
	StreamLive               StreamStatus = "live"
	StreamReconnecting       StreamStatus = "reconnecting"
	StreamStopped            StreamStatus = "stopped"
	StreamDenied             StreamStatus = "denied"
	StreamFailed             StreamStatus = "failed"
)

type ProctoringStream struct {
	ID              int64        `json:"id"`
	SessionID       int64        `json:"session_id"`
	ExamID          int64        `json:"exam_id"`
	StudentID       int64        `json:"student_id"`
	StudentName     string       `json:"student_name,omitempty"`
	StudentNIS      string       `json:"student_nis,omitempty"`
	Status          StreamStatus `json:"status"`
	QualityProfile  string       `json:"quality_profile"`
	StartedAt       *time.Time   `json:"started_at,omitempty"`
	EndedAt         *time.Time   `json:"ended_at,omitempty"`
	LastHeartbeatAt *time.Time   `json:"last_heartbeat_at,omitempty"`
	ViewerTeacherID *int64       `json:"viewer_teacher_id,omitempty"`
	ConnectionID    string       `json:"connection_id,omitempty"`
	StopReason      string       `json:"stop_reason,omitempty"`
}

type ProctoringStreamEvent struct {
	ID        int64          `json:"id"`
	StreamID  *int64         `json:"stream_id,omitempty"`
	SessionID int64          `json:"session_id"`
	Event     string         `json:"event"`
	Payload   map[string]any `json:"payload,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

type StreamAccess struct {
	UserID    int64 `json:"user_id"`
	TeacherID int64 `json:"teacher_id,omitempty"`
	SessionID int64 `json:"session_id"`
	ExamID    int64 `json:"exam_id"`
}

type ICEConfiguration struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

type StreamTokenResponse struct {
	Token          string             `json:"token"`
	WebSocketURL   string             `json:"websocket_url"`
	ICE            []ICEConfiguration `json:"ice_servers"`
	ExpiresAt      time.Time          `json:"expires_at"`
	QualityProfile string             `json:"quality_profile"`
}
