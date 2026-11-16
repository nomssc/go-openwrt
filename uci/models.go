package uci

import (
	"slices"
	"strings"
)

type Option struct {
	name   string
	values []string
}

func (o Option) Name() string {
	return o.name
}

func (o Option) Value(position ...int) []string {
	n := len(o.values)
	if n == 0 {
		return nil
	}

	switch len(position) {
	case 0:
		return slices.Clone(o.values)
	case 1:
		i := position[0]

		if i < 0 || n <= i {
			return nil
		}

		return []string{o.values[i]}
	default:
		return nil
	}
}

type Section struct {
	name    string
	stype   string
	options []Option
}

func (s Section) Name() string {
	return s.name
}

func (s Section) Type() string {
	return s.stype
}

func (s Section) Option(name ...string) []Option {
	n := len(s.options)
	if n == 0 {
		return nil
	}

	switch len(name) {
	case 0:
		return slices.Clone(s.options)
	case 1:
		n := name[0]

		if strings.TrimSpace(n) == "" {
			return nil
		}

		var option Option
		var found bool

		for _, o := range s.options {
			if o.name == n {
				option = o
				found = true

				break
			}
		}

		if !found {
			return nil
		}

		return []Option{option}
	default:
		return nil
	}
}

type Poly struct {
	sections []Section
	ctypes   map[string][]string
}

func (p Poly) Section(name ...string) []Section {
	n := len(p.sections)
	if n == 0 {
		return nil
	}

	switch len(name) {
	case 0:
		return slices.Clone(p.sections)
	case 1:
		n := name[0]

		if strings.TrimSpace(n) == "" {
			return nil
		}

		var section Section
		var found bool

		for _, s := range p.sections {
			if s.name == n {
				section = s
				found = true

				break
			}
		}

		if !found {
			return nil
		}

		return []Section{section}
	default:
		return nil
	}
}

func (p Poly) FilterByType(name string) []Section {
	if strings.TrimSpace(name) == "" {
		return nil
	}

	filtered, ok := p.ctypes[name]
	if !ok {
		return nil
	}

	var sections []Section

	for _, s := range p.sections {
		if !slices.Contains(filtered, s.name) {
			continue
		}

		sections = append(sections, s)
	}

	if len(sections) == 0 {
		return nil
	}

	return sections
}
