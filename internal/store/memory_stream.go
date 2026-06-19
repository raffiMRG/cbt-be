package store

import (
	"time"

	"cbt-be/internal/domain"
)

func (s *MemoryStore) StudentStreamAccess(userID, sessionID int64) (domain.StreamAccess, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	studentID, ok := s.memoryStudentID(userID)
	if !ok {
		return domain.StreamAccess{}, ErrForbidden
	}
	for _, session := range s.studentExamSessions {
		if session.ID == sessionID {
			if session.StudentID != studentID {
				return domain.StreamAccess{}, ErrForbidden
			}
			if session.Status != "active" {
				return domain.StreamAccess{}, ErrSessionClosed
			}
			return domain.StreamAccess{UserID: userID, SessionID: sessionID, ExamID: session.ExamID}, nil
		}
	}
	return domain.StreamAccess{}, ErrForbidden
}
func (s *MemoryStore) ProctorStreamAccess(userID, sessionID int64) (domain.StreamAccess, error) {
	if userID != 2 {
		return domain.StreamAccess{}, ErrForbidden
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, session := range s.studentExamSessions {
		if session.ID == sessionID {
			return domain.StreamAccess{UserID: userID, TeacherID: 1, SessionID: sessionID, ExamID: session.ExamID}, nil
		}
	}
	for _, session := range s.sessions {
		if session.ID == sessionID {
			return domain.StreamAccess{UserID: userID, TeacherID: 1, SessionID: sessionID, ExamID: session.ExamID}, nil
		}
	}
	return domain.StreamAccess{}, ErrForbidden
}
func (s *MemoryStore) SetStreamStatus(access domain.StreamAccess, stream domain.ProctoringStream, event string, payload map[string]any, now time.Time) (domain.ProctoringStream, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	stream.ID = access.SessionID
	stream.SessionID = access.SessionID
	stream.ExamID = access.ExamID
	if stream.Status == "" {
		stream.Status = domain.StreamIdle
	}
	if stream.QualityProfile == "" {
		stream.QualityProfile = "gallery-low"
	}
	v := now
	stream.LastHeartbeatAt = &v
	if stream.Status == domain.StreamLive || stream.Status == domain.StreamStarting {
		stream.StartedAt = &v
	}
	if stream.Status == domain.StreamStopped || stream.Status == domain.StreamDenied || stream.Status == domain.StreamFailed {
		stream.EndedAt = &v
	}
	if access.TeacherID > 0 {
		x := access.TeacherID
		stream.ViewerTeacherID = &x
	}
	s.streams[access.SessionID] = stream
	if event != "" {
		id := int64(len(s.streamEvents) + 1)
		sid := stream.ID
		s.streamEvents = append(s.streamEvents, domain.ProctoringStreamEvent{ID: id, StreamID: &sid, SessionID: access.SessionID, Event: event, Payload: payload, CreatedAt: now})
	}
	return stream, nil
}
func (s *MemoryStore) MonitoringStream(userID, sessionID int64) (domain.ProctoringStream, error) {
	if _, err := s.ProctorStreamAccess(userID, sessionID); err != nil {
		return domain.ProctoringStream{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if item, ok := s.streams[sessionID]; ok {
		return item, nil
	}
	return domain.ProctoringStream{SessionID: sessionID, Status: domain.StreamIdle, QualityProfile: "gallery-low"}, nil
}
func (s *MemoryStore) MonitoringExamStreams(userID, examID int64) ([]domain.ProctoringStream, error) {
	if userID != 2 {
		return nil, ErrForbidden
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []domain.ProctoringStream
	for _, session := range s.studentExamSessions {
		if session.ExamID == examID {
			item := s.streams[session.ID]
			item.SessionID = session.ID
			item.ExamID = examID
			if item.Status == "" {
				item.Status = domain.StreamIdle
				item.QualityProfile = "gallery-low"
			}
			result = append(result, item)
		}
	}
	return result, nil
}
func (s *MemoryStore) MonitoringStreamEvents(userID, sessionID int64) ([]domain.ProctoringStreamEvent, error) {
	if _, err := s.ProctorStreamAccess(userID, sessionID); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []domain.ProctoringStreamEvent
	for i := len(s.streamEvents) - 1; i >= 0; i-- {
		if s.streamEvents[i].SessionID == sessionID {
			result = append(result, s.streamEvents[i])
		}
	}
	return result, nil
}
