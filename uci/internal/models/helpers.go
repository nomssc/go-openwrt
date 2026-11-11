package models

import "sort"

// Opt builds the Option that the model is expected to produce for the values.
func opt(name string, values ...string) Option {
	return Option{name: name, values: values, vcount: len(values)}
}

// Comp builds the Component that the model is expected to produce.
func comp(name string, options ...Option) Component {
	return Component{name: name, options: options, ocount: len(options)}
}

// Normalize returns a copy of cs whose options are sorted by name. The model
// builds options from a map, so their order is not defined.
func normalize(cs []Component) []Component {
	if cs == nil {
		return nil
	}

	out := make([]Component, len(cs))

	for i, c := range cs {
		options := append([]Option(nil), c.options...)

		sort.Slice(options, func(a, b int) bool { return options[a].name < options[b].name })

		c.options = options
		out[i] = c
	}

	return out
}

// SortByName returns a copy of cs sorted by component name. The model builds
// the result of All from a map, so the order of components is not defined.
func sortByName(cs []Component) []Component {
	if cs == nil {
		return nil
	}

	out := append([]Component(nil), cs...)

	sort.Slice(out, func(a, b int) bool { return out[a].name < out[b].name })

	return out
}
