package conversion

import (
	"bytes"
	"errors"
	"github.com/nomssc/go-openwrt/uci/internal/models"
	"github.com/nomssc/go-openwrt/uci/internal/validation"
	"strings"
)

var (
	ErrConversionForbidData = errors.New("conversion: forbid data")

	ErrConversionRejectedInvalidData = errors.New("conversion: rejected invalid data")
)

func parseLine(s string) ([]string, string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, ""
	}

	record := strings.SplitN(s, "=", 2)

	if len(record) != 2 {
		return nil, ""
	}

	keys := strings.Split(record[0], ".")
	value := record[1]

	return keys, value
}

func parseValues(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	entries := strings.Split(s, "' '")
	n := len(entries)

	var values []string

	for k := 0; k < n; k++ {
		entry := entries[k]

		if k == 0 {
			entry = strings.TrimPrefix(entry, "'")
		}
		if k == n-1 {
			entry = strings.TrimSuffix(entry, "'")
		}

		entry = sanitizeValue(entry)
		if entry == "" {
			return nil
		}

		values = append(values, entry)
	}

	return values
}

func sanitizeValue(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	s = strings.ReplaceAll(s, `'\''`, `'`)

	return s
}

type Conversion struct {
	trustMode bool
}

func New(trustMode bool) *Conversion {
	return &Conversion{trustMode: trustMode}
}

func (c *Conversion) ToPoly(raw string) (*models.Poly, error) {
	p := models.NewPoly()

	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, ErrConversionForbidData
	}

	lines := strings.Split(raw, "\n")
	n := len(lines)

	if n == 0 {
		return nil, ErrConversionForbidData
	}

	var config string

	for i := 0; i < n; i++ {
		path, value := parseLine(lines[i])
		if len(path) == 0 && value == "" {
			return nil, ErrConversionRejectedInvalidData
		}

		if !c.trustMode && (!validation.IsValidPath(path) || !validation.IsAlphanumericWord(value)) {
			return nil, ErrConversionRejectedInvalidData
		}
		if len(path) != 2 {
			return nil, ErrConversionRejectedInvalidData
		}

		service := path[0]
		component := path[1]

		if config != "" && service != config {
			return nil, ErrConversionRejectedInvalidData
		} else {
			config = service
		}

		options := make(map[string][]string)

		for j := i + 1; j < n; j++ {
			path, value := parseLine(lines[j])
			if len(path) == 0 && value == "" {
				return nil, ErrConversionRejectedInvalidData
			}

			if !c.trustMode && !validation.IsValidPath(path) {
				return nil, ErrConversionRejectedInvalidData
			}
			if len(path) != 3 {
				i = j - 1
				break
			}
			if path[0] != config || path[1] != component {
				return nil, ErrConversionRejectedInvalidData
			}

			var multi bytes.Buffer

			if strings.HasPrefix(value, "'") {
				for k := j; k < n; k++ {
					if value == "" {
						value = lines[k]
					}

					multi.WriteString(strings.TrimSpace(value))

					if strings.HasSuffix(value, "'") {
						j = k
						break
					}

					multi.WriteString(" ")
					value = ""
				}
			}

			values := parseValues(multi.String())
			if len(values) == 0 {
				return nil, ErrConversionRejectedInvalidData
			}

			options[path[2]] = values
			i = j
		}

		if len(options) == 0 {
			continue
		}

		p.Index(value, component)
		p.Add(component, options)
	}

	if p.LenM() == 0 && p.LenKinds() == 0 {
		return nil, ErrConversionRejectedInvalidData
	}

	return p, nil
}

func (c *Conversion) ToType(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, ErrConversionForbidData
	}

	lines := strings.Split(raw, "\n")
	n := len(lines)

	if n != 1 {
		return nil, ErrConversionForbidData
	}

	if !c.trustMode && !validation.IsAlphanumericWord(lines[0]) {
		return nil, ErrConversionRejectedInvalidData
	}

	return lines, nil
}

func (c *Conversion) ToValues(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, ErrConversionForbidData
	}

	lines := strings.Split(raw, "\n")
	n := len(lines)

	var multi bytes.Buffer

	for i := 0; i < n; i++ {
		multi.WriteString(strings.TrimSpace(lines[i]))

		if i < n-1 {
			multi.WriteString(" ")
		}
	}

	values := parseValues(multi.String())
	if len(values) == 0 {
		return nil, ErrConversionRejectedInvalidData
	}

	return values, nil
}
