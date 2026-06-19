package store

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"cbt-be/internal/domain"
)

func (s *MySQLStore) CreateViolation(userID, sessionID int64, violation domain.Violation, now time.Time) (domain.Violation, error) {
	violation.Type = strings.TrimSpace(violation.Type)
	violation.Message = strings.TrimSpace(violation.Message)
	if violation.Type == "" || violation.Message == "" {
		return domain.Violation{}, ErrInvalidReference
	}
	tx, err := s.db.Begin()
	if err != nil {
		return domain.Violation{}, err
	}
	defer tx.Rollback()

	var examID int64
	var status string
	var limit int
	err = tx.QueryRow(`
		SELECT sess.exam_id,sess.status,e.violation_limit
		FROM exam_sessions sess
		JOIN students st ON st.id=sess.student_id
		JOIN exams e ON e.id=sess.exam_id
		WHERE sess.id=? AND st.user_id=? FOR UPDATE`, sessionID, userID).Scan(&examID, &status, &limit)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Violation{}, ErrForbidden
	}
	if err != nil {
		return domain.Violation{}, err
	}
	if status != "active" {
		return domain.Violation{}, ErrSessionClosed
	}
	result, err := tx.Exec(`INSERT INTO violations(session_id,type,message,created_at) VALUES(?,?,?,?)`, sessionID, violation.Type, violation.Message, now)
	if err != nil {
		return domain.Violation{}, err
	}
	violation.ID, _ = result.LastInsertId()
	violation.SessionID = sessionID
	violation.CreatedAt = now
	if _, err = tx.Exec(`INSERT INTO exam_logs(session_id,event,payload,created_at) VALUES(?,?,JSON_OBJECT('message',?),?)`, sessionID, violation.Type, violation.Message, now); err != nil {
		return domain.Violation{}, err
	}

	var count int
	if err = tx.QueryRow(`SELECT COUNT(*) FROM violations WHERE session_id=?`, sessionID).Scan(&count); err != nil {
		return domain.Violation{}, err
	}
	if limit > 0 && count >= limit {
		if _, err = tx.Exec(`UPDATE exam_sessions SET status='locked',locked_at=? WHERE id=? AND status='active'`, now, sessionID); err != nil {
			return domain.Violation{}, err
		}
		if _, err = tx.Exec(`INSERT INTO exam_logs(session_id,event,payload,created_at) VALUES(?,'auto_lock',JSON_OBJECT('violation_count',?,'violation_limit',?),?)`, sessionID, count, limit, now); err != nil {
			return domain.Violation{}, err
		}
		if _, err = tx.Exec(`INSERT INTO audit_logs(user_id,action,payload,created_at) VALUES(NULL,'proctoring.auto_lock',JSON_OBJECT('session_id',?,'exam_id',?,'violation_count',?,'violation_limit',?),?)`, sessionID, examID, count, limit, now); err != nil {
			return domain.Violation{}, err
		}
	}
	return violation, tx.Commit()
}

func (s *MySQLStore) CreateSnapshot(userID, sessionID int64, snapshot domain.ProctoringSnapshot, now time.Time) (domain.ProctoringSnapshot, error) {
	var status string
	err := s.db.QueryRow(`
		SELECT sess.status FROM exam_sessions sess
		JOIN students st ON st.id=sess.student_id
		WHERE sess.id=? AND st.user_id=?`, sessionID, userID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ProctoringSnapshot{}, ErrForbidden
	}
	if err != nil {
		return domain.ProctoringSnapshot{}, err
	}
	if status != "active" {
		return domain.ProctoringSnapshot{}, ErrSessionClosed
	}
	result, err := s.db.Exec(`INSERT INTO proctoring_snapshots(session_id,file_path,original_name,content_type,size_bytes,created_at) VALUES(?,?,?,?,?,?)`, sessionID, snapshot.FilePath, snapshot.OriginalName, snapshot.ContentType, snapshot.SizeBytes, now)
	if err != nil {
		return domain.ProctoringSnapshot{}, err
	}
	snapshot.ID, _ = result.LastInsertId()
	snapshot.SessionID = sessionID
	snapshot.CreatedAt = now
	_, _ = s.db.Exec(`INSERT INTO exam_logs(session_id,event,payload,created_at) VALUES(?,'snapshot',JSON_OBJECT('snapshot_id',?,'size_bytes',?),?)`, sessionID, snapshot.ID, snapshot.SizeBytes, now)
	return snapshot, nil
}

func (s *MySQLStore) MonitoringSnapshots(userID, sessionID int64) ([]domain.ProctoringSnapshot, error) {
	if _, _, err := s.monitoringActionContext(userID, sessionID); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT id,session_id,file_path,original_name,content_type,size_bytes,created_at FROM proctoring_snapshots WHERE session_id=? ORDER BY created_at DESC`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.ProctoringSnapshot
	for rows.Next() {
		var item domain.ProctoringSnapshot
		if err := rows.Scan(&item.ID, &item.SessionID, &item.FilePath, &item.OriginalName, &item.ContentType, &item.SizeBytes, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
