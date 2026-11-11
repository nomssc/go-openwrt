package helpers

import (
	"github.com/nomssc/go-openwrt/internal/validation"
	"strconv"
	"strings"
)

func IsValidPath(v []string) bool {
	n := len(v)

	if n == 0 || n > 3 {
		return false
	}

	if n >= 2 {
		component := v[1]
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

			if !validation.IsAlphanumeric(char) {
				return false
			}
		}
	}

	for i, part := range v {
		if i == 1 {
			continue
		}

		m := len(part)

		if m == 0 {
			return false
		}

		if !validation.IsAlphanumericWord(part) {
			return false
		}
	}

	return true
}
