package store

import (
	"errors"
	"testing"
	"time"

	"cbt-be/internal/domain"
)

func openMemoryExam(t *testing.T, repo *MemoryStore, now time.Time) domain.Exam {
	t.Helper()
	exam := repo.Exams()[0]
	exam.StartsAt = now.Add(-time.Minute)
	exam.EndsAt = now.Add(time.Hour)
	exam.MaxAttempts = 1
	updated, err := repo.UpdateExam(exam.ID, exam)
	if err != nil {
		t.Fatalf("open exam: %v", err)
	}
	return updated
}

func TestStudentExamLifecycle(t *testing.T) {
	repo := NewMemoryStore()
	now := time.Date(2026, 6, 18, 14, 0, 0, 0, time.Local)
	exam := openMemoryExam(t, repo, now)
	if _, err := repo.StartExam(3, exam.ID, "wrong", now); !errors.Is(err, ErrInvalidExamToken) {
		t.Fatalf("wrong token error = %v", err)
	}
	session, err := repo.StartExam(3, exam.ID, exam.Token, now)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if session.Status != "active" || session.QuestionCount == 0 || session.RemainingSeconds <= 0 {
		t.Fatalf("unexpected session: %+v", session)
	}
	answer := domain.StudentAnswer{QuestionID: 1, Answer: "B", IsDoubtful: true}
	if _, err := repo.SaveAnswer(3, session.ID, answer, now.Add(time.Second)); err != nil {
		t.Fatalf("save: %v", err)
	}
	questions, err := repo.SessionQuestions(3, session.ID, now.Add(2*time.Second))
	if err != nil {
		t.Fatalf("questions: %v", err)
	}
	if questions[0].Answer != "B" || !questions[0].IsDoubtful {
		t.Fatalf("answer not restored: %+v", questions[0])
	}
	if _, err := repo.SubmitSession(3, session.ID, now.Add(3*time.Second)); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := repo.SaveAnswer(3, session.ID, answer, now.Add(4*time.Second)); !errors.Is(err, ErrSessionClosed) {
		t.Fatalf("save after submit error = %v", err)
	}
}

func TestStudentExamAccessAndSchedule(t *testing.T) {
	repo := NewMemoryStore()
	now := time.Now()
	exam := repo.Exams()[0]
	if _, err := repo.StartExam(3, exam.ID, exam.Token, now); !errors.Is(err, ErrExamNotOpen) {
		t.Fatalf("schedule error = %v", err)
	}
	exam = openMemoryExam(t, repo, now)
	session, err := repo.StartExam(3, exam.ID, exam.Token, now)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if _, err := repo.SessionStatus(2, session.ID, now); !errors.Is(err, ErrForbidden) {
		t.Fatalf("foreign session error = %v", err)
	}
}

func TestQuestionAccessIsScopedByTeacherSubjects(t *testing.T) {
	repo := NewMemoryStore()

	questions, err := repo.Questions(2, domain.RoleGuru)
	if err != nil {
		t.Fatalf("list teacher questions: %v", err)
	}
	if len(questions) != 1 || questions[0].SubjectID != 1 {
		t.Fatalf("teacher questions = %#v", questions)
	}

	input := domain.Question{SubjectID: 1, Type: domain.QuestionEssay, Text: "Soal bersama", CreatedBy: 999}
	created, err := repo.CreateQuestion(2, domain.RoleGuru, input)
	if err != nil {
		t.Fatalf("create assigned question: %v", err)
	}
	if created.CreatedBy != 1 {
		t.Fatalf("creator = %d, want current teacher 1", created.CreatedBy)
	}

	repo.users = append(repo.users, domain.User{ID: 5, Email: "kolaborator.test", Role: domain.RoleGuru, IsActive: true})
	repo.teachers = append(repo.teachers, domain.Teacher{ID: 3, Email: "kolaborator.test", SubjectIDs: []int64{1}})
	shared, err := repo.UpdateQuestion(5, domain.RoleGuru, created.ID, domain.Question{
		SubjectID: 1, Type: domain.QuestionEssay, Text: "Diedit guru dengan mapel sama", CreatedBy: 3,
	})
	if err != nil {
		t.Fatalf("same-subject teacher update: %v", err)
	}
	if shared.CreatedBy != 1 {
		t.Fatalf("shared update changed original creator to %d", shared.CreatedBy)
	}

	input.SubjectID = 2
	if _, err := repo.CreateQuestion(2, domain.RoleGuru, input); !errors.Is(err, ErrForbidden) {
		t.Fatalf("create foreign subject error = %v", err)
	}
	if _, err := repo.UpdateQuestion(2, domain.RoleGuru, 2, input); !errors.Is(err, ErrForbidden) {
		t.Fatalf("update foreign question error = %v", err)
	}
	if err := repo.DeleteQuestion(2, domain.RoleGuru, 2); !errors.Is(err, ErrForbidden) {
		t.Fatalf("delete foreign question error = %v", err)
	}
}
