package models

import "slices"

type Component struct {
	name string

	options []Option
	ocount  int
}

func (c *Component) Name() string {
	return c.name
}

func (c *Component) Count() int {
	return c.ocount
}

func (c *Component) Options() []Option {
	return slices.Clone(c.options)
}
