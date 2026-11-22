package validation

import (
	"strconv"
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

func IsValidKeys(parts []string) bool {
	n := len(parts)

	if n == 0 || n > 3 {
		return false
	}

	if n >= 2 {
		component := parts[1]
		m := len(component)

		if m == 0 {
			return false
		}

		start, end := 0, m

		if component[0] == '@' {
			start = strings.IndexRune(component, '[')
			end = m - 1

			if start == -1 || component[end] != ']' {
				return false
			}

			_, err := strconv.Atoi(string(component[start+1 : end]))
			if err != nil {
				return false
			}

			end = start
			start = 1
		}

		for i, char := range component {
			if i < start || i >= end {
				continue
			}

			if !IsBasic(char) {
				return false
			}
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
