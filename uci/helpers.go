package uci

import (
	"bytes"
	"github.com/nomssc/go-openwrt/tools/validation"
	"strings"
)

func toPoly(s string) (Poly, bool) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return Poly{}, false
	}

	splitted := strings.Split(trimmed, "\n")

	var service string
	var sections []Section

	names := make(map[string]struct{})

	for i := 0; i < len(splitted); i++ {
		ttkeys, tt := toEntry(splitted[i])
		if len(ttkeys) != 2 || !validation.IsValidPath(ttkeys) || !validation.IsValidType(tt) {
			return Poly{}, false
		}

		ttkey0 := ttkeys[0]
		ttkey1 := ttkeys[1]

		if service != "" && ttkey0 != service {
			return Poly{}, false
		}

		service = ttkey0

		var options []Option

		for j := i + 1; j < len(splitted); j++ {
			okeys, values := toEntry(splitted[j])
			if !validation.IsValidPath(okeys) {
				return Poly{}, false
			}

			if len(okeys) != 3 {
				i = j - 1

				break
			}

			okey0 := okeys[0]
			okey1 := okeys[1]
			okey2 := okeys[2]

			if okey0 != service || okey1 != ttkey1 {
				return Poly{}, false
			}

			var buf bytes.Buffer
			var closed bool

			if strings.HasPrefix(values, "'") {
				for k := j; k < len(splitted); k++ {
					if values == "" {
						values = strings.TrimSpace(splitted[k])
					}

					buf.WriteString(values)

					if strings.HasSuffix(values, "'") {
						j = k
						closed = true

						break
					}

					buf.WriteString(" ")
					values = ""
				}
			}

			if !closed {
				return Poly{}, false
			}

			data := toData(buf.String())
			if len(data) == 0 {
				return Poly{}, false
			}

			option := Option{name: okey2, values: data}

			replaced := false

			for i, _ := range options {
				if options[i].name == option.name {
					options[i] = option
					replaced = true

					break
				}
			}

			if !replaced {
				options = append(options, option)
			}

			i = j
		}

		if len(options) == 0 {
			continue
		}

		if _, ok := names[ttkey1]; ok {
			return Poly{}, false
		}

		names[ttkey1] = struct{}{}

		sections = append(sections, Section{name: ttkey1, tt: tt, options: options})
	}

	if len(sections) == 0 {
		return Poly{}, false
	}

	poly := Poly{sections: sections, types: make(map[string][]string)}

	for _, section := range sections {
		poly.types[section.tt] = append(poly.types[section.tt], section.name)
	}

	return poly, true
}

func toType(s string) (string, bool) {
	tt := strings.TrimSpace(s)
	if tt == "" {
		return "", false
	}

	splitted := strings.Split(tt, "\n")
	if len(splitted) != 1 {
		return "", false
	}

	if !validation.IsValidType(tt) {
		return "", false
	}

	return tt, true
}

func toValue(s string) ([]string, bool) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil, false
	}

	splitted := strings.Split(trimmed, "\n")

	var buf bytes.Buffer

	for i := 0; i < len(splitted); i++ {
		buf.WriteString(strings.TrimSpace(splitted[i]))

		if i < len(splitted)-1 {
			buf.WriteString(" ")
		}
	}

	data := toData(buf.String())
	if len(data) == 0 {
		return nil, false
	}

	return data, true
}

func toEntry(s string) ([]string, string) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil, ""
	}

	splitted := strings.SplitN(trimmed, "=", 2)

	if len(splitted) != 2 {
		return nil, ""
	}

	keys := strings.Split(splitted[0], ".")
	if len(keys) == 0 || len(keys) > 3 {
		return nil, ""
	}

	value := splitted[1]
	if strings.TrimSpace(value) == "" {
		return nil, ""
	}

	return keys, value
}

func toData(s string) []string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}

	splitted := strings.Split(trimmed, "' '")

	var data []string

	for k := 0; k < len(splitted); k++ {
		value := splitted[k]
		if strings.TrimSpace(value) == "" {
			continue
		}

		if k == 0 {
			value = strings.TrimPrefix(value, "'")
		}
		if k == len(splitted)-1 {
			value = strings.TrimSuffix(value, "'")
		}

		value = sanitize(value)
		if value == "" {
			continue
		}

		data = append(data, value)
	}

	if len(data) == 0 {
		return nil
	}

	return data
}

func sanitize(s string) string {
	if strings.TrimSpace(s) == "" {
		return ""
	}

	sanitized := strings.ReplaceAll(s, `'\''`, `'`)

	return sanitized
}
