package util

import (
	rand "crypto/rand"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
	mathRand "math/rand"
	"strings"
	"time"
)

var crock32 = base32.StdEncoding.WithPadding(base32.NoPadding)

func RandomCrock(n int) string {
	if n <= 0 {
		return ""
	}

	bytesNeeded := (n*5 + 7) / 8

	buf := make([]byte, bytesNeeded)
	if _, err := rand.Read(buf); err != nil {
		r := mathRand.New(mathRand.NewSource(time.Now().UnixNano()))
		for i := range buf {
			buf[i] = byte(r.Intn(256))
		}
	}

	out := crock32.EncodeToString(buf)

	for len(out) < n {
		extra := make([]byte, 1)
		if _, err := rand.Read(extra); err != nil {
			extra[0] = byte(mathRand.Int())
		}
		out += crock32.EncodeToString(extra)
	}

	return strings.ToUpper(out[:n])
}

func RandomHexV2(n int) string {
	if n <= 0 {
		return ""
	}
	nb := (n + 1) / 2

	buf := make([]byte, nb)
	if _, err := rand.Read(buf); err != nil {
		r := mathRand.New(mathRand.NewSource(time.Now().UnixNano()))
		_, _ = r.Read(buf)
	}

	randomHex := hex.EncodeToString(buf)[:n]

	return strings.ToUpper(randomHex)
}

func RandomBase64URL(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func RandomHex(n int) (string, error) {
	bytes := make([]byte, n)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func RandomHexUppercase(n int) (string, error) {
	hex, err := RandomHex(n)
	return strings.ToUpper(hex), err
}

func Generate6DigitCode() (string, error) {
	max := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
