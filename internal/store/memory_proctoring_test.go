package store

import (
	"errors"
	"testing"
	"time"

	"cbt-be/internal/domain"
)

func TestMemoryProctoringLifecycleAndAutoLock(t *testing.T) {
	repo := NewMemoryStore()
	now := time.Date(2026, 6, 18, 15, 0, 0, 0, time.Local)
	exam := openMemoryExam(t, repo, now)
	exam.ViolationLimit = 2
	exam, err := repo.UpdateExam(exam.ID, exam)
	if err != nil {
		t.Fatalf("set violation limit: %v", err)
	}
	session, err := repo.StartExam(3, exam.ID, exam.Token, now)
	if err != nil {
		t.Fatalf("start exam: %v", err)
	}

	first, err := repo.CreateViolation(3, session.ID, domain.Violation{Type: "focus_lost", Message: "Fokus aplikasi hilang"}, now.Add(time.Second))
	if err != nil || first.ID == 0 {
		t.Fatalf("create violation: item=%+v err=%v", first, err)
	}
	if _, err := repo.CreateViolation(2, session.ID, domain.Violation{Type: "focus_lost", Message: "foreign"}, now); !errors.Is(err, ErrForbidden) {
		t.Fatalf("foreign violation error = %v", err)
	}

	snapshot, err := repo.CreateSnapshot(3, session.ID, domain.ProctoringSnapshot{FilePath: "storage/snapshots/test.jpg", OriginalName: "screen.jpg", ContentType: "image/jpeg", SizeBytes: 123}, now.Add(2*time.Second))
	if err != nil || snapshot.ID == 0 {
		t.Fatalf("create snapshot: item=%+v err=%v", snapshot, err)
	}

	if _, err := repo.CreateViolation(3, session.ID, domain.Violation{Type: "app_background", Message: "Aplikasi ke background"}, now.Add(3*time.Second)); err != nil {
		t.Fatalf("second violation: %v", err)
	}
	if _, err := repo.CreateSnapshot(3, session.ID, domain.ProctoringSnapshot{FilePath: "late.jpg"}, now.Add(4*time.Second)); !errors.Is(err, ErrSessionClosed) {
		t.Fatalf("snapshot after auto lock error = %v", err)
	}

	violations, err := repo.MonitoringViolations(2, session.ID)
	if err != nil || len(violations) != 2 {
		t.Fatalf("monitoring violations: count=%d err=%v", len(violations), err)
	}
	snapshots, err := repo.MonitoringSnapshots(2, session.ID)
	if err != nil || len(snapshots) != 1 {
		t.Fatalf("monitoring snapshots: count=%d err=%v", len(snapshots), err)
	}
}
