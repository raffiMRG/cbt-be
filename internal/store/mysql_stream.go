package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"cbt-be/internal/domain"
)

func (s *MySQLStore) StudentStreamAccess(userID, sessionID int64) (domain.StreamAccess, error) {
	var access domain.StreamAccess
	var status string
	err := s.db.QueryRow(`SELECT ?,sess.id,sess.exam_id,st.id,sess.status FROM exam_sessions sess JOIN students st ON st.id=sess.student_id WHERE sess.id=? AND st.user_id=?`, userID, sessionID, userID).Scan(&access.UserID, &access.SessionID, &access.ExamID, &access.TeacherID, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.StreamAccess{}, ErrForbidden
	}
	if err != nil {
		return domain.StreamAccess{}, err
	}
	access.TeacherID = 0
	if status != "active" {
		return domain.StreamAccess{}, ErrSessionClosed
	}
	return access, nil
}

func (s *MySQLStore) ProctorStreamAccess(userID, sessionID int64) (domain.StreamAccess, error) {
	teacherID, examID, err := s.monitoringActionContext(userID, sessionID)
	if err != nil {
		return domain.StreamAccess{}, err
	}
	return domain.StreamAccess{UserID: userID, TeacherID: teacherID, SessionID: sessionID, ExamID: examID}, nil
}

func (s *MySQLStore) SetStreamStatus(access domain.StreamAccess, stream domain.ProctoringStream, event string, payload map[string]any, now time.Time) (domain.ProctoringStream, error) {
	if access.SessionID <= 0 || access.ExamID <= 0 {
		return domain.ProctoringStream{}, ErrInvalidReference
	}
	if stream.Status == "" {
		stream.Status = domain.StreamIdle
	}
	if stream.QualityProfile == "" {
		stream.QualityProfile = "gallery-low"
	}
	payloadJSON, _ := json.Marshal(payload)
	tx, err := s.db.Begin()
	if err != nil {
		return domain.ProctoringStream{}, err
	}
	defer tx.Rollback()
	var startedAt, endedAt any
	if stream.Status == domain.StreamStarting || stream.Status == domain.StreamLive {
		startedAt = now
	}
	if stream.Status == domain.StreamStopped || stream.Status == domain.StreamDenied || stream.Status == domain.StreamFailed {
		endedAt = now
	}
	_, err = tx.Exec(`INSERT INTO proctoring_streams(session_id,status,quality_profile,started_at,ended_at,last_heartbeat_at,viewer_teacher_id,connection_id,stop_reason)
		VALUES(?,?,?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE status=VALUES(status),quality_profile=VALUES(quality_profile),
		started_at=COALESCE(proctoring_streams.started_at,VALUES(started_at)),ended_at=VALUES(ended_at),last_heartbeat_at=VALUES(last_heartbeat_at),
		viewer_teacher_id=VALUES(viewer_teacher_id),connection_id=VALUES(connection_id),stop_reason=VALUES(stop_reason)`,
		access.SessionID, string(stream.Status), stream.QualityProfile, startedAt, endedAt, now, nullTeacher(access.TeacherID), stream.ConnectionID, stream.StopReason)
	if err != nil {
		return domain.ProctoringStream{}, err
	}
	var streamID int64
	if err = tx.QueryRow(`SELECT id FROM proctoring_streams WHERE session_id=?`, access.SessionID).Scan(&streamID); err != nil {
		return domain.ProctoringStream{}, err
	}
	if event != "" {
		if _, err = tx.Exec(`INSERT INTO proctoring_stream_events(stream_id,session_id,event,payload,created_at) VALUES(?,?,?,?,?)`, streamID, access.SessionID, event, payloadJSON, now); err != nil {
			return domain.ProctoringStream{}, err
		}
		if _, err = tx.Exec(`INSERT INTO audit_logs(user_id,action,payload,created_at) VALUES(?,'proctoring.stream',JSON_OBJECT('session_id',?,'exam_id',?,'event',?,'status',?),?)`, access.UserID, access.SessionID, access.ExamID, event, string(stream.Status), now); err != nil {
			return domain.ProctoringStream{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return domain.ProctoringStream{}, err
	}
	return s.streamBySession(access.SessionID)
}

func nullTeacher(id int64) any {
	if id <= 0 {
		return nil
	}
	return id
}

func (s *MySQLStore) MonitoringStream(userID, sessionID int64) (domain.ProctoringStream, error) {
	if _, _, err := s.monitoringActionContext(userID, sessionID); err != nil {
		return domain.ProctoringStream{}, err
	}
	return s.streamBySession(sessionID)
}

func (s *MySQLStore) MonitoringExamStreams(userID, examID int64) ([]domain.ProctoringStream, error) {
	if err := s.ensureProctorAccess(userID, examID); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT COALESCE(ps.id,0),COALESCE(sess.id,0),e.id,st.id,u.name,st.nis,COALESCE(ps.status,'idle'),COALESCE(ps.quality_profile,'gallery-low'),ps.started_at,ps.ended_at,ps.last_heartbeat_at,ps.viewer_teacher_id,COALESCE(ps.connection_id,''),COALESCE(ps.stop_reason,'')
		FROM exam_participants ep JOIN exams e ON e.id=ep.exam_id JOIN students st ON st.id=ep.student_id JOIN users u ON u.id=st.user_id
		LEFT JOIN exam_sessions sess ON sess.id=(SELECT MAX(x.id) FROM exam_sessions x WHERE x.exam_id=e.id AND x.student_id=st.id)
		LEFT JOIN proctoring_streams ps ON ps.session_id=sess.id WHERE e.id=? ORDER BY u.name`, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.ProctoringStream
	for rows.Next() {
		item, err := scanStream(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *MySQLStore) MonitoringStreamEvents(userID, sessionID int64) ([]domain.ProctoringStreamEvent, error) {
	if _, _, err := s.monitoringActionContext(userID, sessionID); err != nil {
		return nil, err
	}
	rows, err := s.db.Query(`SELECT id,stream_id,session_id,event,payload,created_at FROM proctoring_stream_events WHERE session_id=? ORDER BY created_at DESC LIMIT 200`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.ProctoringStreamEvent
	for rows.Next() {
		var item domain.ProctoringStreamEvent
		var sid sql.NullInt64
		var raw []byte
		if err := rows.Scan(&item.ID, &sid, &item.SessionID, &item.Event, &raw, &item.CreatedAt); err != nil {
			return nil, err
		}
		if sid.Valid {
			v := sid.Int64
			item.StreamID = &v
		}
		_ = json.Unmarshal(raw, &item.Payload)
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *MySQLStore) streamBySession(sessionID int64) (domain.ProctoringStream, error) {
	row := s.db.QueryRow(`SELECT ps.id,ps.session_id,sess.exam_id,st.id,u.name,st.nis,ps.status,ps.quality_profile,ps.started_at,ps.ended_at,ps.last_heartbeat_at,ps.viewer_teacher_id,COALESCE(ps.connection_id,''),COALESCE(ps.stop_reason,'') FROM proctoring_streams ps JOIN exam_sessions sess ON sess.id=ps.session_id JOIN students st ON st.id=sess.student_id JOIN users u ON u.id=st.user_id WHERE ps.session_id=?`, sessionID)
	item, err := scanStream(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ProctoringStream{SessionID: sessionID, Status: domain.StreamIdle, QualityProfile: "gallery-low"}, nil
	}
	return item, err
}

type streamScanner interface{ Scan(...any) error }

func scanStream(row streamScanner) (domain.ProctoringStream, error) {
	var item domain.ProctoringStream
	var status string
	var started, ended, heartbeat sql.NullTime
	var viewer sql.NullInt64
	err := row.Scan(&item.ID, &item.SessionID, &item.ExamID, &item.StudentID, &item.StudentName, &item.StudentNIS, &status, &item.QualityProfile, &started, &ended, &heartbeat, &viewer, &item.ConnectionID, &item.StopReason)
	if err != nil {
		return item, err
	}
	item.Status = domain.StreamStatus(status)
	if started.Valid {
		v := started.Time
		item.StartedAt = &v
	}
	if ended.Valid {
		v := ended.Time
		item.EndedAt = &v
	}
	if heartbeat.Valid {
		v := heartbeat.Time
		item.LastHeartbeatAt = &v
	}
	if viewer.Valid {
		v := viewer.Int64
		item.ViewerTeacherID = &v
	}
	return item, nil
}
