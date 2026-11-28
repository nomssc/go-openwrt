package uci

import (
	"bytes"
	"github.com/nomssc/go-openwrt/tools/validation"
	"strings"
)

func toConfig(raw string) (Config, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return Config{}, false
	}

	splitted := strings.Split(trimmed, "\n")

	var service string
	var sections []Section

	ids := make(map[string]struct{})

	for i := 0; i < len(splitted); i++ {
		ttkeys, tt := parseLine(splitted[i])
		if len(ttkeys) != 2 || !validation.IsValidPath(ttkeys) || !validation.IsValidType(tt) {
			return Config{}, false
		}

		ttkey0 := ttkeys[0]
		ttkey1 := ttkeys[1]

		if service != "" && ttkey0 != service {
			return Config{}, false
		}

		service = ttkey0

		var options []Option

		for j := i + 1; j < len(splitted); j++ {
			okeys, values := parseLine(splitted[j])
			if !validation.IsValidPath(okeys) {
				return Config{}, false
			}

			if len(okeys) != 3 {
				i = j - 1

				break
			}

			okey0 := okeys[0]
			okey1 := okeys[1]
			okey2 := okeys[2]

			if okey0 != service || okey1 != ttkey1 {
				return Config{}, false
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
				return Config{}, false
			}

			data := parseList(buf.String())
			if len(data) == 0 {
				return Config{}, false
			}

			option := Option{name: okey2, list: data}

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

		if _, ok := ids[ttkey1]; ok {
			return Config{}, false
		}

		ids[ttkey1] = struct{}{}
		sections = append(sections, Section{id: ttkey1, tt: tt, options: options})
	}

	if len(sections) == 0 {
		return Config{}, false
	}

	config := Config{sections: sections, types: make(map[string][]string)}

	for _, section := range sections {
		config.types[section.tt] = append(config.types[section.tt], section.id)
	}

	return config, true
}

func toType(raw string) (string, bool) {
	tt := strings.TrimSpace(raw)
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

func toList(raw string) ([]string, bool) {
	trimmed := strings.TrimSpace(raw)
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

	list := parseList(buf.String())
	if len(list) == 0 {
		return nil, false
	}

	return list, true
}

func parseLine(raw string) ([]string, string) {
	trimmed := strings.TrimSpace(raw)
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

	list := splitted[1]
	if strings.TrimSpace(list) == "" {
		return nil, ""
	}

	return keys, list
}

func parseList(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}

	splitted := strings.Split(trimmed, "' '")

	var list []string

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

		list = append(list, value)
	}

	if len(list) == 0 {
		return nil
	}

	return list
}
