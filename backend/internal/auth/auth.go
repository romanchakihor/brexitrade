package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type tokenPayload struct {
	Role string `json:"role"`
	Exp  int64  `json:"exp"`
}

func VerifyPIN(inputPIN, expectedPIN string) bool {
	a := strings.TrimSpace(inputPIN)
	b := strings.TrimSpace(expectedPIN)
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func IssueToken(secret string, ttl time.Duration) (string, time.Time, error) {
	exp := time.Now().UTC().Add(ttl)
	payloadBytes, err := json.Marshal(tokenPayload{
		Role: "admin",
		Exp:  exp.Unix(),
	})
	if err != nil {
		return "", time.Time{}, err
	}
	encodedPayload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	sig := sign(encodedPayload, secret)
	return encodedPayload + "." + sig, exp, nil
}

func ValidateToken(tokenStr, secret string) error {
	parts := strings.Split(tokenStr, ".")
	if len(parts) != 2 {
		return errors.New("malformed token")
	}
	expectedSig := sign(parts[0], secret)
	if subtle.ConstantTimeCompare([]byte(parts[1]), []byte(expectedSig)) != 1 {
		return errors.New("invalid token signature")
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return errors.New("invalid token encoding")
	}
	var p tokenPayload
	if err := json.Unmarshal(payloadBytes, &p); err != nil {
		return errors.New("invalid token payload")
	}
	if p.Role != "admin" {
		return errors.New("insufficient role")
	}
	if time.Now().UTC().Unix() > p.Exp {
		return errors.New("token expired")
	}
	return nil
}

func sign(data, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func RequireAdmin(secret string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Необхідна авторизація адміністратора"}`))
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if err := ValidateToken(token, secret); err != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Сесія адміністратора недійсна або завершилась"}`))
			return
		}
		next(w, r)
	}
}
