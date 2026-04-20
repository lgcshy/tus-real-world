package token

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Claims struct {
	ExpiresAt int64
	Nonce     string
}

func Issue(secret []byte, now time.Time, ttl time.Duration) (string, error) {
	if len(secret) == 0 {
		return "", errors.New("secret is required")
	}
	if ttl <= 0 {
		return "", errors.New("ttl must be > 0")
	}

	nonceRaw := make([]byte, 16)
	if _, err := rand.Read(nonceRaw); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	nonce := base64.RawURLEncoding.EncodeToString(nonceRaw)
	exp := now.Add(ttl).Unix()
	payload := strconv.FormatInt(exp, 10) + "." + nonce
	sig := sign(secret, payload)
	return payload + "." + sig, nil
}

func Verify(secret []byte, tok string, now time.Time) (Claims, error) {
	claims, err := VerifySignature(secret, tok)
	if err != nil {
		return Claims{}, err
	}
	if now.Unix() > claims.ExpiresAt {
		return Claims{}, errors.New("token expired")
	}
	return claims, nil
}

func VerifySignature(secret []byte, tok string) (Claims, error) {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return Claims{}, errors.New("invalid token format")
	}

	exp, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return Claims{}, errors.New("invalid token expiry")
	}
	payload := parts[0] + "." + parts[1]
	expected := sign(secret, payload)
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return Claims{}, errors.New("invalid token signature")
	}
	return Claims{ExpiresAt: exp, Nonce: parts[1]}, nil
}

func sign(secret []byte, payload string) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
