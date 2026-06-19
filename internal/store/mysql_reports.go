package store

import (
	"database/sql"
	"fmt"
	"time"

	"cbt-be/internal/domain"
)

func (s *MySQLStore) ScoreReport(userID int64, role domain.Role, referenceType string, referenceID int64, now time.Time) (domain.ScoreReport, error) {
	filter, err := reportFilter(referenceType)
	if err != nil || referenceID <= 0 {
		return domain.ScoreReport{}, ErrInvalidReference
	}
	access, args, err := reportAccess(role, userID)
	if err != nil {
		return domain.ScoreReport{}, err
	}
	query := fmt.Sprintf(`
		SELECT e.id,e.title,su.name,c.name,creator.name,es.starts_at,es.ends_at,e.passing_score,
		       sess.id,st.id,student.name,st.nis,
		       COALESCE(sc.objective_score,0),COALESCE(sc.essay_score,0),COALESCE(sc.final_score,0),COALESCE(sc.is_final,FALSE),
		       (SELECT COUNT(*) FROM violations v WHERE v.session_id=sess.id),
		       (SELECT COUNT(*) FROM warnings w WHERE w.session_id=sess.id),
		       GREATEST(0,TIMESTAMPDIFF(SECOND,sess.started_at,COALESCE(sess.submitted_at,es.ends_at)))
		FROM exam_sessions sess
		JOIN exams e ON e.id=sess.exam_id
		JOIN exam_schedules es ON es.exam_id=e.id
		JOIN subjects su ON su.id=e.subject_id
		JOIN classes c ON c.id=e.class_id
		JOIN teachers ct ON ct.id=e.creator_teacher_id
		JOIN users creator ON creator.id=ct.user_id
		JOIN students st ON st.id=sess.student_id
		JOIN users student ON student.id=st.user_id
		LEFT JOIN scores sc ON sc.session_id=sess.id
		WHERE sess.status IN ('submitted','expired') AND %s=? AND %s
		ORDER BY e.title,c.name,student.name`, filter, access)
	args = append([]any{referenceID}, args...)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return domain.ScoreReport{}, err
	}
	defer rows.Close()
	report := domain.ScoreReport{GeneratedAt: now}
	for rows.Next() {
		var item domain.ScoreReportRow
		if err := rows.Scan(&item.ExamID, &item.ExamTitle, &item.SubjectName, &item.ClassName, &item.TeacherName,
			&item.StartsAt, &item.EndsAt, &item.PassingScore, &item.SessionID, &item.StudentID, &item.StudentName,
			&item.StudentNIS, &item.ObjectiveScore, &item.EssayScore, &item.FinalScore, &item.IsFinal,
			&item.ViolationCount, &item.WarningCount, &item.DurationSeconds); err != nil {
			return domain.ScoreReport{}, err
		}
		item.Passed = item.IsFinal && item.FinalScore >= float64(item.PassingScore)
		report.Rows = append(report.Rows, item)
	}
	if err := rows.Err(); err != nil {
		return domain.ScoreReport{}, err
	}
	if len(report.Rows) == 0 {
		return domain.ScoreReport{}, ErrNotFound
	}
	_ = s.db.QueryRow(`SELECT name FROM schools ORDER BY id LIMIT 1`).Scan(&report.SchoolName)
	if report.SchoolName == "" {
		report.SchoolName = "Sekolah"
	}
	report.Title = reportTitle(referenceType, report.Rows[0])
	report.Violations, err = s.reportViolations(referenceType, referenceID, access, args[1:])
	if err != nil {
		return domain.ScoreReport{}, err
	}
	report.Answers, err = s.reportAnswers(referenceType, referenceID, access, args[1:])
	if err != nil {
		return domain.ScoreReport{}, err
	}
	return report, nil
}

func reportFilter(referenceType string) (string, error) {
	switch referenceType {
	case "exam":
		return "e.id", nil
	case "class":
		return "e.class_id", nil
	case "subject":
		return "e.subject_id", nil
	default:
		return "", ErrInvalidReference
	}
}

func reportAccess(role domain.Role, userID int64) (string, []any, error) {
	switch role {
	case domain.RoleAdmin, domain.RoleKepsek:
		return "1=1", nil, nil
	case domain.RoleGuru:
		return `(EXISTS (SELECT 1 FROM teachers own WHERE own.id=e.creator_teacher_id AND own.user_id=?)
			OR EXISTS (SELECT 1 FROM exam_proctors xp JOIN teachers proctor ON proctor.id=xp.teacher_id WHERE xp.exam_id=e.id AND proctor.user_id=?))`, []any{userID, userID}, nil
	default:
		return "", nil, ErrForbidden
	}
}

func reportTitle(referenceType string, row domain.ScoreReportRow) string {
	switch referenceType {
	case "class":
		return "Rekap Nilai Kelas " + row.ClassName
	case "subject":
		return "Rekap Nilai Mata Pelajaran " + row.SubjectName
	default:
		return "Laporan Nilai " + row.ExamTitle
	}
}

func (s *MySQLStore) reportViolations(referenceType string, referenceID int64, access string, accessArgs []any) ([]domain.ScoreReportViolation, error) {
	filter, _ := reportFilter(referenceType)
	query := fmt.Sprintf(`SELECT e.title,u.name,st.nis,v.type,v.message,v.created_at
		FROM violations v JOIN exam_sessions sess ON sess.id=v.session_id JOIN exams e ON e.id=sess.exam_id
		JOIN students st ON st.id=sess.student_id JOIN users u ON u.id=st.user_id
		WHERE %s=? AND %s ORDER BY v.created_at`, filter, access)
	args := append([]any{referenceID}, accessArgs...)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.ScoreReportViolation
	for rows.Next() {
		var item domain.ScoreReportViolation
		if err := rows.Scan(&item.ExamTitle, &item.StudentName, &item.StudentNIS, &item.Type, &item.Message, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *MySQLStore) reportAnswers(referenceType string, referenceID int64, access string, accessArgs []any) ([]domain.ScoreReportAnswer, error) {
	filter, _ := reportFilter(referenceType)
	query := fmt.Sprintf(`SELECT e.title,u.name,st.nis,q.text,q.type,COALESCE(sa.answer,''),sa.is_doubtful
		FROM student_answers sa JOIN exam_sessions sess ON sess.id=sa.session_id JOIN exams e ON e.id=sess.exam_id
		JOIN students st ON st.id=sess.student_id JOIN users u ON u.id=st.user_id JOIN questions q ON q.id=sa.question_id
		WHERE sess.status IN ('submitted','expired') AND %s=? AND %s ORDER BY e.title,u.name,q.id`, filter, access)
	args := append([]any{referenceID}, accessArgs...)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.ScoreReportAnswer
	for rows.Next() {
		var item domain.ScoreReportAnswer
		if err := rows.Scan(&item.ExamTitle, &item.StudentName, &item.StudentNIS, &item.Question, &item.Type, &item.Answer, &item.IsDoubtful); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *MySQLStore) RecordExport(history domain.ExportHistory) error {
	_, err := s.db.Exec(`INSERT INTO exports(user_id,report_type,reference_type,reference_id,format,file_name,row_count,created_at) VALUES(?,?,?,?,?,?,?,?)`,
		history.UserID, history.ReportType, history.ReferenceType, history.ReferenceID, history.Format, history.FileName, history.RowCount, history.CreatedAt)
	return err
}

func (s *MySQLStore) ExportHistory(userID int64, role domain.Role) ([]domain.ExportHistory, error) {
	query := `SELECT id,user_id,report_type,reference_type,reference_id,format,file_name,row_count,created_at FROM exports`
	var rows *sql.Rows
	var err error
	if role == domain.RoleAdmin || role == domain.RoleKepsek {
		rows, err = s.db.Query(query + ` ORDER BY created_at DESC LIMIT 100`)
	} else if role == domain.RoleGuru {
		rows, err = s.db.Query(query+` WHERE user_id=? ORDER BY created_at DESC LIMIT 100`, userID)
	} else {
		return nil, ErrForbidden
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.ExportHistory
	for rows.Next() {
		var item domain.ExportHistory
		if err := rows.Scan(&item.ID, &item.UserID, &item.ReportType, &item.ReferenceType, &item.ReferenceID, &item.Format, &item.FileName, &item.RowCount, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
