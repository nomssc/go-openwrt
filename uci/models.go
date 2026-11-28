package uci

import (
	"slices"
	"strings"
)

type Option struct {
	name string
	list []string
}

func (o Option) Name() string {
	return o.name
}

func (o Option) List() []string {
	return slices.Clone(o.list)
}

func (o Option) Value() string {
	if len(o.list) == 0 {
		return ""
	}

	return o.list[0]
}

type Section struct {
	id      string
	tt      string
	options []Option
}

func (s Section) ID() string {
	return s.id
}

func (s Section) Type() string {
	return s.tt
}

func (s Section) All() []Option {
	if len(s.options) == 0 {
		return nil
	}

	return slices.Clone(s.options)
}

func (s Section) Option(name string) (Option, bool) {
	if strings.TrimSpace(name) == "" {
		return Option{}, false
	}

	for _, o := range s.options {
		if o.name == name {
			return o, true
		}
	}

	return Option{}, false
}

type Config struct {
	sections []Section

	types map[string][]string
}

func (c Config) All() []Section {
	return slices.Clone(c.sections)
}

func (c Config) Section(id string) (Section, bool) {
	if strings.TrimSpace(id) == "" {
		return Section{}, false
	}

	for _, s := range c.sections {
		if s.id == id {
			return s, true
		}
	}

	return Section{}, false
}

func (c Config) FilterByType(name string) ([]Section, bool) {
	if strings.TrimSpace(name) == "" {
		return nil, false
	}

	filtered, ok := c.types[name]
	if !ok {
		return nil, false
	}

	var sections []Section

	for _, s := range c.sections {
		if !slices.Contains(filtered, s.id) {
			continue
		}

		sections = append(sections, s)
	}

	if len(sections) == 0 {
		return nil, false
	}

	return sections, true
}
