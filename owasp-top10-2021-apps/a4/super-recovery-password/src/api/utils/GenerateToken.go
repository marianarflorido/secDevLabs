package utils

import (
	"crypto/rand"
	"encoding/hex"
	"math/big"
	"fmt"
)

func GenerateToken() (string, error) {
	bytes := make([]byte, 32) // 256 bits
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func GenerateVerificationCode() (string, error) {

	max := big.NewInt(899999) // 999,999 - 100,000 + 1
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("failed to generate random number: %w", err)
	}
	code := int(n.Int64()) + 100000
	return fmt.Sprintf("%06d", code), nil 
}