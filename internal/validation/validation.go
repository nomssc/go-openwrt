package validation

import (
	"strings"
)

func IsAlphanumericWord(s string) bool {
	if strings.TrimSpace(s) == "" {
		return false
	}

	for _, char := range s {
		if !IsAlphanumeric(char) {
			return false
		}
	}

	return true
}

func IsAlphanumeric(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
}
