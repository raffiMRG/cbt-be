package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"cbt-be/internal/domain"
)

type StreamClaims struct {
	UserID    int64       `json:"user_id"`
	TeacherID int64       `json:"teacher_id,omitempty"`
	SessionID int64       `json:"session_id"`
	ExamID    int64       `json:"exam_id"`
	Role      domain.Role `json:"role"`
	Expires   int64       `json:"exp"`
}

func SignStreamToken(access domain.StreamAccess, role domain.Role, secret string, expiresAt time.Time) (string, error) {
	claims := StreamClaims{UserID: access.UserID, TeacherID: access.TeacherID, SessionID: access.SessionID, ExamID: access.ExamID, Role: role, Expires: expiresAt.Unix()}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	part := base64.RawURLEncoding.EncodeToString(payload)
	return part + "." + streamSignature(part, secret), nil
}
func ParseStreamToken(token, secret string) (StreamClaims, error) {
	parts := splitToken(token)
	if len(parts) != 2 {
		return StreamClaims{}, ErrInvalidToken
	}
	expected := streamSignature(parts[0], secret)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(parts[1])) != 1 {
		return StreamClaims{}, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return StreamClaims{}, ErrInvalidToken
	}
	var claims StreamClaims
	if json.Unmarshal(payload, &claims) != nil {
		return StreamClaims{}, ErrInvalidToken
	}
	if claims.Expires < time.Now().Unix() {
		return StreamClaims{}, ErrExpiredToken
	}
	if claims.UserID <= 0 || claims.SessionID <= 0 || claims.ExamID <= 0 {
		return StreamClaims{}, errors.New("invalid stream scope")
	}
	return claims, nil
}
func splitToken(token string) []string {
	for i := 0; i < len(token); i++ {
		if token[i] == '.' {
			return []string{token[:i], token[i+1:]}
		}
	}
	return nil
}
func streamSignature(payload, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte("stream:" + payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
