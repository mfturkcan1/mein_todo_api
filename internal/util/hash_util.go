package util

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func HashAndSalt(pwd []byte) string {
	hash, err := bcrypt.GenerateFromPassword(pwd, 10) // min - 4
	if err != nil {
		_, _ = fmt.Printf("password could be generated %v", err)
	}
	return string(hash)
}

func ComparePasswords(hashedPwd string, plainPwd []byte) bool {
	byteHash := []byte(hashedPwd)
	err := bcrypt.CompareHashAndPassword(byteHash, plainPwd)
	if err != nil {
		_, _ = fmt.Printf("passwords does not matches %v", err)
		return false
	}

	return true
}
