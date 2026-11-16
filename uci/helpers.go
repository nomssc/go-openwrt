package uci

import (
	"bytes"
	globalvalidation "github.com/nomssc/go-openwrt/internal/validation"
	ucivalidation "github.com/nomssc/go-openwrt/uci/internal/tools/validation"
	"strings"
)

func toPoly(lines string) Poly {
	trimmed := strings.TrimSpace(lines)
	if trimmed == "" {
		return Poly{}
	}

	splitted := strings.Split(trimmed, "\n")
	n := len(splitted)

	var (
		config   string
		sections []Section
		names    = make(map[string]struct{})
	)

	for i := 0; i < n; i++ {
		keys, stype := toEntry(splitted[i])
		if len(keys) != 2 || !ucivalidation.IsValidKeys(keys) || !globalvalidation.IsAlphanumeric(stype) {
			return Poly{}
		}

		service := keys[0]
		component := keys[1]

		if config != "" && service != config {
			return Poly{}
		}

		config = service

		var options []Option

		for j := i + 1; j < n; j++ {
			keys, values := toEntry(splitted[j])
			if !ucivalidation.IsValidKeys(keys) {
				return Poly{}
			}

			if len(keys) != 3 {
				i = j - 1

				break
			}

			if keys[0] != config || keys[1] != component {
				return Poly{}
			}

			var (
				collector bytes.Buffer
				closed    bool
			)

			if strings.HasPrefix(values, "'") {
				for k := j; k < n; k++ {
					if values == "" {
						values = strings.TrimSpace(splitted[k])
					}

					collector.WriteString(values)

					if strings.HasSuffix(values, "'") {
						j = k
						closed = true

						break
					}

					collector.WriteString(" ")
					values = ""
				}
			}

			if !closed {
				return Poly{}
			}

			data := toData(collector.String())
			if len(data) == 0 {
				return Poly{}
			}

			option := Option{name: keys[2], values: data}

			replaced := false

			for p := range options {
				if options[p].name == option.name {
					options[p] = option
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

		if _, ok := names[component]; ok {
			return Poly{}
		}

		names[component] = struct{}{}

		sections = append(sections, Section{name: component, stype: stype, options: options})
	}

	if len(sections) == 0 {
		return Poly{}
	}

	poly := Poly{sections: sections, ctypes: make(map[string][]string)}

	for _, section := range sections {
		poly.ctypes[section.stype] = append(poly.ctypes[section.stype], section.name)
	}

	return poly
}

func toType(lines string) string {
	stype := strings.TrimSpace(lines)
	if stype == "" {
		return ""
	}

	splitted := strings.Split(stype, "\n")
	n := len(splitted)
	if n != 1 {
		return ""
	}

	if !globalvalidation.IsAlphanumeric(stype) {
		return ""
	}

	return stype
}

func toValues(lines string) []string {
	trimmed := strings.TrimSpace(lines)
	if trimmed == "" {
		return nil
	}

	splitted := strings.Split(trimmed, "\n")
	n := len(splitted)

	var collector bytes.Buffer

	for i := 0; i < n; i++ {
		collector.WriteString(strings.TrimSpace(splitted[i]))

		if i < n-1 {
			collector.WriteString(" ")
		}
	}

	data := toData(collector.String())
	if len(data) == 0 {
		return nil
	}

	return data
}

func toEntry(line string) ([]string, string) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return nil, ""
	}

	splitted := strings.SplitN(trimmed, "=", 2)

	if len(splitted) != 2 {
		return nil, ""
	}

	keys := strings.Split(splitted[0], ".")
	n := len(keys)
	if n == 0 || n > 3 {
		return nil, ""
	}

	values := splitted[1]
	if strings.TrimSpace(values) == "" {
		return nil, ""
	}

	return keys, values
}

func toData(values string) []string {
	trimmed := strings.TrimSpace(values)
	if trimmed == "" {
		return nil
	}

	splitted := strings.Split(trimmed, "' '")
	n := len(splitted)

	var data []string

	for k := 0; k < n; k++ {
		value := splitted[k]
		if strings.TrimSpace(value) == "" {
			continue
		}

		if k == 0 {
			value = strings.TrimPrefix(value, "'")
		}
		if k == n-1 {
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

func sanitize(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}

	sanitized := strings.ReplaceAll(value, `'\''`, `'`)

	return sanitized
}
