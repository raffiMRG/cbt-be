package store

import (
	"errors"
	"testing"

	"cbt-be/internal/domain"
)

func TestReportAccess(t *testing.T) {
	if _, args, err := reportAccess(domain.RoleGuru, 7); err != nil || len(args) != 2 || args[0] != int64(7) {
		t.Fatalf("guru access args=%v err=%v", args, err)
	}
	if _, args, err := reportAccess(domain.RoleKepsek, 4); err != nil || len(args) != 0 {
		t.Fatalf("kepsek access args=%v err=%v", args, err)
	}
	if _, _, err := reportAccess(domain.RoleSiswa, 3); !errors.Is(err, ErrForbidden) {
		t.Fatalf("student access error=%v", err)
	}
}

func TestReportFilter(t *testing.T) {
	for _, scope := range []string{"exam", "class", "subject"} {
		if filter, err := reportFilter(scope); err != nil || filter == "" {
			t.Fatalf("scope=%s filter=%s err=%v", scope, filter, err)
		}
	}
	if _, err := reportFilter("school"); !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("invalid scope error=%v", err)
	}
}
