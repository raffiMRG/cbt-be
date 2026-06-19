package store

import (
	"database/sql"
	"testing"
	"time"

	"cbt-be/internal/domain"
)

func TestMonitoringStatus(t *testing.T) {
	now := time.Date(2026, 6, 18, 19, 0, 0, 0, time.Local)
	seen := func(age time.Duration) sql.NullTime { return sql.NullTime{Time: now.Add(-age), Valid: true} }
	tests := []struct {
		name, raw string
		locked    bool
		seen      sql.NullTime
		want      domain.ParticipantStatus
	}{
		{"done", "submitted", false, seen(time.Second), domain.ParticipantDone},
		{"locked", "active", true, seen(time.Second), domain.ParticipantLocked},
		{"working", "active", false, seen(10 * time.Second), domain.ParticipantWorking},
		{"online", "active", false, seen(60 * time.Second), domain.ParticipantOnline},
		{"offline", "active", false, seen(2 * time.Minute), domain.ParticipantOffline},
		{"not-started", "", false, sql.NullTime{}, domain.ParticipantOffline},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := monitoringStatus(tt.raw, tt.locked, tt.seen, now); got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}
