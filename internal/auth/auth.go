package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"cbt-be/internal/domain"
)

const (
	hashIterations = 12000
	tokenTTL       = 8 * time.Hour
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("expired token")
)

type Claims struct {
	Subject  int64       `json:"sub"`
	Username string      `json:"username"`
	Name     string      `json:"name"`
	Email    string      `json:"email"`
	Role     domain.Role `json:"role"`
	Expires  int64       `json:"exp"`
}

func HashPassword(password, salt string) string {
	sum := []byte(salt + ":" + password)
	for range hashIterations {
		next := sha256.Sum256(sum)
		sum = append(next[:], []byte(":"+salt+":"+password)...)
	}
	return fmt.Sprintf("sha256$%d$%s$%s", hashIterations, salt, hex.EncodeToString(sum[:32]))
}

func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "sha256" {
		return false
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations != hashIterations {
		return false
	}
	expected := HashPassword(password, parts[2])
	return subtle.ConstantTimeCompare([]byte(expected), []byte(encoded)) == 1
}

func SignToken(user domain.AuthUser, secret string) (string, error) {
	claims := Claims{
		Subject:  user.ID,
		Username: user.Username,
		Name:     user.Name,
		Email:    user.Email,
		Role:     user.Role,
		Expires:  time.Now().Add(tokenTTL).Unix(),
	}
	header := map[string]string{"alg": "HS256", "typ": "JWT"}
	headerBytes, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	claimsBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	headerPart := base64.RawURLEncoding.EncodeToString(headerBytes)
	claimsPart := base64.RawURLEncoding.EncodeToString(claimsBytes)
	unsigned := headerPart + "." + claimsPart
	signature := sign(unsigned, secret)
	return unsigned + "." + signature, nil
}

func ParseToken(token, secret string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrInvalidToken
	}
	unsigned := parts[0] + "." + parts[1]
	expected := sign(unsigned, secret)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(parts[2])) != 1 {
		return Claims{}, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, ErrInvalidToken
	}
	if claims.Expires < time.Now().Unix() {
		return Claims{}, ErrExpiredToken
	}
	return claims, nil
}

func sign(payload, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
