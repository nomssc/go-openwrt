package models

type Option struct {
	name string

	values []string
	vcount int
}

func (o *Option) Name() string {
	return o.name
}

func (o *Option) Count() int {
	return o.vcount
}
