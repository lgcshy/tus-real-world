package token

import (
	"testing"
	"time"
)

func TestIssueAndVerify(t *testing.T) {
	secret := []byte("secret-key")
	now := time.Unix(1700000000, 0)
	tok, err := Issue(secret, now, 15*time.Minute)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	claims, err := Verify(secret, tok, now.Add(10*time.Minute))
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if claims.ExpiresAt != now.Add(15*time.Minute).Unix() {
		t.Fatalf("unexpected expiry: %d", claims.ExpiresAt)
	}
}

func TestVerifyExpiredToken(t *testing.T) {
	secret := []byte("secret-key")
	now := time.Unix(1700000000, 0)
	tok, err := Issue(secret, now, time.Minute)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	_, err = Verify(secret, tok, now.Add(2*time.Minute))
	if err == nil {
		t.Fatalf("Verify() expected error, got nil")
	}
}

func TestVerifySignatureIgnoresExpiry(t *testing.T) {
	secret := []byte("secret-key")
	now := time.Unix(1700000000, 0)
	tok, err := Issue(secret, now, time.Minute)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	if _, err := VerifySignature(secret, tok); err != nil {
		t.Fatalf("VerifySignature() error = %v", err)
	}
}
