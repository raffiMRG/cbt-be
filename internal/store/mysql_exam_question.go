package store

import (
	"database/sql"
	"errors"
	"strings"

	"cbt-be/internal/domain"
)

func (s *MySQLStore) Questions(userID int64, role domain.Role) ([]domain.Question, error) {
	query := `SELECT q.id, q.subject_id, q.type, q.text, COALESCE(q.answer, ''), q.created_by FROM questions q`
	args := []any{}
	if role == domain.RoleGuru {
		query += ` JOIN teachers t ON t.user_id = ? JOIN teacher_subjects ts ON ts.teacher_id = t.id AND ts.subject_id = q.subject_id`
		args = append(args, userID)
	} else if role != domain.RoleAdmin {
		return nil, ErrForbidden
	}
	query += ` ORDER BY q.id DESC`
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	questions := make([]domain.Question, 0)
	for rows.Next() {
		var question domain.Question
		var questionType string
		if err := rows.Scan(&question.ID, &question.SubjectID, &questionType, &question.Text, &question.Answer, &question.CreatedBy); err != nil {
			return nil, err
		}
		question.Type = domain.QuestionType(questionType)
		question.OptionDetails = s.questionOptions(question.ID)
		for _, option := range question.OptionDetails {
			question.Options = append(question.Options, option.Text)
			if option.IsCorrect && question.Answer == "" {
				question.Answer = option.Label
			}
		}
		questions = append(questions, question)
	}
	return questions, rows.Err()
}

func (s *MySQLStore) CreateQuestion(userID int64, role domain.Role, question domain.Question) (domain.Question, error) {
	creatorID, err := s.authorizeQuestionSubject(userID, role, question.SubjectID)
	if err != nil {
		return domain.Question{}, err
	}
	if role == domain.RoleGuru {
		question.CreatedBy = creatorID
	}
	if err := validateQuestion(question); err != nil {
		return domain.Question{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return domain.Question{}, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
		INSERT INTO questions (subject_id, type, text, answer, created_by)
		VALUES (?, ?, ?, ?, ?)
	`, question.SubjectID, string(question.Type), question.Text, question.Answer, question.CreatedBy)
	if err != nil {
		return domain.Question{}, err
	}
	question.ID, _ = result.LastInsertId()
	if err := replaceQuestionOptionsTx(tx, question.ID, question); err != nil {
		return domain.Question{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Question{}, err
	}
	return s.findQuestion(question.ID)
}

func (s *MySQLStore) UpdateQuestion(userID int64, role domain.Role, id int64, question domain.Question) (domain.Question, error) {
	existing, err := s.findQuestion(id)
	if err != nil {
		return domain.Question{}, err
	}
	if _, err := s.authorizeQuestionSubject(userID, role, existing.SubjectID); err != nil {
		return domain.Question{}, err
	}
	if _, err := s.authorizeQuestionSubject(userID, role, question.SubjectID); err != nil {
		return domain.Question{}, err
	}
	if role == domain.RoleGuru {
		question.CreatedBy = existing.CreatedBy
	}
	if err := validateQuestion(question); err != nil {
		return domain.Question{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return domain.Question{}, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
		UPDATE questions
		SET subject_id = ?, type = ?, text = ?, answer = ?, created_by = ?
		WHERE id = ?
	`, question.SubjectID, string(question.Type), question.Text, question.Answer, question.CreatedBy, id)
	if err != nil {
		return domain.Question{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return domain.Question{}, ErrNotFound
	}
	if err := replaceQuestionOptionsTx(tx, id, question); err != nil {
		return domain.Question{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Question{}, err
	}
	return s.findQuestion(id)
}

func (s *MySQLStore) DeleteQuestion(userID int64, role domain.Role, id int64) error {
	existing, err := s.findQuestion(id)
	if err != nil {
		return err
	}
	if _, err := s.authorizeQuestionSubject(userID, role, existing.SubjectID); err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM question_options WHERE question_id = ?`, id); err != nil {
		return err
	}
	result, err := tx.Exec(`DELETE FROM questions WHERE id = ?`, id)
	if err := deleteResult(result, err); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) ImportQuestions(userID int64, role domain.Role, questions []domain.Question) (domain.QuestionImportResult, error) {
	result := domain.QuestionImportResult{}
	for index, question := range questions {
		if _, err := s.CreateQuestion(userID, role, question); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, "baris "+itoa(index+1)+": "+err.Error())
			continue
		}
		result.Imported++
	}
	return result, nil
}

func (s *MySQLStore) Exams() []domain.Exam {
	rows, err := s.db.Query(`
		SELECT e.id, e.title, e.subject_id, e.class_id, e.creator_teacher_id,
		       e.duration_minutes, e.passing_score, e.max_attempts, e.violation_limit, e.token,
		       e.status, e.randomize_questions, e.randomize_options,
		       COALESCE(es.starts_at, e.created_at), COALESCE(es.ends_at, e.created_at)
		FROM exams e
		LEFT JOIN exam_schedules es ON es.exam_id = e.id
		ORDER BY COALESCE(es.starts_at, e.created_at) DESC
	`)
	if err != nil {
		return []domain.Exam{}
	}
	defer rows.Close()

	var exams []domain.Exam
	for rows.Next() {
		var exam domain.Exam
		var status string
		if err := rows.Scan(
			&exam.ID,
			&exam.Title,
			&exam.SubjectID,
			&exam.ClassID,
			&exam.CreatorTeacherID,
			&exam.DurationMinutes,
			&exam.PassingScore,
			&exam.MaxAttempts,
			&exam.ViolationLimit,
			&exam.Token,
			&status,
			&exam.RandomizeQuestions,
			&exam.RandomizeOptions,
			&exam.StartsAt,
			&exam.EndsAt,
		); err != nil {
			return []domain.Exam{}
		}
		exam.Status = domain.ExamStatus(status)
		exam.ProctorIDs = s.examProctorIDs(exam.ID)
		exam.ParticipantIDs = s.examParticipantIDs(exam.ID)
		exams = append(exams, exam)
	}
	return exams
}

func (s *MySQLStore) CreateExam(exam domain.Exam) (domain.Exam, error) {
	if err := s.validateExam(exam); err != nil {
		return domain.Exam{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return domain.Exam{}, err
	}
	defer tx.Rollback()

	if exam.Status == "" {
		exam.Status = domain.ExamScheduled
	}
	result, err := tx.Exec(`
		INSERT INTO exams
			(subject_id, class_id, creator_teacher_id, title, duration_minutes, passing_score,
			 max_attempts, violation_limit, token, randomize_questions, randomize_options, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, exam.SubjectID, exam.ClassID, exam.CreatorTeacherID, exam.Title, exam.DurationMinutes,
		exam.PassingScore, exam.MaxAttempts, exam.ViolationLimit, exam.Token, exam.RandomizeQuestions, exam.RandomizeOptions, string(exam.Status))
	if err != nil {
		return domain.Exam{}, err
	}
	exam.ID, _ = result.LastInsertId()
	if err := replaceExamScheduleTx(tx, exam); err != nil {
		return domain.Exam{}, err
	}
	if err := replaceExamProctorsTx(tx, exam.ID, exam.ProctorIDs); err != nil {
		return domain.Exam{}, err
	}
	if err := syncExamQuestionsTx(tx, exam.ID, exam.SubjectID); err != nil {
		return domain.Exam{}, err
	}
	if err := assignExamParticipantsTx(tx, exam.ID, exam.ClassID); err != nil {
		return domain.Exam{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Exam{}, err
	}
	return s.findExam(exam.ID)
}

func (s *MySQLStore) UpdateExam(id int64, exam domain.Exam) (domain.Exam, error) {
	if err := s.validateExam(exam); err != nil {
		return domain.Exam{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return domain.Exam{}, err
	}
	defer tx.Rollback()

	if exam.Status == "" {
		exam.Status = domain.ExamScheduled
	}
	result, err := tx.Exec(`
		UPDATE exams
		SET subject_id = ?, class_id = ?, creator_teacher_id = ?, title = ?,
		    duration_minutes = ?, passing_score = ?, max_attempts = ?, violation_limit = ?, token = ?,
		    randomize_questions = ?, randomize_options = ?, status = ?
		WHERE id = ?
	`, exam.SubjectID, exam.ClassID, exam.CreatorTeacherID, exam.Title, exam.DurationMinutes,
		exam.PassingScore, exam.MaxAttempts, exam.ViolationLimit, exam.Token, exam.RandomizeQuestions, exam.RandomizeOptions, string(exam.Status), id)
	if err != nil {
		return domain.Exam{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return domain.Exam{}, ErrNotFound
	}
	exam.ID = id
	if err := replaceExamScheduleTx(tx, exam); err != nil {
		return domain.Exam{}, err
	}
	if err := replaceExamProctorsTx(tx, id, exam.ProctorIDs); err != nil {
		return domain.Exam{}, err
	}
	if err := syncExamQuestionsTx(tx, id, exam.SubjectID); err != nil {
		return domain.Exam{}, err
	}
	if err := assignExamParticipantsTx(tx, id, exam.ClassID); err != nil {
		return domain.Exam{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Exam{}, err
	}
	return s.findExam(id)
}

func (s *MySQLStore) DeleteExam(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, statement := range []string{
		`DELETE FROM exam_participants WHERE exam_id = ?`,
		`DELETE FROM exam_proctors WHERE exam_id = ?`,
		`DELETE FROM exam_schedules WHERE exam_id = ?`,
		`DELETE FROM exams WHERE id = ?`,
	} {
		result, err := tx.Exec(statement, id)
		if err != nil {
			return err
		}
		if strings.Contains(statement, "exams WHERE") {
			if affected, _ := result.RowsAffected(); affected == 0 {
				return ErrNotFound
			}
		}
	}
	return tx.Commit()
}

func validateQuestion(question domain.Question) error {
	if question.SubjectID <= 0 || question.CreatedBy <= 0 || strings.TrimSpace(question.Text) == "" {
		return ErrInvalidReference
	}
	switch question.Type {
	case domain.QuestionMultipleChoice:
		if len(question.OptionDetails) == 0 && len(question.Options) == 0 {
			return ErrInvalidReference
		}
		if strings.TrimSpace(question.Answer) == "" {
			return ErrInvalidReference
		}
	case domain.QuestionEssay:
	default:
		return ErrInvalidReference
	}
	return nil
}

func (s *MySQLStore) validateExam(exam domain.Exam) error {
	if exam.Title == "" || exam.SubjectID <= 0 || exam.ClassID <= 0 || exam.CreatorTeacherID <= 0 ||
		exam.DurationMinutes <= 0 || exam.PassingScore < 0 || exam.MaxAttempts <= 0 || exam.ViolationLimit <= 0 || exam.Token == "" ||
		exam.StartsAt.IsZero() || exam.EndsAt.IsZero() || !exam.EndsAt.After(exam.StartsAt) {
		return ErrInvalidReference
	}
	if !s.subjectsExist([]int64{exam.SubjectID}) || !s.classExists(exam.ClassID) || !s.teacherExists(exam.CreatorTeacherID) {
		return ErrInvalidReference
	}
	for _, teacherID := range exam.ProctorIDs {
		if !s.teacherExists(teacherID) {
			return ErrInvalidReference
		}
	}
	return nil
}

func (s *MySQLStore) questionOptions(questionID int64) []domain.QuestionOption {
	rows, err := s.db.Query(`SELECT id, label, text, is_correct FROM question_options WHERE question_id = ? ORDER BY label`, questionID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var options []domain.QuestionOption
	for rows.Next() {
		var option domain.QuestionOption
		if err := rows.Scan(&option.ID, &option.Label, &option.Text, &option.IsCorrect); err != nil {
			return nil
		}
		options = append(options, option)
	}
	return options
}

func (s *MySQLStore) findQuestion(id int64) (domain.Question, error) {
	var question domain.Question
	var questionType string
	err := s.db.QueryRow(`SELECT id, subject_id, type, text, COALESCE(answer, ''), created_by FROM questions WHERE id = ?`, id).Scan(
		&question.ID, &question.SubjectID, &questionType, &question.Text, &question.Answer, &question.CreatedBy,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Question{}, ErrNotFound
	}
	if err != nil {
		return domain.Question{}, err
	}
	question.Type = domain.QuestionType(questionType)
	question.OptionDetails = s.questionOptions(question.ID)
	for _, option := range question.OptionDetails {
		question.Options = append(question.Options, option.Text)
	}
	return question, nil
}

func (s *MySQLStore) authorizeQuestionSubject(userID int64, role domain.Role, subjectID int64) (int64, error) {
	if role == domain.RoleAdmin {
		return 0, nil
	}
	if role != domain.RoleGuru {
		return 0, ErrForbidden
	}
	var teacherID int64
	err := s.db.QueryRow(`SELECT t.id FROM teachers t JOIN teacher_subjects ts ON ts.teacher_id = t.id WHERE t.user_id = ? AND ts.subject_id = ?`, userID, subjectID).Scan(&teacherID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrForbidden
	}
	if err != nil {
		return 0, err
	}
	return teacherID, nil
}

func replaceQuestionOptionsTx(tx *sql.Tx, questionID int64, question domain.Question) error {
	if _, err := tx.Exec(`DELETE FROM question_options WHERE question_id = ?`, questionID); err != nil {
		return err
	}
	if question.Type != domain.QuestionMultipleChoice {
		return nil
	}
	options := question.OptionDetails
	if len(options) == 0 {
		for index, text := range question.Options {
			label := string(rune('A' + index))
			options = append(options, domain.QuestionOption{
				Label:     label,
				Text:      text,
				IsCorrect: strings.EqualFold(question.Answer, label) || strings.EqualFold(question.Answer, text),
			})
		}
	}
	for _, option := range options {
		if option.Label == "" || option.Text == "" {
			return ErrInvalidReference
		}
		if _, err := tx.Exec(`
			INSERT INTO question_options (question_id, label, text, is_correct)
			VALUES (?, ?, ?, ?)
		`, questionID, strings.ToUpper(option.Label), option.Text, option.IsCorrect); err != nil {
			return err
		}
	}
	return nil
}

func replaceExamScheduleTx(tx *sql.Tx, exam domain.Exam) error {
	if _, err := tx.Exec(`DELETE FROM exam_schedules WHERE exam_id = ?`, exam.ID); err != nil {
		return err
	}
	_, err := tx.Exec(`INSERT INTO exam_schedules (exam_id, starts_at, ends_at) VALUES (?, ?, ?)`, exam.ID, exam.StartsAt, exam.EndsAt)
	return err
}

func replaceExamProctorsTx(tx *sql.Tx, examID int64, proctorIDs []int64) error {
	if _, err := tx.Exec(`DELETE FROM exam_proctors WHERE exam_id = ?`, examID); err != nil {
		return err
	}
	for _, teacherID := range dedupeIDs(proctorIDs) {
		if _, err := tx.Exec(`INSERT INTO exam_proctors (exam_id, teacher_id) VALUES (?, ?)`, examID, teacherID); err != nil {
			return err
		}
	}
	return nil
}

func syncExamQuestionsTx(tx *sql.Tx, examID, subjectID int64) error {
	var sessionCount int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM exam_sessions WHERE exam_id = ?`, examID).Scan(&sessionCount); err != nil {
		return err
	}
	if sessionCount > 0 {
		return nil
	}
	if _, err := tx.Exec(`DELETE FROM exam_questions WHERE exam_id = ?`, examID); err != nil {
		return err
	}
	_, err := tx.Exec(`
		INSERT INTO exam_questions (exam_id, question_id, position)
		SELECT ?, id, ROW_NUMBER() OVER (ORDER BY id)
		FROM questions
		WHERE subject_id = ?
	`, examID, subjectID)
	return err
}

func assignExamParticipantsTx(tx *sql.Tx, examID, classID int64) error {
	if _, err := tx.Exec(`DELETE FROM exam_participants WHERE exam_id = ?`, examID); err != nil {
		return err
	}
	_, err := tx.Exec(`
		INSERT INTO exam_participants (exam_id, student_id)
		SELECT ?, id FROM students WHERE class_id = ?
	`, examID, classID)
	return err
}

func (s *MySQLStore) examProctorIDs(examID int64) []int64 {
	rows, err := s.db.Query(`SELECT teacher_id FROM exam_proctors WHERE exam_id = ? ORDER BY teacher_id`, examID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil
		}
		ids = append(ids, id)
	}
	return ids
}

func (s *MySQLStore) examParticipantIDs(examID int64) []int64 {
	rows, err := s.db.Query(`SELECT student_id FROM exam_participants WHERE exam_id = ? ORDER BY student_id`, examID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil
		}
		ids = append(ids, id)
	}
	return ids
}

func (s *MySQLStore) findExam(id int64) (domain.Exam, error) {
	for _, exam := range s.Exams() {
		if exam.ID == id {
			return exam, nil
		}
	}
	return domain.Exam{}, ErrNotFound
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	var digits []byte
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}
