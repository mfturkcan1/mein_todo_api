package util

import (
	"strings"
	"unicode"
)

func TruncateSimple(s string, maxLength int) string {
	if len(s) <= maxLength {
		return s
	}
	return s[:maxLength-3] + "..."
}

func Truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || s == "" {
		return ""
	}

	r := []rune(s)
	if len(r) <= max {
		return s
	}

	cut := max
	lastSpace := -1
	lastPunct := -1
	for i := 0; i < max; i++ {
		switch r[i] {
		case '.', '!', '?':
			lastPunct = i
		case ' ', '\u00A0', '\t', '\n':
			lastSpace = i
		}
	}

	switch {
	case lastPunct >= int(float64(max)*0.6):
		cut = lastPunct + 1
	case lastSpace >= int(float64(max)*0.6):
		cut = lastSpace
	}

	out := strings.TrimRightFunc(string(r[:cut]), unicode.IsSpace)
	return out + "…"
}

func TrimPtr(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}

func HasDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			return true
		}
	}
	return false
}

func HasSpecial(s string) bool {
	const specials = `.,?!@#$%^&*()-_=+[]{}<>|/:;~'"`
	for i := 0; i < len(s); i++ {
		if strings.ContainsRune(specials, rune(s[i])) {
			return true
		}
	}
	return false
}

func CountDigits(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			n++
		}
	}
	return n
}

func AllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
