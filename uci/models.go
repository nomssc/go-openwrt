package uci

import (
	"slices"
	"strings"
)

// Option is a single option in a UCI section. It holds one value or, for a
// list option, several.
type Option struct {
	name string
	list []string
}

// Name returns the option name, such as "proto".
func (o Option) Name() string {
	return o.name
}

// List returns a copy of every value held by the option.
func (o Option) List() []string {
	return slices.Clone(o.list)
}

// Value returns the first value of the option, or an empty string when the
// option holds none.
func (o Option) Value() string {
	if len(o.list) == 0 {
		return ""
	}

	return o.list[0]
}

// Section is a UCI section: a named or anonymous group of options with a type,
// such as "interface".
type Section struct {
	id      string
	tt      string
	options []Option
}

// ID returns the section identifier, such as "lan" or "@rule[0]".
func (s Section) ID() string {
	return s.id
}

// Type returns the section type, such as "interface" or "rule".
func (s Section) Type() string {
	return s.tt
}

// All returns a copy of every option in the section, in output order.
func (s Section) All() []Option {
	if len(s.options) == 0 {
		return nil
	}

	return slices.Clone(s.options)
}

// Option returns the option with the given name and reports whether it exists.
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

// Config is the parsed output of a UCI configuration. It keeps sections in
// output order and indexes them by type for filtering.
type Config struct {
	sections []Section

	types map[string][]string
}

// All returns a copy of every section in the configuration, in output order.
func (c Config) All() []Section {
	return slices.Clone(c.sections)
}

// Section returns the section with the given identifier and reports whether it
// exists.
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

// FilterByType returns every section of the given type, in output order, and
// reports whether any were found.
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
