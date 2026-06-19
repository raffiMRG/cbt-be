package store

import (
	"database/sql"
	"errors"
	"math"
	"strings"
	"time"

	"cbt-be/internal/domain"
)

func (s *MySQLStore) EssayReviews(userID int64, role domain.Role, examID int64) ([]domain.EssayReview, domain.EssayReviewSummary, error) {
	if err := s.ensureEssayExamAccess(userID, role, examID); err != nil {
		return nil, domain.EssayReviewSummary{}, err
	}
	if err := s.ensureEssayAnswerRows(examID); err != nil {
		return nil, domain.EssayReviewSummary{}, err
	}
	rows, err := s.db.Query(`SELECT COALESCE(er.id,0),sess.exam_id,sess.id,st.id,u.name,st.nis,q.id,q.text,sa.id,COALESCE(sa.answer,''),COALESCE(er.score,0),COALESCE(er.max_score,100),COALESCE(er.note,''),er.teacher_id,er.reviewed_at,COALESCE(sc.objective_score,0),COALESCE(sc.essay_score,0),COALESCE(sc.final_score,0),COALESCE(sc.is_final,FALSE) FROM exam_sessions sess JOIN students st ON st.id=sess.student_id JOIN users u ON u.id=st.user_id JOIN exam_questions eq ON eq.exam_id=sess.exam_id JOIN questions q ON q.id=eq.question_id AND q.type='essay' JOIN student_answers sa ON sa.session_id=sess.id AND sa.question_id=q.id LEFT JOIN essay_reviews er ON er.student_answer_id=sa.id LEFT JOIN scores sc ON sc.session_id=sess.id WHERE sess.exam_id=? AND sess.status IN ('submitted','expired') ORDER BY u.name,q.id`, examID)
	if err != nil {
		return nil, domain.EssayReviewSummary{}, err
	}
	defer rows.Close()
	var reviews []domain.EssayReview
	summary := domain.EssayReviewSummary{ExamID: examID}
	for rows.Next() {
		var item domain.EssayReview
		var teacherID sql.NullInt64
		var reviewedAt sql.NullTime
		if err := rows.Scan(&item.ID, &item.ExamID, &item.SessionID, &item.StudentID, &item.StudentName, &item.StudentNIS, &item.QuestionID, &item.QuestionText, &item.AnswerID, &item.Answer, &item.Score, &item.MaxScore, &item.Note, &teacherID, &reviewedAt, &item.ObjectiveScore, &item.EssayScore, &item.FinalScore, &item.ScoreFinal); err != nil {
			return nil, domain.EssayReviewSummary{}, err
		}
		item.Status = domain.EssayPending
		if item.ID > 0 {
			item.Status = domain.EssayReviewed
			summary.Reviewed++
		}
		if teacherID.Valid {
			item.ReviewedBy = teacherID.Int64
		}
		if reviewedAt.Valid {
			v := reviewedAt.Time
			item.ReviewedAt = &v
		}
		reviews = append(reviews, item)
		summary.Total++
	}
	if err := rows.Err(); err != nil {
		return nil, domain.EssayReviewSummary{}, err
	}
	summary.Pending = summary.Total - summary.Reviewed
	if summary.Total > 0 {
		summary.Progress = roundScore(float64(summary.Reviewed) / float64(summary.Total) * 100)
	}
	return reviews, summary, nil
}

func (s *MySQLStore) CreateEssayReview(userID int64, role domain.Role, input domain.EssayReviewInput, now time.Time) (domain.EssayReview, error) {
	return s.saveEssayReview(userID, role, 0, input, now)
}
func (s *MySQLStore) UpdateEssayReview(userID int64, role domain.Role, reviewID int64, input domain.EssayReviewInput, now time.Time) (domain.EssayReview, error) {
	if reviewID <= 0 {
		return domain.EssayReview{}, ErrInvalidReference
	}
	return s.saveEssayReview(userID, role, reviewID, input, now)
}

func (s *MySQLStore) saveEssayReview(userID int64, role domain.Role, reviewID int64, input domain.EssayReviewInput, now time.Time) (domain.EssayReview, error) {
	if input.ExamID <= 0 || input.SessionID <= 0 || input.QuestionID <= 0 || input.MaxScore <= 0 || input.Score < 0 || input.Score > input.MaxScore {
		return domain.EssayReview{}, ErrInvalidReference
	}
	if err := s.ensureEssayExamAccess(userID, role, input.ExamID); err != nil {
		return domain.EssayReview{}, err
	}
	if err := s.ensureEssayAnswerRows(input.ExamID); err != nil {
		return domain.EssayReview{}, err
	}
	teacherID, err := s.reviewTeacherID(userID, role, input.ExamID)
	if err != nil {
		return domain.EssayReview{}, err
	}
	var answerID int64
	err = s.db.QueryRow(`SELECT sa.id FROM student_answers sa JOIN exam_sessions sess ON sess.id=sa.session_id JOIN questions q ON q.id=sa.question_id AND q.type='essay' WHERE sess.id=? AND sess.exam_id=? AND sess.status IN ('submitted','expired') AND q.id=?`, input.SessionID, input.ExamID, input.QuestionID).Scan(&answerID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.EssayReview{}, ErrInvalidReference
	}
	if err != nil {
		return domain.EssayReview{}, err
	}
	if reviewID == 0 {
		result, err := s.db.Exec(`INSERT INTO essay_reviews(student_answer_id,teacher_id,score,max_score,note,reviewed_at) VALUES(?,?,?,?,?,?) ON DUPLICATE KEY UPDATE teacher_id=VALUES(teacher_id),score=VALUES(score),max_score=VALUES(max_score),note=VALUES(note),reviewed_at=VALUES(reviewed_at)`, answerID, teacherID, input.Score, input.MaxScore, strings.TrimSpace(input.Note), now)
		if err != nil {
			return domain.EssayReview{}, err
		}
		reviewID, _ = result.LastInsertId()
		if reviewID == 0 {
			_ = s.db.QueryRow(`SELECT id FROM essay_reviews WHERE student_answer_id=?`, answerID).Scan(&reviewID)
		}
	} else {
		result, err := s.db.Exec(`UPDATE essay_reviews er JOIN student_answers sa ON sa.id=er.student_answer_id SET er.teacher_id=?,er.score=?,er.max_score=?,er.note=?,er.reviewed_at=? WHERE er.id=? AND sa.id=?`, teacherID, input.Score, input.MaxScore, strings.TrimSpace(input.Note), now, reviewID, answerID)
		if err != nil {
			return domain.EssayReview{}, err
		}
		if n, _ := result.RowsAffected(); n == 0 {
			return domain.EssayReview{}, ErrNotFound
		}
	}
	if err := s.recalculateScore(input.SessionID); err != nil {
		return domain.EssayReview{}, err
	}
	reviews, _, err := s.EssayReviews(userID, role, input.ExamID)
	if err != nil {
		return domain.EssayReview{}, err
	}
	for _, r := range reviews {
		if r.ID == reviewID {
			return r, nil
		}
	}
	return domain.EssayReview{}, ErrNotFound
}

func (s *MySQLStore) ensureEssayExamAccess(userID int64, role domain.Role, examID int64) error {
	if role == domain.RoleAdmin {
		var n int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM exams WHERE id=?`, examID).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		return nil
	}
	if role != domain.RoleGuru {
		return ErrForbidden
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM teachers t JOIN exams e ON e.id=? LEFT JOIN exam_proctors ep ON ep.exam_id=e.id AND ep.teacher_id=t.id WHERE t.user_id=? AND (e.creator_teacher_id=t.id OR ep.teacher_id IS NOT NULL)`, examID, userID).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return ErrForbidden
	}
	return nil
}
func (s *MySQLStore) reviewTeacherID(userID int64, role domain.Role, examID int64) (int64, error) {
	var id int64
	if role == domain.RoleGuru {
		err := s.db.QueryRow(`SELECT id FROM teachers WHERE user_id=?`, userID).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrForbidden
		}
		return id, err
	}
	if role == domain.RoleAdmin {
		err := s.db.QueryRow(`SELECT creator_teacher_id FROM exams WHERE id=?`, examID).Scan(&id)
		return id, err
	}
	return 0, ErrForbidden
}
func (s *MySQLStore) ensureEssayAnswerRows(examID int64) error {
	_, err := s.db.Exec(`INSERT IGNORE INTO student_answers(session_id,question_id,answer,is_doubtful) SELECT sess.id,eq.question_id,'',FALSE FROM exam_sessions sess JOIN exam_questions eq ON eq.exam_id=sess.exam_id JOIN questions q ON q.id=eq.question_id AND q.type='essay' WHERE sess.exam_id=? AND sess.status IN ('submitted','expired')`, examID)
	return err
}

func (s *MySQLStore) recalculateScore(sessionID int64) error {
	var objectiveTotal, objectiveCorrect int
	err := s.db.QueryRow(`SELECT COUNT(*),COALESCE(SUM(CASE WHEN LOWER(TRIM(COALESCE(sa.answer,'')))=LOWER(TRIM(COALESCE(q.answer,''))) OR EXISTS(SELECT 1 FROM question_options qo WHERE qo.question_id=q.id AND qo.is_correct=TRUE AND (LOWER(TRIM(sa.answer))=LOWER(TRIM(qo.label)) OR LOWER(TRIM(sa.answer))=LOWER(TRIM(qo.text)))) THEN 1 ELSE 0 END),0) FROM exam_sessions sess JOIN exam_questions eq ON eq.exam_id=sess.exam_id JOIN questions q ON q.id=eq.question_id AND q.type='multiple_choice' LEFT JOIN student_answers sa ON sa.session_id=sess.id AND sa.question_id=q.id WHERE sess.id=?`, sessionID).Scan(&objectiveTotal, &objectiveCorrect)
	if err != nil {
		return err
	}
	objective := 0.0
	if objectiveTotal > 0 {
		objective = float64(objectiveCorrect) / float64(objectiveTotal) * 100
	}
	var essayTotal, reviewed int
	var sum, maxSum float64
	err = s.db.QueryRow(`SELECT COUNT(*),COUNT(er.id),COALESCE(SUM(er.score),0),COALESCE(SUM(er.max_score),0) FROM exam_sessions sess JOIN exam_questions eq ON eq.exam_id=sess.exam_id JOIN questions q ON q.id=eq.question_id AND q.type='essay' LEFT JOIN student_answers sa ON sa.session_id=sess.id AND sa.question_id=q.id LEFT JOIN essay_reviews er ON er.student_answer_id=sa.id WHERE sess.id=?`, sessionID).Scan(&essayTotal, &reviewed, &sum, &maxSum)
	if err != nil {
		return err
	}
	essay := 0.0
	if maxSum > 0 {
		essay = sum / maxSum * 100
	}
	finalized := essayTotal == reviewed
	final := 0.0
	if finalized {
		if essayTotal == 0 {
			final = objective
		} else if objectiveTotal == 0 {
			final = essay
		} else {
			final = objective*.6 + essay*.4
		}
	}
	_, err = s.db.Exec(`INSERT INTO scores(session_id,objective_score,essay_score,final_score,is_final) VALUES(?,?,?,?,?) ON DUPLICATE KEY UPDATE objective_score=VALUES(objective_score),essay_score=VALUES(essay_score),final_score=VALUES(final_score),is_final=VALUES(is_final)`, sessionID, roundScore(objective), roundScore(essay), roundScore(final), finalized)
	return err
}
func roundScore(v float64) float64 { return math.Round(v*100) / 100 }

func (s *MySQLStore) ExamScores(userID int64, role domain.Role, examID int64) ([]domain.ExamScore, error) {
	if role == domain.RoleGuru {
		if err := s.ensureEssayExamAccess(userID, role, examID); err != nil {
			return nil, err
		}
	} else if role != domain.RoleAdmin && role != domain.RoleKepsek {
		return nil, ErrForbidden
	}
	rows, err := s.db.Query(`SELECT sess.id,sess.exam_id,st.id,u.name,st.nis,COALESCE(sc.objective_score,0),COALESCE(sc.essay_score,0),COALESCE(sc.final_score,0),COALESCE(sc.is_final,FALSE) FROM exam_sessions sess JOIN students st ON st.id=sess.student_id JOIN users u ON u.id=st.user_id LEFT JOIN scores sc ON sc.session_id=sess.id WHERE sess.exam_id=? AND sess.status IN ('submitted','expired') ORDER BY u.name`, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.ExamScore
	for rows.Next() {
		var item domain.ExamScore
		if err := rows.Scan(&item.SessionID, &item.ExamID, &item.StudentID, &item.StudentName, &item.StudentNIS, &item.ObjectiveScore, &item.EssayScore, &item.FinalScore, &item.IsFinal); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
