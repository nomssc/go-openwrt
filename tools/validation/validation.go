//               __ _     __       __   _
//  _  __ ___ _ / /(_)___/ /___ _ / /_ (_)___   ___
// | |/ // _ `// // // _  // _ `// __// // _ \ / _ \
// |___/ \_,_//_//_/ \_,_/ \_,_/ \__//_/ \___//_//_/

// Package validation checks the identifiers used by OpenWrt's UCI and init.d
// interfaces. Its checks are intentionally strict: every accepted value
// consists only of ASCII letters, digits, and underscores, so validated input
// is safe to pass to a shell.
package validation

import (
	"strconv"
	"strings"
)

// IsValidPath reports whether v is a valid UCI path of one to three segments in
// the order config, section, option. The section segment may use the anonymous
// section syntax, such as @rule[0]; the other segments must be valid keys.
func IsValidPath(v []string) bool {
	if len(v) == 0 || len(v) > 3 {
		return false
	}

	if len(v) >= 2 {
		if !IsValidSection(v[1]) {
			return false
		}
	}

	for i, key := range v {
		if i == 1 {
			continue
		}

		if !IsValidKey(key) {
			return false
		}
	}

	return true
}

// IsValidKey reports whether s is a valid config, option, or service name: a
// non-empty string of ASCII letters, digits, and underscores.
func IsValidKey(s string) bool {
	if len(s) == 0 {
		return false
	}

	if !isExtraAlphanumeric(s) {
		return false
	}

	return true
}

// IsValidSection reports whether s is a valid section identifier: either a
// plain key or an anonymous section reference of the form @name[index].
func IsValidSection(s string) bool {
	if len(s) == 0 {
		return false
	}

	start, end := 0, len(s)

	if s[0] == '@' {
		start = strings.IndexRune(s, '[')
		end = len(s) - 1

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

		if !isAllowed(char) {
			return false
		}
	}

	return true
}

// IsValidType reports whether s is a valid section type, using the same
// character set as IsValidKey.
func IsValidType(s string) bool {
	if len(s) == 0 {
		return false
	}

	if !isExtraAlphanumeric(s) {
		return false
	}

	return true
}

func isExtraAlphanumeric(s string) bool {
	if strings.TrimSpace(s) == "" {
		return false
	}

	for _, char := range s {
		if !isAllowed(char) {
			return false
		}
	}

	return true
}

func isAllowed(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
}
