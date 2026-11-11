package helpers

import "github.com/nomssc/go-openwrt/internal/validation"

func IsValidTarget(s string) bool {
	if s == "" {
		return false
	}

	for i, r := range s {
		switch {
		case validation.IsAlphanumeric(r):
		case i > 0 && (r == '.' || r == '-'):
		default:
			return false
		}
	}

	return true
}
