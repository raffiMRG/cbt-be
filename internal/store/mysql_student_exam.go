package store

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"cbt-be/internal/domain"
)

func (s *MySQLStore) StudentExams(userID int64, now time.Time) ([]domain.StudentExam, error) {
	rows, err := s.db.Query(`
		SELECT e.id, e.title, su.name, e.duration_minutes, es.starts_at, es.ends_at, e.status,
		       latest.id, latest.status
		FROM students st
		JOIN exam_participants ep ON ep.student_id = st.id
		JOIN exams e ON e.id = ep.exam_id
		JOIN subjects su ON su.id = e.subject_id
		JOIN exam_schedules es ON es.exam_id = e.id
		LEFT JOIN exam_sessions latest ON latest.id = (
			SELECT MAX(x.id) FROM exam_sessions x WHERE x.exam_id = e.id AND x.student_id = st.id
		)
		WHERE st.user_id = ?
		ORDER BY es.starts_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.StudentExam
	for rows.Next() {
		var item domain.StudentExam
		var status string
		var sessionID sql.NullInt64
		var sessionStatus sql.NullString
		if err := rows.Scan(&item.ID, &item.Title, &item.Subject, &item.DurationMinutes, &item.StartsAt, &item.EndsAt, &status, &sessionID, &sessionStatus); err != nil {
			return nil, err
		}
		item.Status = domain.ExamStatus(status)
		item.ServerTime = now
		item.CanStart = !now.Before(item.StartsAt) && now.Before(item.EndsAt)
		if sessionID.Valid {
			id := sessionID.Int64
			item.SessionID = &id
			item.SessionStatus = sessionStatus.String
			item.CanStart = item.CanStart && sessionStatus.String == "active"
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *MySQLStore) StartExam(userID, examID int64, token string, now time.Time) (domain.ExamSession, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return domain.ExamSession{}, err
	}
	defer tx.Rollback()
	var studentID int64
	var expectedToken string
	var maxAttempts int
	var startsAt, endsAt time.Time
	err = tx.QueryRow(`
		SELECT st.id, e.token, e.max_attempts, es.starts_at, es.ends_at
		FROM students st
		JOIN exam_participants ep ON ep.student_id = st.id AND ep.exam_id = ?
		JOIN exams e ON e.id = ep.exam_id
		JOIN exam_schedules es ON es.exam_id = e.id
		WHERE st.user_id = ? FOR UPDATE`, examID, userID).Scan(&studentID, &expectedToken, &maxAttempts, &startsAt, &endsAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ExamSession{}, ErrForbidden
	}
	if err != nil {
		return domain.ExamSession{}, err
	}
	if !strings.EqualFold(strings.TrimSpace(token), expectedToken) {
		return domain.ExamSession{}, ErrInvalidExamToken
	}
	if now.Before(startsAt) || !now.Before(endsAt) {
		return domain.ExamSession{}, ErrExamNotOpen
	}
	var questionCount int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM exam_questions WHERE exam_id = ?`, examID).Scan(&questionCount); err != nil {
		return domain.ExamSession{}, err
	}
	if questionCount == 0 {
		return domain.ExamSession{}, ErrExamHasNoQuestions
	}
	var activeID sql.NullInt64
	_ = tx.QueryRow(`SELECT MAX(id) FROM exam_sessions WHERE exam_id = ? AND student_id = ? AND status = 'active'`, examID, studentID).Scan(&activeID)
	if activeID.Valid {
		if err := tx.Commit(); err != nil {
			return domain.ExamSession{}, err
		}
		return s.SessionStatus(userID, activeID.Int64, now)
	}
	var attempts int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM exam_sessions WHERE exam_id = ? AND student_id = ?`, examID, studentID).Scan(&attempts); err != nil {
		return domain.ExamSession{}, err
	}
	if attempts >= maxAttempts {
		return domain.ExamSession{}, ErrSessionClosed
	}
	result, err := tx.Exec(`INSERT INTO exam_sessions (exam_id, student_id, status, started_at, last_seen_at) VALUES (?, ?, 'active', ?, ?)`, examID, studentID, now, now)
	if err != nil {
		return domain.ExamSession{}, err
	}
	sessionID, _ := result.LastInsertId()
	_, _ = tx.Exec(`INSERT INTO exam_logs (session_id, event, payload) VALUES (?, 'started', JSON_OBJECT('user_id', ?))`, sessionID, userID)
	if err := tx.Commit(); err != nil {
		return domain.ExamSession{}, err
	}
	return s.SessionStatus(userID, sessionID, now)
}

func (s *MySQLStore) SessionQuestions(userID, sessionID int64, now time.Time) ([]domain.SessionQuestion, error) {
	session, err := s.SessionStatus(userID, sessionID, now)
	if err != nil {
		return nil, err
	}
	if session.Status != "active" {
		return nil, ErrSessionClosed
	}
	rows, err := s.db.Query(`
		SELECT q.id, q.type, q.text, COALESCE(sa.answer, ''), COALESCE(sa.is_doubtful, FALSE), sa.saved_at
		FROM exam_sessions sess
		JOIN students st ON st.id = sess.student_id AND st.user_id = ?
		JOIN exam_questions eq ON eq.exam_id = sess.exam_id
		JOIN questions q ON q.id = eq.question_id
		LEFT JOIN student_answers sa ON sa.session_id = sess.id AND sa.question_id = q.id
		WHERE sess.id = ? ORDER BY eq.position, q.id`, userID, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.SessionQuestion
	for rows.Next() {
		var item domain.SessionQuestion
		var questionType string
		var savedAt sql.NullTime
		if err := rows.Scan(&item.ID, &questionType, &item.Text, &item.Answer, &item.IsDoubtful, &savedAt); err != nil {
			return nil, err
		}
		item.Number = len(result) + 1
		item.Type = domain.QuestionType(questionType)
		if savedAt.Valid {
			value := savedAt.Time
			item.SavedAt = &value
		}
		item.Options = s.safeQuestionOptions(item.ID)
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *MySQLStore) safeQuestionOptions(questionID int64) []domain.QuestionOption {
	options := s.questionOptions(questionID)
	for index := range options {
		options[index].IsCorrect = false
	}
	return options
}

func (s *MySQLStore) SessionStatus(userID, sessionID int64, now time.Time) (domain.ExamSession, error) {
	var session domain.ExamSession
	var duration int
	var endsAt time.Time
	var submittedAt sql.NullTime
	var lockedAt sql.NullTime
	err := s.db.QueryRow(`
		SELECT sess.id, sess.exam_id, e.title, sess.student_id, sess.status, sess.started_at,
		       sess.submitted_at, sess.locked_at, e.duration_minutes, es.ends_at,
		       (SELECT COUNT(*) FROM exam_questions eq WHERE eq.exam_id = sess.exam_id),
		       (SELECT COUNT(*) FROM student_answers sa WHERE sa.session_id = sess.id AND COALESCE(sa.answer, '') <> '')
		FROM exam_sessions sess
		JOIN students st ON st.id = sess.student_id AND st.user_id = ?
		JOIN exams e ON e.id = sess.exam_id
		JOIN exam_schedules es ON es.exam_id = e.id
		WHERE sess.id = ?`, userID, sessionID).Scan(
		&session.ID, &session.ExamID, &session.ExamTitle, &session.StudentID, &session.Status,
		&session.StartedAt, &submittedAt, &lockedAt, &duration, &endsAt, &session.QuestionCount, &session.AnsweredCount,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ExamSession{}, ErrForbidden
	}
	if err != nil {
		return domain.ExamSession{}, err
	}
	if lockedAt.Valid {
		session.Status = "locked"
	}
	if submittedAt.Valid {
		value := submittedAt.Time
		session.SubmittedAt = &value
	}
	session.ExpiresAt = session.StartedAt.Add(time.Duration(duration) * time.Minute)
	if session.ExpiresAt.After(endsAt) {
		session.ExpiresAt = endsAt
	}
	if session.Status == "active" && !now.Before(session.ExpiresAt) {
		_, _ = s.db.Exec(`UPDATE exam_sessions SET status = 'expired', submitted_at = ? WHERE id = ? AND status = 'active'`, now, sessionID)
		session.Status = "expired"
		value := now
		session.SubmittedAt = &value
	}
	session.ServerTime = now
	if session.Status == "active" {
		_, _ = s.db.Exec(`UPDATE exam_sessions SET last_seen_at = ? WHERE id = ?`, now, sessionID)
	}
	if session.Status == "active" {
		session.RemainingSeconds = max(0, int64(session.ExpiresAt.Sub(now).Seconds()))
	}
	return session, nil
}

func (s *MySQLStore) SaveAnswer(userID, sessionID int64, answer domain.StudentAnswer, now time.Time) (domain.StudentAnswer, error) {
	if answer.QuestionID <= 0 {
		return domain.StudentAnswer{}, ErrInvalidReference
	}
	if err := s.ensureWritableSession(userID, sessionID, answer.QuestionID, now); err != nil {
		return domain.StudentAnswer{}, err
	}
	answer.Answer = strings.TrimSpace(answer.Answer)
	_, err := s.db.Exec(`
		INSERT INTO student_answers (session_id, question_id, answer, is_doubtful, saved_at)
		VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE answer = VALUES(answer), is_doubtful = VALUES(is_doubtful), saved_at = VALUES(saved_at)`,
		sessionID, answer.QuestionID, answer.Answer, answer.IsDoubtful, now)
	if err != nil {
		return domain.StudentAnswer{}, err
	}
	_, _ = s.db.Exec(`UPDATE exam_sessions SET last_seen_at = ? WHERE id = ?`, now, sessionID)
	return answer, nil
}

func (s *MySQLStore) MarkAnswerDoubtful(userID, sessionID, questionID int64, doubtful bool, now time.Time) (domain.StudentAnswer, error) {
	if err := s.ensureWritableSession(userID, sessionID, questionID, now); err != nil {
		return domain.StudentAnswer{}, err
	}
	_, err := s.db.Exec(`
		INSERT INTO student_answers (session_id, question_id, answer, is_doubtful, saved_at)
		VALUES (?, ?, '', ?, ?)
		ON DUPLICATE KEY UPDATE is_doubtful = VALUES(is_doubtful), saved_at = VALUES(saved_at)`, sessionID, questionID, doubtful, now)
	if err != nil {
		return domain.StudentAnswer{}, err
	}
	_, _ = s.db.Exec(`UPDATE exam_sessions SET last_seen_at = ? WHERE id = ?`, now, sessionID)
	var answer string
	_ = s.db.QueryRow(`SELECT COALESCE(answer, '') FROM student_answers WHERE session_id = ? AND question_id = ?`, sessionID, questionID).Scan(&answer)
	return domain.StudentAnswer{QuestionID: questionID, Answer: answer, IsDoubtful: doubtful}, nil
}

func (s *MySQLStore) ensureWritableSession(userID, sessionID, questionID int64, now time.Time) error {
	session, err := s.SessionStatus(userID, sessionID, now)
	if err != nil {
		return err
	}
	if session.Status != "active" {
		return ErrSessionClosed
	}
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM exam_questions WHERE exam_id = ? AND question_id = ?`, session.ExamID, questionID).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		return ErrInvalidReference
	}
	return nil
}

func (s *MySQLStore) SubmitSession(userID, sessionID int64, now time.Time) (domain.ExamSession, error) {
	session, err := s.SessionStatus(userID, sessionID, now)
	if err != nil {
		return domain.ExamSession{}, err
	}
	if session.Status != "active" {
		return domain.ExamSession{}, ErrSessionClosed
	}
	result, err := s.db.Exec(`UPDATE exam_sessions SET status = 'submitted', submitted_at = ?, last_seen_at = ? WHERE id = ? AND status = 'active'`, now, now, sessionID)
	if err != nil {
		return domain.ExamSession{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return domain.ExamSession{}, ErrSessionClosed
	}
	_, _ = s.db.Exec(`INSERT INTO exam_logs (session_id, event) VALUES (?, 'submitted')`, sessionID)
	return s.SessionStatus(userID, sessionID, now)
}
