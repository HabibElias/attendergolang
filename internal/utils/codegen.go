package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

const codeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

// GenerateAttendanceCode builds a cryptographically random uppercase attendance code.
func GenerateAttendanceCode(length int) (string, error) {
	if length < 6 {
		length = 6
	}
	out := make([]byte, length)
	maxIdx := big.NewInt(int64(len(codeAlphabet)))
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", err
		}
		out[i] = codeAlphabet[n.Int64()]
	}
	return string(out), nil
}

// GenerateInstitutionCode returns a readable role-prefixed academic ID (e.g. FAC-4821, STU-1094).
func GenerateInstitutionCode(role string) (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return "", err
	}
	prefix := "STU"
	if role == "teacher" {
		prefix = "FAC"
	}
	return fmt.Sprintf("%s-%04d", prefix, 1000+n.Int64()), nil
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
