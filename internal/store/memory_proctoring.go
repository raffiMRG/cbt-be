package store

import (
	"strings"
	"time"

	"cbt-be/internal/domain"
)

func (s *MemoryStore) CreateViolation(userID, sessionID int64, violation domain.Violation, now time.Time) (domain.Violation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	violation.Type = strings.TrimSpace(violation.Type)
	violation.Message = strings.TrimSpace(violation.Message)
	if violation.Type == "" || violation.Message == "" {
		return domain.Violation{}, ErrInvalidReference
	}
	sessionIndex := -1
	for index := range s.studentExamSessions {
		if s.studentExamSessions[index].ID == sessionID {
			sessionIndex = index
			break
		}
	}
	studentID, ok := s.memoryStudentID(userID)
	if !ok || sessionIndex < 0 || s.studentExamSessions[sessionIndex].StudentID != studentID {
		return domain.Violation{}, ErrForbidden
	}
	if s.studentExamSessions[sessionIndex].Status != "active" {
		return domain.Violation{}, ErrSessionClosed
	}
	violation.ID = int64(len(s.violations) + 1)
	violation.SessionID = sessionID
	violation.CreatedAt = now
	s.violations = append(s.violations, violation)
	limit := 3
	for _, exam := range s.exams {
		if exam.ID == s.studentExamSessions[sessionIndex].ExamID && exam.ViolationLimit > 0 {
			limit = exam.ViolationLimit
		}
	}
	count := 0
	for _, item := range s.violations {
		if item.SessionID == sessionID {
			count++
		}
	}
	if count >= limit {
		s.studentExamSessions[sessionIndex].Status = "locked"
	}
	return violation, nil
}

func (s *MemoryStore) CreateSnapshot(userID, sessionID int64, snapshot domain.ProctoringSnapshot, now time.Time) (domain.ProctoringSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	studentID, ok := s.memoryStudentID(userID)
	if !ok {
		return domain.ProctoringSnapshot{}, ErrForbidden
	}
	for _, session := range s.studentExamSessions {
		if session.ID != sessionID {
			continue
		}
		if session.StudentID != studentID {
			return domain.ProctoringSnapshot{}, ErrForbidden
		}
		if session.Status != "active" {
			return domain.ProctoringSnapshot{}, ErrSessionClosed
		}
		snapshot.ID = int64(len(s.snapshots) + 1)
		snapshot.SessionID = sessionID
		snapshot.CreatedAt = now
		s.snapshots = append(s.snapshots, snapshot)
		return snapshot, nil
	}
	return domain.ProctoringSnapshot{}, ErrForbidden
}

func (s *MemoryStore) MonitoringSnapshots(userID, sessionID int64) ([]domain.ProctoringSnapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if userID != 2 {
		return nil, ErrForbidden
	}
	var result []domain.ProctoringSnapshot
	for index := len(s.snapshots) - 1; index >= 0; index-- {
		if s.snapshots[index].SessionID == sessionID {
			result = append(result, s.snapshots[index])
		}
	}
	return result, nil
}
