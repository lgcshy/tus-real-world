package share

import (
	"crypto/rand"
	"errors"
)

const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func GenerateCode(length int) (string, error) {
	if length <= 0 {
		return "", errors.New("length must be > 0")
	}

	buf := make([]byte, length)
	randBuf := make([]byte, length)
	if _, err := rand.Read(randBuf); err != nil {
		return "", err
	}

	for i := range buf {
		buf[i] = alphabet[int(randBuf[i])%len(alphabet)]
	}

	return string(buf), nil
}
