package models

import "strings"

type Poly struct {
	m map[string]map[string][]string

	kinds map[string][]string
}

func NewPoly() *Poly {
	return &Poly{
		m: make(map[string]map[string][]string),

		kinds: make(map[string][]string),
	}
}

func (p *Poly) Add(component string, options map[string][]string) {
	p.m[component] = options
}

func (p *Poly) Index(kind, component string) {
	p.kinds[kind] = append(p.kinds[kind], component)
}

func (p *Poly) LenM() int {
	return len(p.m)
}

func (p *Poly) LenKinds() int {
	return len(p.kinds)
}

func (p *Poly) M() map[string]map[string][]string {
	return p.m
}

func (p *Poly) Kinds() map[string][]string {
	return p.kinds
}

func (p *Poly) All() ([]Component, bool) {
	var cs []Component

	for component, options := range p.m {
		var ops []Option

		for option, value := range options {
			op := Option{name: option, values: value, vcount: len(value)}

			if op.name == "" || op.vcount == 0 {
				continue
			}

			ops = append(ops, op)
		}

		if len(ops) == 0 {
			continue
		}

		cs = append(cs, Component{name: component, options: ops, ocount: len(ops)})
	}

	if len(cs) == 0 {
		return nil, false
	}

	return cs, true
}

func (p *Poly) View(component string) (Component, bool) {
	if strings.TrimSpace(component) == "" {
		return Component{}, false
	}

	c, ok := p.m[component]
	if !ok {
		return Component{}, false
	}

	var ops []Option

	for option, value := range c {
		op := Option{name: option, values: value, vcount: len(value)}

		if op.name == "" || op.vcount == 0 {
			continue
		}

		ops = append(ops, op)
	}

	if len(ops) == 0 {
		return Component{}, false
	}

	return Component{name: component, options: ops, ocount: len(ops)}, true
}

func (p *Poly) OfKind(ctype string) ([]Component, bool) {
	if strings.TrimSpace(ctype) == "" {
		return nil, false
	}

	components, ok := p.kinds[ctype]
	if !ok {
		return nil, false
	}

	var cs []Component

	for _, component := range components {
		c, ok := p.m[component]
		if !ok {
			continue
		}

		var ops []Option

		for option, value := range c {
			op := Option{name: option, values: value, vcount: len(value)}

			if op.name == "" || op.vcount == 0 {
				continue
			}

			ops = append(ops, op)
		}

		if len(ops) == 0 {
			continue
		}

		cs = append(cs, Component{name: component, options: ops, ocount: len(ops)})
	}

	if len(cs) == 0 {
		return nil, false
	}

	return cs, true
}
