package store

import (
	"time"

	"cbt-be/internal/domain"
)

func (s *MemoryStore) ScoreReport(userID int64, role domain.Role, referenceType string, referenceID int64, now time.Time) (domain.ScoreReport, error) {
	if role != domain.RoleAdmin && role != domain.RoleGuru && role != domain.RoleKepsek {
		return domain.ScoreReport{}, ErrForbidden
	}
	if referenceType != "exam" && referenceType != "class" && referenceType != "subject" {
		return domain.ScoreReport{}, ErrInvalidReference
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	report := domain.ScoreReport{SchoolName: "SMK NUSA BANGSA", GeneratedAt: now}
	for _, session := range s.studentExamSessions {
		if session.Status != "submitted" && session.Status != "expired" {
			continue
		}
		var exam domain.Exam
		for _, candidate := range s.exams {
			if candidate.ID == session.ExamID {
				exam = candidate
				break
			}
		}
		if (referenceType == "exam" && exam.ID != referenceID) || (referenceType == "class" && exam.ClassID != referenceID) || (referenceType == "subject" && exam.SubjectID != referenceID) {
			continue
		}
		if role == domain.RoleGuru && exam.CreatorTeacherID != 1 && !containsID(exam.ProctorIDs, 1) {
			continue
		}
		var student domain.Student
		for _, candidate := range s.students {
			if candidate.ID == session.StudentID {
				student = candidate
				break
			}
		}
		var subjectName, className, teacherName string
		for _, item := range s.subjects {
			if item.ID == exam.SubjectID {
				subjectName = item.Name
			}
		}
		for _, item := range s.classes {
			if item.ID == exam.ClassID {
				className = item.Name
			}
		}
		for _, item := range s.teachers {
			if item.ID == exam.CreatorTeacherID {
				teacherName = item.Name
			}
		}
		duration := int64(0)
		if session.SubmittedAt != nil {
			duration = int64(session.SubmittedAt.Sub(session.StartedAt).Seconds())
		}
		row := domain.ScoreReportRow{ExamID: exam.ID, ExamTitle: exam.Title, SubjectName: subjectName, ClassName: className, TeacherName: teacherName, StartsAt: exam.StartsAt, EndsAt: exam.EndsAt, PassingScore: exam.PassingScore, SessionID: session.ID, StudentID: student.ID, StudentName: student.Name, StudentNIS: student.NIS, DurationSeconds: duration}
		for _, violation := range s.violations {
			if violation.SessionID == session.ID {
				row.ViolationCount++
				report.Violations = append(report.Violations, domain.ScoreReportViolation{ExamTitle: exam.Title, StudentName: student.Name, StudentNIS: student.NIS, Type: violation.Type, Message: violation.Message, CreatedAt: violation.CreatedAt})
			}
		}
		report.Rows = append(report.Rows, row)
	}
	if len(report.Rows) == 0 {
		return domain.ScoreReport{}, ErrNotFound
	}
	report.Title = reportTitle(referenceType, report.Rows[0])
	return report, nil
}

func (s *MemoryStore) RecordExport(history domain.ExportHistory) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	history.ID = int64(len(s.exports) + 1)
	s.exports = append(s.exports, history)
	return nil
}

func (s *MemoryStore) ExportHistory(userID int64, role domain.Role) ([]domain.ExportHistory, error) {
	if role != domain.RoleAdmin && role != domain.RoleGuru && role != domain.RoleKepsek {
		return nil, ErrForbidden
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []domain.ExportHistory
	for index := len(s.exports) - 1; index >= 0; index-- {
		if role != domain.RoleGuru || s.exports[index].UserID == userID {
			result = append(result, s.exports[index])
		}
	}
	return result, nil
}
