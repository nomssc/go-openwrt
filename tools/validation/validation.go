package validation

import (
	"strconv"
	"strings"
)

func IsAlphanumeric(s string) bool {
	if strings.TrimSpace(s) == "" {
		return false
	}

	for _, char := range s {
		if !IsBasic(char) {
			return false
		}
	}

	return true
}

func IsBasic(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
}

func IsValidTarget(s string) bool {
	if s == "" {
		return false
	}

	for i, r := range s {
		switch {
		case IsBasic(r):
		case i > 0 && (r == '.' || r == '-'):
		default:
			return false
		}
	}

	return true
}

func IsValidKeys(parts []string) bool {
	n := len(parts)

	if n == 0 || n > 3 {
		return false
	}

	if n >= 2 {
		if !IsValidSection(parts[1]) {
			return false
		}
	}

	for i, part := range parts {
		if i == 1 {
			continue
		}

		m := len(part)

		if m == 0 {
			return false
		}

		if !IsAlphanumeric(part) {
			return false
		}
	}

	return true
}

func IsValidSection(s string) bool {
	n := len(s)

	if n == 0 {
		return false
	}

	start, end := 0, n

	if s[0] == '@' {
		start = strings.IndexRune(s, '[')
		end = n - 1

		if start == -1 || s[end] != ']' {
			return false
		}

		_, err := strconv.Atoi(string(s[start+1 : end]))
		if err != nil {
			return false
		}

		end = start
		start = 1
	}

	for i, char := range s {
		if i < start || i >= end {
			continue
		}

		if !IsBasic(char) {
			return false
		}
	}

	return true
}
