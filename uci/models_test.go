package uci

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Option_Value_Unit(t *testing.T) {
	tests := []struct {
		name   string
		option Option
		want   []string
	}{
		// Valid
		{name: "all values", option: opt("dns", "a", "b", "c"), want: []string{"a", "b", "c"}},
		{name: "single value", option: opt("proto", "static"), want: []string{"static"}},
		{name: "empty string value", option: opt("x", ""), want: []string{""}},

		// Invalid
		{name: "no values", option: opt("dns"), want: nil},
		{name: "nil values", option: Option{name: "dns"}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := noPanic(t, func() []string { return tt.option.Value() })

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

	t.Run("value does not change the option", func(t *testing.T) {
		o := opt("dns", "a", "b")

		_ = o.Value()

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
		ok      bool
	}{
		// Valid
		{name: "all options", section: sec("lan", "interface", proto, dns), want: []Option{proto, dns}, ok: true},
		{name: "all options keep the order", section: sec("lan", "interface", dns, proto, empty), want: []Option{dns, proto, empty}, ok: true},
		{name: "single option", section: sec("lan", "interface", proto), want: []Option{proto}, ok: true},
		{name: "first by name", section: sec("lan", "interface", proto, dns), names: []string{"proto"}, want: []Option{proto}, ok: true},
		{name: "last by name", section: sec("lan", "interface", proto, dns), names: []string{"dns"}, want: []Option{dns}, ok: true},
		{name: "option with an empty value", section: sec("lan", "interface", proto, empty), names: []string{"empty"}, want: []Option{empty}, ok: true},
		{name: "first of the same names", section: sec("lan", "interface", opt("a", "1"), opt("a", "2")), names: []string{"a"}, want: []Option{opt("a", "1")}, ok: true},
		{name: "empty names slice", section: sec("lan", "interface", proto), names: []string{}, want: []Option{proto}, ok: true},

		// Valid: no names asks for all of them, even when there are none
		{name: "no options", section: sec("lan", "interface"), want: nil, ok: true},
		{name: "nil options", section: Section{name: "lan"}, want: nil, ok: true},

		// Invalid
		{name: "no options by name", section: sec("lan", "interface"), names: []string{"proto"}, want: nil, ok: false},
		{name: "unknown name", section: sec("lan", "interface", proto), names: []string{"missing"}, want: nil, ok: false},
		{name: "name in another case", section: sec("lan", "interface", proto), names: []string{"Proto"}, want: nil, ok: false},
		{name: "name with a space around", section: sec("lan", "interface", proto), names: []string{" proto "}, want: nil, ok: false},
		{name: "prefix of a name", section: sec("lan", "interface", proto), names: []string{"prot"}, want: nil, ok: false},
		{name: "empty name", section: sec("lan", "interface", proto, empty), names: []string{""}, want: nil, ok: false},
		{name: "empty name when an option has an empty name", section: sec("lan", "interface", opt("", "x")), names: []string{""}, want: nil, ok: false},
		{name: "blank name", section: sec("lan", "interface", proto), names: []string{"  "}, want: nil, ok: false},
		{name: "tab name", section: sec("lan", "interface", proto), names: []string{"\t"}, want: nil, ok: false},
		{name: "newline name", section: sec("lan", "interface", proto), names: []string{"\n"}, want: nil, ok: false},
		{name: "blank name when an option has a blank name", section: sec("lan", "interface", opt(" ", "x")), names: []string{" "}, want: nil, ok: false},
		{name: "two names", section: sec("lan", "interface", proto, dns), names: []string{"proto", "dns"}, want: nil, ok: false},
		{name: "two equal names", section: sec("lan", "interface", proto), names: []string{"proto", "proto"}, want: nil, ok: false},
		{name: "three names", section: sec("lan", "interface", proto, dns), names: []string{"a", "b", "c"}, want: nil, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := noPanic2(t, func() ([]Option, bool) { return tt.section.Option(tt.names...) })

			require.Equal(t, tt.want, got)
			require.Equal(t, tt.ok, ok)

			if tt.want == nil {
				require.Nil(t, got)
			}
		})
	}

	t.Run("all options are a copy", func(t *testing.T) {
		s := sec("lan", "interface", proto, dns)

		got, ok := s.Option()
		require.True(t, ok)

		got[0] = opt("changed", "x")

		all, _ := s.Option()
		require.Equal(t, []Option{proto, dns}, all)
	})

	t.Run("an option by name is a copy", func(t *testing.T) {
		s := sec("lan", "interface", proto, dns)

		got, ok := s.Option("proto")
		require.True(t, ok)

		got[0] = opt("changed", "x")

		all, _ := s.Option()
		require.Equal(t, []Option{proto, dns}, all)
	})

	t.Run("option does not change the section", func(t *testing.T) {
		s := sec("lan", "interface", proto, dns)

		_, _ = s.Option()
		_, _ = s.Option("proto")
		_, _ = s.Option("missing")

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
		ok    bool
	}{
		// Valid
		{name: "all sections", poly: poly(lan, wan), want: []Section{lan, wan}, ok: true},
		{name: "all sections keep the order", poly: poly(wan, rule, lan), want: []Section{wan, rule, lan}, ok: true},
		{name: "single section", poly: poly(lan), want: []Section{lan}, ok: true},
		{name: "first by name", poly: poly(lan, wan), names: []string{"lan"}, want: []Section{lan}, ok: true},
		{name: "last by name", poly: poly(lan, wan), names: []string{"wan"}, want: []Section{wan}, ok: true},
		{name: "anonymous section", poly: poly(lan, rule), names: []string{"@rule[0]"}, want: []Section{rule}, ok: true},
		{name: "section without options", poly: poly(lan, noOptions), names: []string{"bare"}, want: []Section{noOptions}, ok: true},
		{name: "first of the same names", poly: poly(sec("a", "x"), sec("a", "y")), names: []string{"a"}, want: []Section{sec("a", "x")}, ok: true},
		{name: "empty names slice", poly: poly(lan), names: []string{}, want: []Section{lan}, ok: true},

		// Valid: no names asks for all of them, even when there are none
		{name: "no sections", poly: Poly{}, want: nil, ok: true},
		{name: "empty sections", poly: poly(), want: nil, ok: true},

		// Invalid
		{name: "no sections by name", poly: Poly{}, names: []string{"lan"}, want: nil, ok: false},
		{name: "unknown name", poly: poly(lan, wan), names: []string{"missing"}, want: nil, ok: false},
		{name: "type instead of a name", poly: poly(lan, wan), names: []string{"interface"}, want: nil, ok: false},
		{name: "name in another case", poly: poly(lan), names: []string{"LAN"}, want: nil, ok: false},
		{name: "name with a space around", poly: poly(lan), names: []string{" lan"}, want: nil, ok: false},
		{name: "prefix of a name", poly: poly(lan), names: []string{"la"}, want: nil, ok: false},
		{name: "empty name", poly: poly(lan), names: []string{""}, want: nil, ok: false},
		{name: "empty name when a section has an empty name", poly: poly(sec("", "x")), names: []string{""}, want: nil, ok: false},
		{name: "blank name", poly: poly(lan), names: []string{"   "}, want: nil, ok: false},
		{name: "tab name", poly: poly(lan), names: []string{"\t"}, want: nil, ok: false},
		{name: "newline name", poly: poly(lan), names: []string{"\n"}, want: nil, ok: false},
		{name: "blank name when a section has a blank name", poly: poly(sec(" ", "x")), names: []string{" "}, want: nil, ok: false},
		{name: "two names", poly: poly(lan, wan), names: []string{"lan", "wan"}, want: nil, ok: false},
		{name: "two equal names", poly: poly(lan), names: []string{"lan", "lan"}, want: nil, ok: false},
		{name: "three names", poly: poly(lan, wan), names: []string{"a", "b", "c"}, want: nil, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := noPanic2(t, func() ([]Section, bool) { return tt.poly.Section(tt.names...) })

			require.Equal(t, tt.want, got)
			require.Equal(t, tt.ok, ok)

			if tt.want == nil {
				require.Nil(t, got)
			}
		})
	}

	t.Run("all sections are a copy", func(t *testing.T) {
		p := poly(lan, wan)

		got, ok := p.Section()
		require.True(t, ok)

		got[0] = sec("changed", "x")

		all, _ := p.Section()
		require.Equal(t, []Section{lan, wan}, all)
	})

	t.Run("a section by name is a copy", func(t *testing.T) {
		p := poly(lan, wan)

		got, ok := p.Section("lan")
		require.True(t, ok)

		got[0] = sec("changed", "x")

		all, _ := p.Section()
		require.Equal(t, []Section{lan, wan}, all)
	})

	t.Run("section does not change the poly", func(t *testing.T) {
		p := Poly{sections: []Section{lan, wan}, types: map[string][]string{"interface": {"lan", "wan"}}}

		_, _ = p.Section()
		_, _ = p.Section("lan")
		_, _ = p.Section("missing")

		require.Equal(t, Poly{sections: []Section{lan, wan}, types: map[string][]string{"interface": {"lan", "wan"}}}, p)
	})
}

func Test_Poly_FilterByType_Unit(t *testing.T) {
	lan := sec("lan", "interface", opt("proto", "static"))
	wan := sec("wan", "interface", opt("proto", "dhcp"))
	rule := sec("@rule[0]", "rule", opt("target", "ACCEPT"))
	zone := sec("@zone[0]", "zone")

	all := []Section{lan, rule, wan, zone}
	types := map[string][]string{
		"interface": {"lan", "wan"},
		"rule":      {"@rule[0]"},
		"zone":      {"@zone[0]"},
	}

	tests := []struct {
		name  string
		poly  Poly
		ftype string
		want  []Section
		ok    bool
	}{
		// Valid
		{name: "several sections", poly: Poly{sections: all, types: types}, ftype: "interface", want: []Section{lan, wan}, ok: true},
		{name: "single section", poly: Poly{sections: all, types: types}, ftype: "rule", want: []Section{rule}, ok: true},
		{name: "section without options", poly: Poly{sections: all, types: types}, ftype: "zone", want: []Section{zone}, ok: true},
		{
			name: "order of the sections, not of the types",
			poly: Poly{sections: all, types: map[string][]string{"interface": {"wan", "lan"}}}, ftype: "interface",
			want: []Section{lan, wan}, ok: true,
		},
		{
			name: "every section is of the type",
			poly: Poly{sections: []Section{lan, wan}, types: map[string][]string{"interface": {"lan", "wan"}}}, ftype: "interface",
			want: []Section{lan, wan}, ok: true,
		},
		{
			name: "only the listed sections",
			poly: Poly{sections: all, types: map[string][]string{"interface": {"wan"}}}, ftype: "interface",
			want: []Section{wan}, ok: true,
		},

		// Invalid
		{name: "zero poly", poly: Poly{}, ftype: "interface", want: nil, ok: false},
		{name: "nil types", poly: Poly{sections: all}, ftype: "interface", want: nil, ok: false},
		{name: "empty types", poly: Poly{sections: all, types: map[string][]string{}}, ftype: "interface", want: nil, ok: false},
		{name: "no sections", poly: Poly{types: types}, ftype: "interface", want: nil, ok: false},
		{name: "unknown type", poly: Poly{sections: all, types: types}, ftype: "missing", want: nil, ok: false},
		{name: "type in another case", poly: Poly{sections: all, types: types}, ftype: "Interface", want: nil, ok: false},
		{name: "type with a space around", poly: Poly{sections: all, types: types}, ftype: " interface", want: nil, ok: false},
		{name: "section name instead of a type", poly: Poly{sections: all, types: types}, ftype: "lan", want: nil, ok: false},
		{name: "type with no names", poly: Poly{sections: all, types: map[string][]string{"interface": {}}}, ftype: "interface", want: nil, ok: false},
		{name: "type with a nil list", poly: Poly{sections: all, types: map[string][]string{"interface": nil}}, ftype: "interface", want: nil, ok: false},
		{name: "type with names of missing sections", poly: Poly{sections: all, types: map[string][]string{"interface": {"gone"}}}, ftype: "interface", want: nil, ok: false},
		{name: "empty type", poly: Poly{sections: all, types: types}, ftype: "", want: nil, ok: false},
		{name: "empty type that is in the types", poly: Poly{sections: all, types: map[string][]string{"": {"lan"}}}, ftype: "", want: nil, ok: false},
		{name: "blank type", poly: Poly{sections: all, types: types}, ftype: "  ", want: nil, ok: false},
		{name: "tab type", poly: Poly{sections: all, types: map[string][]string{"\t": {"lan"}}}, ftype: "\t", want: nil, ok: false},
		{name: "newline type", poly: Poly{sections: all, types: types}, ftype: "\n", want: nil, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := noPanic2(t, func() ([]Section, bool) { return tt.poly.FilterByType(tt.ftype) })

			require.Equal(t, tt.want, got)
			require.Equal(t, tt.ok, ok)

			if tt.want == nil {
				require.Nil(t, got)
			}
		})
	}

	t.Run("result does not share storage with the poly", func(t *testing.T) {
		p := Poly{sections: []Section{lan, wan}, types: map[string][]string{"interface": {"lan", "wan"}}}

		got, ok := p.FilterByType("interface")
		require.True(t, ok)

		got[0] = sec("changed", "x")

		require.Equal(t, []Section{lan, wan}, p.sections)

		again, _ := p.FilterByType("interface")
		require.Equal(t, []Section{lan, wan}, again)
	})

	t.Run("filter does not change the poly", func(t *testing.T) {
		p := Poly{sections: append([]Section(nil), all...), types: map[string][]string{"interface": {"wan", "lan"}}}

		_, _ = p.FilterByType("interface")
		_, _ = p.FilterByType("missing")

		require.Equal(t, all, p.sections)
		require.Equal(t, map[string][]string{"interface": {"wan", "lan"}}, p.types)
	})

	t.Run("works on what the converter builds", func(t *testing.T) {
		p, ok := toPoly(testLines(
			"network.lan=interface",
			"network.lan.proto='static'",
			"network.wan=interface",
			"network.wan.proto='dhcp'",
			"network.@rule[0]=rule",
			"network.@rule[0].target='ACCEPT'",
		))
		require.True(t, ok)

		interfaces, ok := p.FilterByType("interface")
		require.True(t, ok)
		require.Equal(t, []Section{
			sec("lan", "interface", opt("proto", "static")),
			sec("wan", "interface", opt("proto", "dhcp")),
		}, interfaces)

		rules, ok := p.FilterByType("rule")
		require.True(t, ok)
		require.Equal(t, []Section{sec("@rule[0]", "rule", opt("target", "ACCEPT"))}, rules)
	})
}
