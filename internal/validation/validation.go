package validation

import (
	"strings"
)

func IsAlphanumeric(word string) bool {
	if strings.TrimSpace(word) == "" {
		return false
	}

	for _, char := range word {
		if !IsBasic(char) {
			return false
		}
	}

	return true
}

func IsBasic(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
}
