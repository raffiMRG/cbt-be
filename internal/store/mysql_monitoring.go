package store

import (
	"database/sql"
	"errors"
	"math"
	"strings"
	"time"

	"cbt-be/internal/domain"
)

func (s *MySQLStore) MonitoringExams(userID int64) ([]domain.MonitoringExam, error) {
	rows, err := s.db.Query(`
		SELECT e.id,e.title,su.name,c.name,es.starts_at,es.ends_at,
		       COUNT(DISTINCT ep.student_id),
		       COUNT(DISTINCT CASE WHEN sess.status='active' THEN sess.id END),
		       COUNT(DISTINCT CASE WHEN sess.status IN ('submitted','expired') THEN sess.id END)
		FROM teachers t
		JOIN exam_proctors xp ON xp.teacher_id=t.id
		JOIN exams e ON e.id=xp.exam_id
		JOIN subjects su ON su.id=e.subject_id
		JOIN classes c ON c.id=e.class_id
		JOIN exam_schedules es ON es.exam_id=e.id
		LEFT JOIN exam_participants ep ON ep.exam_id=e.id
		LEFT JOIN exam_sessions sess ON sess.exam_id=e.id AND sess.student_id=ep.student_id
		WHERE t.user_id=?
		GROUP BY e.id,e.title,su.name,c.name,es.starts_at,es.ends_at
		ORDER BY es.starts_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.MonitoringExam
	for rows.Next() {
		var item domain.MonitoringExam
		if err := rows.Scan(&item.ID, &item.Title, &item.Subject, &item.ClassName, &item.StartsAt, &item.EndsAt, &item.ParticipantCount, &item.ActiveCount, &item.DoneCount); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *MySQLStore) MonitoringSessions(userID, examID int64, now time.Time) ([]domain.MonitoringSession, error) {
	if err := s.ensureProctorAccess(userID, examID); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`
		SELECT COALESCE(sess.id,0),e.id,e.title,st.id,u.name,st.nis,
		       COALESCE(sess.status,''),sess.locked_at,COALESCE(sess.is_flagged,FALSE),
		       sess.last_seen_at,sess.started_at,sess.submitted_at,
		       (SELECT COUNT(*) FROM exam_questions eq WHERE eq.exam_id=e.id),
		       (SELECT COUNT(*) FROM student_answers sa WHERE sa.session_id=sess.id AND COALESCE(sa.answer,'')<>''),
		       (SELECT COUNT(*) FROM violations v WHERE v.session_id=sess.id),
		       (SELECT COUNT(*) FROM warnings w WHERE w.session_id=sess.id),
		       COALESCE((SELECT w.message FROM warnings w WHERE w.session_id=sess.id ORDER BY w.id DESC LIMIT 1),'')
		FROM exam_participants ep
		JOIN exams e ON e.id=ep.exam_id
		JOIN students st ON st.id=ep.student_id
		JOIN users u ON u.id=st.user_id
		LEFT JOIN exam_sessions sess ON sess.id=(SELECT MAX(x.id) FROM exam_sessions x WHERE x.exam_id=e.id AND x.student_id=st.id)
		WHERE e.id=? ORDER BY u.name`, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.MonitoringSession
	for rows.Next() {
		var item domain.MonitoringSession
		var rawStatus string
		var lockedAt, lastSeen, started, submitted sql.NullTime
		if err := rows.Scan(&item.ID, &item.ExamID, &item.ExamTitle, &item.StudentID, &item.StudentName, &item.StudentNIS, &rawStatus, &lockedAt, &item.IsFlagged, &lastSeen, &started, &submitted, &item.QuestionCount, &item.AnsweredCount, &item.ViolationCount, &item.WarningCount, &item.LastWarning); err != nil {
			return nil, err
		}
		item.Status = monitoringStatus(rawStatus, lockedAt.Valid, lastSeen, now)
		if item.QuestionCount > 0 {
			item.Progress = math.Round(float64(item.AnsweredCount)/float64(item.QuestionCount)*10000) / 100
		}
		if lastSeen.Valid {
			v := lastSeen.Time
			item.LastSeenAt = &v
		}
		if started.Valid {
			v := started.Time
			item.StartedAt = &v
		}
		if submitted.Valid {
			v := submitted.Time
			item.SubmittedAt = &v
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func monitoringStatus(raw string, locked bool, lastSeen sql.NullTime, now time.Time) domain.ParticipantStatus {
	if raw == "submitted" || raw == "expired" {
		return domain.ParticipantDone
	}
	if locked || raw == "locked" {
		return domain.ParticipantLocked
	}
	if raw != "active" || !lastSeen.Valid {
		return domain.ParticipantOffline
	}
	age := now.Sub(lastSeen.Time)
	if age <= 30*time.Second {
		return domain.ParticipantWorking
	}
	if age <= 90*time.Second {
		return domain.ParticipantOnline
	}
	return domain.ParticipantOffline
}

func (s *MySQLStore) SendMonitoringWarning(userID, sessionID int64, message string, now time.Time) error {
	message = strings.TrimSpace(message)
	if message == "" {
		return ErrInvalidReference
	}
	teacherID, examID, err := s.monitoringActionContext(userID, sessionID)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`INSERT INTO warnings(session_id,teacher_id,message,created_at) VALUES(?,?,?,?)`, sessionID, teacherID, message, now); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT INTO exam_logs(session_id,event,payload) VALUES(?,'warning',JSON_OBJECT('message',?,'teacher_id',?))`, sessionID, message, teacherID); err != nil {
		return err
	}
	if err = s.insertMonitoringAudit(tx, userID, "monitoring.warning", sessionID, examID, message); err != nil {
		return err
	}
	return tx.Commit()
}
func (s *MySQLStore) UnlockMonitoringSession(userID, sessionID int64, now time.Time) error {
	return s.updateMonitoringSession(userID, sessionID, "unlock", now)
}
func (s *MySQLStore) ForceSubmitMonitoringSession(userID, sessionID int64, now time.Time) error {
	return s.updateMonitoringSession(userID, sessionID, "force_submit", now)
}
func (s *MySQLStore) FlagMonitoringSession(userID, sessionID int64, flagged bool, now time.Time) error {
	_, examID, err := s.monitoringActionContext(userID, sessionID)
	if err != nil {
		return err
	}
	result, err := s.db.Exec(`UPDATE exam_sessions SET is_flagged=? WHERE id=?`, flagged, sessionID)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	_, _ = s.db.Exec(`INSERT INTO exam_logs(session_id,event,payload) VALUES(?,'flag',JSON_OBJECT('flagged',?))`, sessionID, flagged)
	_, err = s.db.Exec(`INSERT INTO audit_logs(user_id,action,payload) VALUES(?,'monitoring.flag',JSON_OBJECT('session_id',?,'exam_id',?,'flagged',?))`, userID, sessionID, examID, flagged)
	return err
}
func (s *MySQLStore) updateMonitoringSession(userID, sessionID int64, action string, now time.Time) error {
	_, examID, err := s.monitoringActionContext(userID, sessionID)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var result sql.Result
	if action == "unlock" {
		result, err = tx.Exec(`UPDATE exam_sessions SET status='active',locked_at=NULL,last_seen_at=? WHERE id=? AND (status='locked' OR locked_at IS NOT NULL)`, now, sessionID)
	} else {
		result, err = tx.Exec(`UPDATE exam_sessions SET status='submitted',submitted_at=?,last_seen_at=? WHERE id=? AND status NOT IN ('submitted','expired')`, now, now, sessionID)
	}
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return ErrSessionClosed
	}
	if _, err = tx.Exec(`INSERT INTO exam_logs(session_id,event) VALUES(?,?)`, sessionID, action); err != nil {
		return err
	}
	if err = s.insertMonitoringAudit(tx, userID, "monitoring."+action, sessionID, examID, ""); err != nil {
		return err
	}
	return tx.Commit()
}
func (s *MySQLStore) MonitoringViolations(userID, sessionID int64) ([]domain.Violation, error) {
	if _, _, err := s.monitoringActionContext(userID, sessionID); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT id,session_id,type,message,created_at FROM violations WHERE session_id=? ORDER BY created_at DESC`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.Violation
	for rows.Next() {
		var v domain.Violation
		if err := rows.Scan(&v.ID, &v.SessionID, &v.Type, &v.Message, &v.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
func (s *MySQLStore) ensureProctorAccess(userID, examID int64) error {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM teachers t JOIN exam_proctors ep ON ep.teacher_id=t.id WHERE t.user_id=? AND ep.exam_id=?`, userID, examID).Scan(&n)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrForbidden
	}
	return nil
}
func (s *MySQLStore) monitoringActionContext(userID, sessionID int64) (int64, int64, error) {
	var teacherID, examID int64
	err := s.db.QueryRow(`SELECT t.id,sess.exam_id FROM teachers t JOIN exam_proctors ep ON ep.teacher_id=t.id JOIN exam_sessions sess ON sess.exam_id=ep.exam_id WHERE t.user_id=? AND sess.id=?`, userID, sessionID).Scan(&teacherID, &examID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, ErrForbidden
	}
	return teacherID, examID, err
}
func (s *MySQLStore) insertMonitoringAudit(tx *sql.Tx, userID int64, action string, sessionID, examID int64, message string) error {
	_, err := tx.Exec(`INSERT INTO audit_logs(user_id,action,payload) VALUES(?,?,JSON_OBJECT('session_id',?,'exam_id',?,'message',?))`, userID, action, sessionID, examID, message)
	return err
}
