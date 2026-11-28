package uci

import "strings"

func sanitize(s string) string {
	if strings.TrimSpace(s) == "" {
		return ""
	}

	sanitized := strings.ReplaceAll(s, `'\''`, `'`)

	return sanitized
}
