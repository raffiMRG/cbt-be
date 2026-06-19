package auth

import (
	"errors"
	"testing"
	"time"

	"cbt-be/internal/domain"
)

func TestStreamTokenRoundTripAndScope(t *testing.T) {
	access := domain.StreamAccess{UserID: 3, SessionID: 19, ExamID: 7}
	token, err := SignStreamToken(access, domain.RoleSiswa, "secret", time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ParseStreamToken(token, "secret")
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != 3 || claims.SessionID != 19 || claims.ExamID != 7 || claims.Role != domain.RoleSiswa {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if _, err := ParseStreamToken(token, "wrong"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("wrong secret error=%v", err)
	}
}

func TestStreamTokenExpires(t *testing.T) {
	token, err := SignStreamToken(domain.StreamAccess{UserID: 2, TeacherID: 1, SessionID: 9, ExamID: 4}, domain.RoleGuru, "secret", time.Now().Add(-time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseStreamToken(token, "secret"); !errors.Is(err, ErrExpiredToken) {
		t.Fatalf("expired error=%v", err)
	}
}
