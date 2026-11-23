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

func (o Option) Value() []string {
	return slices.Clone(o.values)
}

type Section struct {
	name    string
	tt      string
	options []Option
}

func (s Section) Name() string {
	return s.name
}

func (s Section) Type() string {
	return s.tt
}

func (s Section) Option(name ...string) ([]Option, bool) {
	switch len(name) {
	case 0:
		return slices.Clone(s.options), true
	case 1:
		if strings.TrimSpace(name[0]) == "" {
			return nil, false
		}

		var option Option
		var found bool

		for _, o := range s.options {
			if o.name == name[0] {
				option = o
				found = true

				break
			}
		}

		if !found {
			return nil, false
		}

		return []Option{option}, true
	default:
		return nil, false
	}
}

type Poly struct {
	sections []Section
	types    map[string][]string
}

func (p Poly) Section(name ...string) ([]Section, bool) {
	switch len(name) {
	case 0:
		return slices.Clone(p.sections), true
	case 1:
		if strings.TrimSpace(name[0]) == "" {
			return nil, false
		}

		var section Section
		var found bool

		for _, s := range p.sections {
			if s.name == name[0] {
				section = s
				found = true

				break
			}
		}

		if !found {
			return nil, false
		}

		return []Section{section}, true
	default:
		return nil, false
	}
}

func (p Poly) FilterByType(name string) ([]Section, bool) {
	if strings.TrimSpace(name) == "" {
		return nil, false
	}

	filtered, ok := p.types[name]
	if !ok {
		return nil, false
	}

	var sections []Section

	for _, s := range p.sections {
		if !slices.Contains(filtered, s.name) {
			continue
		}

		sections = append(sections, s)
	}

	if len(sections) == 0 {
		return nil, false
	}

	return sections, true
}
