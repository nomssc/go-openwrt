package uci

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Option_Value_Unit(t *testing.T) {
	tests := []struct {
		name     string
		option   Option
		position []int
		want     []string
	}{
		// Valid
		{name: "all values", option: opt("dns", "a", "b", "c"), want: []string{"a", "b", "c"}},
		{name: "single value", option: opt("proto", "static"), want: []string{"static"}},
		{name: "first position", option: opt("dns", "a", "b", "c"), position: []int{0}, want: []string{"a"}},
		{name: "middle position", option: opt("dns", "a", "b", "c"), position: []int{1}, want: []string{"b"}},
		{name: "last position", option: opt("dns", "a", "b", "c"), position: []int{2}, want: []string{"c"}},
		{name: "only position of a single value", option: opt("proto", "static"), position: []int{0}, want: []string{"static"}},
		{name: "empty string value", option: opt("x", ""), position: []int{0}, want: []string{""}},

		// Invalid
		{name: "no values", option: opt("dns"), want: nil},
		{name: "nil values", option: Option{name: "dns"}, want: nil},
		{name: "no values with a position", option: opt("dns"), position: []int{0}, want: nil},
		{name: "position equal to the length", option: opt("dns", "a", "b"), position: []int{2}, want: nil},
		{name: "position past the length", option: opt("dns", "a", "b"), position: []int{99}, want: nil},
		{name: "negative position", option: opt("dns", "a", "b"), position: []int{-1}, want: nil},
		{name: "very negative position", option: opt("dns", "a", "b"), position: []int{-1 << 31}, want: nil},
		{name: "two positions", option: opt("dns", "a", "b", "c"), position: []int{0, 1}, want: nil},
		{name: "three positions", option: opt("dns", "a", "b", "c"), position: []int{0, 1, 2}, want: nil},
		{name: "two equal positions", option: opt("dns", "a", "b"), position: []int{0, 0}, want: nil},
		{name: "empty position slice", option: opt("dns", "a"), position: []int{}, want: []string{"a"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := noPanic(t, func() []string { return tt.option.Value(tt.position...) })

			require.Equal(t, tt.want, got)

			if tt.want == nil {
				require.Nil(t, got)
			}
		})
	}

	t.Run("all values are a copy", func(t *testing.T) {
		o := opt("dns", "a", "b")

		got := o.Value()
		got[0] = "changed"

		require.Equal(t, []string{"a", "b"}, o.Value())
	})

	t.Run("a single value is a copy", func(t *testing.T) {
		o := opt("dns", "a", "b")

		got := o.Value(1)
		got[0] = "changed"

		require.Equal(t, []string{"a", "b"}, o.Value())
	})

	t.Run("value does not change the option", func(t *testing.T) {
		o := opt("dns", "a", "b")

		_ = o.Value()
		_ = o.Value(0)
		_ = o.Value(5)

		require.Equal(t, opt("dns", "a", "b"), o)
	})
}

func Test_Section_Option_Unit(t *testing.T) {
	dns := opt("dns", "1.1.1.1", "8.8.8.8")
	proto := opt("proto", "static")
	empty := opt("empty", "")

	tests := []struct {
		name    string
		section Section
		names   []string
		want    []Option
	}{
		// Valid
		{name: "all options", section: sec("lan", "interface", proto, dns), want: []Option{proto, dns}},
		{name: "all options keep the order", section: sec("lan", "interface", dns, proto, empty), want: []Option{dns, proto, empty}},
		{name: "single option", section: sec("lan", "interface", proto), want: []Option{proto}},
		{name: "first by name", section: sec("lan", "interface", proto, dns), names: []string{"proto"}, want: []Option{proto}},
		{name: "last by name", section: sec("lan", "interface", proto, dns), names: []string{"dns"}, want: []Option{dns}},
		{name: "option with an empty value", section: sec("lan", "interface", proto, empty), names: []string{"empty"}, want: []Option{empty}},
		{name: "first of the same names", section: sec("lan", "interface", opt("a", "1"), opt("a", "2")), names: []string{"a"}, want: []Option{opt("a", "1")}},
		{name: "empty names slice", section: sec("lan", "interface", proto), names: []string{}, want: []Option{proto}},

		// Invalid
		{name: "no options", section: sec("lan", "interface"), want: nil},
		{name: "nil options", section: Section{name: "lan"}, want: nil},
		{name: "no options by name", section: sec("lan", "interface"), names: []string{"proto"}, want: nil},
		{name: "unknown name", section: sec("lan", "interface", proto), names: []string{"missing"}, want: nil},
		{name: "name in another case", section: sec("lan", "interface", proto), names: []string{"Proto"}, want: nil},
		{name: "name with a space around", section: sec("lan", "interface", proto), names: []string{" proto "}, want: nil},
		{name: "prefix of a name", section: sec("lan", "interface", proto), names: []string{"prot"}, want: nil},
		{name: "empty name", section: sec("lan", "interface", proto, empty), names: []string{""}, want: nil},
		{name: "empty name when an option has an empty name", section: sec("lan", "interface", opt("", "x")), names: []string{""}, want: nil},
		{name: "blank name", section: sec("lan", "interface", proto), names: []string{"  "}, want: nil},
		{name: "tab name", section: sec("lan", "interface", proto), names: []string{"\t"}, want: nil},
		{name: "newline name", section: sec("lan", "interface", proto), names: []string{"\n"}, want: nil},
		{name: "blank name when an option has a blank name", section: sec("lan", "interface", opt(" ", "x")), names: []string{" "}, want: nil},
		{name: "two names", section: sec("lan", "interface", proto, dns), names: []string{"proto", "dns"}, want: nil},
		{name: "two equal names", section: sec("lan", "interface", proto), names: []string{"proto", "proto"}, want: nil},
		{name: "three names", section: sec("lan", "interface", proto, dns), names: []string{"a", "b", "c"}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := noPanic(t, func() []Option { return tt.section.Option(tt.names...) })

			require.Equal(t, tt.want, got)

			if tt.want == nil {
				require.Nil(t, got)
			}
		})
	}

	t.Run("all options are a copy", func(t *testing.T) {
		s := sec("lan", "interface", proto, dns)

		got := s.Option()
		got[0] = opt("changed", "x")

		require.Equal(t, []Option{proto, dns}, s.Option())
	})

	t.Run("an option by name is a copy", func(t *testing.T) {
		s := sec("lan", "interface", proto, dns)

		got := s.Option("proto")
		got[0] = opt("changed", "x")

		require.Equal(t, []Option{proto, dns}, s.Option())
	})

	t.Run("option does not change the section", func(t *testing.T) {
		s := sec("lan", "interface", proto, dns)

		_ = s.Option()
		_ = s.Option("proto")
		_ = s.Option("missing")

		require.Equal(t, sec("lan", "interface", proto, dns), s)
	})
}

func Test_Poly_Section_Unit(t *testing.T) {
	lan := sec("lan", "interface", opt("proto", "static"))
	wan := sec("wan", "interface", opt("proto", "dhcp"))
	rule := sec("@rule[0]", "rule", opt("target", "ACCEPT"))
	noOptions := sec("bare", "interface")

	poly := func(sections ...Section) Poly { return Poly{sections: sections} }

	tests := []struct {
		name  string
		poly  Poly
		names []string
		want  []Section
	}{
		// Valid
		{name: "all sections", poly: poly(lan, wan), want: []Section{lan, wan}},
		{name: "all sections keep the order", poly: poly(wan, rule, lan), want: []Section{wan, rule, lan}},
		{name: "single section", poly: poly(lan), want: []Section{lan}},
		{name: "first by name", poly: poly(lan, wan), names: []string{"lan"}, want: []Section{lan}},
		{name: "last by name", poly: poly(lan, wan), names: []string{"wan"}, want: []Section{wan}},
		{name: "anonymous section", poly: poly(lan, rule), names: []string{"@rule[0]"}, want: []Section{rule}},
		{name: "section without options", poly: poly(lan, noOptions), names: []string{"bare"}, want: []Section{noOptions}},
		{name: "first of the same names", poly: poly(sec("a", "x"), sec("a", "y")), names: []string{"a"}, want: []Section{sec("a", "x")}},
		{name: "empty names slice", poly: poly(lan), names: []string{}, want: []Section{lan}},

		// Invalid
		{name: "no sections", poly: Poly{}, want: nil},
		{name: "empty sections", poly: poly(), want: nil},
		{name: "no sections by name", poly: Poly{}, names: []string{"lan"}, want: nil},
		{name: "unknown name", poly: poly(lan, wan), names: []string{"missing"}, want: nil},
		{name: "type instead of a name", poly: poly(lan, wan), names: []string{"interface"}, want: nil},
		{name: "name in another case", poly: poly(lan), names: []string{"LAN"}, want: nil},
		{name: "name with a space around", poly: poly(lan), names: []string{" lan"}, want: nil},
		{name: "prefix of a name", poly: poly(lan), names: []string{"la"}, want: nil},
		{name: "empty name", poly: poly(lan), names: []string{""}, want: nil},
		{name: "empty name when a section has an empty name", poly: poly(sec("", "x")), names: []string{""}, want: nil},
		{name: "blank name", poly: poly(lan), names: []string{"   "}, want: nil},
		{name: "tab name", poly: poly(lan), names: []string{"\t"}, want: nil},
		{name: "newline name", poly: poly(lan), names: []string{"\n"}, want: nil},
		{name: "blank name when a section has a blank name", poly: poly(sec(" ", "x")), names: []string{" "}, want: nil},
		{name: "two names", poly: poly(lan, wan), names: []string{"lan", "wan"}, want: nil},
		{name: "two equal names", poly: poly(lan), names: []string{"lan", "lan"}, want: nil},
		{name: "three names", poly: poly(lan, wan), names: []string{"a", "b", "c"}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := noPanic(t, func() []Section { return tt.poly.Section(tt.names...) })

			require.Equal(t, tt.want, got)

			if tt.want == nil {
				require.Nil(t, got)
			}
		})
	}

	t.Run("all sections are a copy", func(t *testing.T) {
		p := poly(lan, wan)

		got := p.Section()
		got[0] = sec("changed", "x")

		require.Equal(t, []Section{lan, wan}, p.Section())
	})

	t.Run("a section by name is a copy", func(t *testing.T) {
		p := poly(lan, wan)

		got := p.Section("lan")
		got[0] = sec("changed", "x")

		require.Equal(t, []Section{lan, wan}, p.Section())
	})

	t.Run("section does not change the poly", func(t *testing.T) {
		p := Poly{sections: []Section{lan, wan}, ctypes: map[string][]string{"interface": {"lan", "wan"}}}

		_ = p.Section()
		_ = p.Section("lan")
		_ = p.Section("missing")

		require.Equal(t, Poly{sections: []Section{lan, wan}, ctypes: map[string][]string{"interface": {"lan", "wan"}}}, p)
	})
}

func Test_Poly_FilterByType_Unit(t *testing.T) {
	lan := sec("lan", "interface", opt("proto", "static"))
	wan := sec("wan", "interface", opt("proto", "dhcp"))
	rule := sec("@rule[0]", "rule", opt("target", "ACCEPT"))
	zone := sec("@zone[0]", "zone")

	all := []Section{lan, rule, wan, zone}
	ctypes := map[string][]string{
		"interface": {"lan", "wan"},
		"rule":      {"@rule[0]"},
		"zone":      {"@zone[0]"},
	}

	tests := []struct {
		name  string
		poly  Poly
		ftype string
		want  []Section
	}{
		// Valid
		{name: "several sections", poly: Poly{sections: all, ctypes: ctypes}, ftype: "interface", want: []Section{lan, wan}},
		{name: "single section", poly: Poly{sections: all, ctypes: ctypes}, ftype: "rule", want: []Section{rule}},
		{name: "section without options", poly: Poly{sections: all, ctypes: ctypes}, ftype: "zone", want: []Section{zone}},
		{
			name: "order of the sections, not of the types",
			poly: Poly{sections: all, ctypes: map[string][]string{"interface": {"wan", "lan"}}}, ftype: "interface",
			want: []Section{lan, wan},
		},
		{
			name: "every section is of the type",
			poly: Poly{sections: []Section{lan, wan}, ctypes: map[string][]string{"interface": {"lan", "wan"}}}, ftype: "interface",
			want: []Section{lan, wan},
		},
		{
			name: "only the listed sections",
			poly: Poly{sections: all, ctypes: map[string][]string{"interface": {"wan"}}}, ftype: "interface",
			want: []Section{wan},
		},

		// Invalid
		{name: "zero poly", poly: Poly{}, ftype: "interface", want: nil},
		{name: "nil types", poly: Poly{sections: all}, ftype: "interface", want: nil},
		{name: "empty types", poly: Poly{sections: all, ctypes: map[string][]string{}}, ftype: "interface", want: nil},
		{name: "no sections", poly: Poly{ctypes: ctypes}, ftype: "interface", want: nil},
		{name: "unknown type", poly: Poly{sections: all, ctypes: ctypes}, ftype: "missing", want: nil},
		{name: "type in another case", poly: Poly{sections: all, ctypes: ctypes}, ftype: "Interface", want: nil},
		{name: "type with a space around", poly: Poly{sections: all, ctypes: ctypes}, ftype: " interface", want: nil},
		{name: "section name instead of a type", poly: Poly{sections: all, ctypes: ctypes}, ftype: "lan", want: nil},
		{name: "type with no names", poly: Poly{sections: all, ctypes: map[string][]string{"interface": {}}}, ftype: "interface", want: nil},
		{name: "type with a nil list", poly: Poly{sections: all, ctypes: map[string][]string{"interface": nil}}, ftype: "interface", want: nil},
		{name: "type with names of missing sections", poly: Poly{sections: all, ctypes: map[string][]string{"interface": {"gone"}}}, ftype: "interface", want: nil},
		{name: "empty type", poly: Poly{sections: all, ctypes: ctypes}, ftype: "", want: nil},
		{name: "empty type that is in the types", poly: Poly{sections: all, ctypes: map[string][]string{"": {"lan"}}}, ftype: "", want: nil},
		{name: "blank type", poly: Poly{sections: all, ctypes: ctypes}, ftype: "  ", want: nil},
		{name: "tab type", poly: Poly{sections: all, ctypes: map[string][]string{"\t": {"lan"}}}, ftype: "\t", want: nil},
		{name: "newline type", poly: Poly{sections: all, ctypes: ctypes}, ftype: "\n", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := noPanic(t, func() []Section { return tt.poly.FilterByType(tt.ftype) })

			require.Equal(t, tt.want, got)

			if tt.want == nil {
				require.Nil(t, got)
			}
		})
	}

	t.Run("result does not share storage with the poly", func(t *testing.T) {
		p := Poly{sections: []Section{lan, wan}, ctypes: map[string][]string{"interface": {"lan", "wan"}}}

		got := p.FilterByType("interface")
		got[0] = sec("changed", "x")

		require.Equal(t, []Section{lan, wan}, p.sections)
		require.Equal(t, []Section{lan, wan}, p.FilterByType("interface"))
	})

	t.Run("filter does not change the poly", func(t *testing.T) {
		p := Poly{sections: append([]Section(nil), all...), ctypes: map[string][]string{"interface": {"wan", "lan"}}}

		_ = p.FilterByType("interface")
		_ = p.FilterByType("missing")

		require.Equal(t, all, p.sections)
		require.Equal(t, map[string][]string{"interface": {"wan", "lan"}}, p.ctypes)
	})

	t.Run("works on what the converter builds", func(t *testing.T) {
		p := toPoly(testLines(
			"network.lan=interface",
			"network.lan.proto='static'",
			"network.wan=interface",
			"network.wan.proto='dhcp'",
			"network.@rule[0]=rule",
			"network.@rule[0].target='ACCEPT'",
		))

		require.Equal(t, []Section{
			sec("lan", "interface", opt("proto", "static")),
			sec("wan", "interface", opt("proto", "dhcp")),
		}, p.FilterByType("interface"))
		require.Equal(t, []Section{sec("@rule[0]", "rule", opt("target", "ACCEPT"))}, p.FilterByType("rule"))
	})
}
