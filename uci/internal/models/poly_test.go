package models

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Poly_All_Unit(t *testing.T) {
	tests := []struct {
		name   string
		in     *Poly
		want   []Component
		wantOK bool
	}{
		// Valid
		{
			name:   "single component with single option",
			in:     &Poly{m: map[string]map[string][]string{"lan": {"proto": {"static"}}}},
			want:   []Component{comp("lan", opt("proto", "static"))},
			wantOK: true,
		},
		{
			name: "single component with several options",
			in: &Poly{m: map[string]map[string][]string{
				"lan": {"proto": {"static"}, "ipaddr": {"192.168.1.1"}, "dns": {"8.8.8.8", "8.8.4.4"}},
			}},
			want: []Component{
				comp("lan", opt("dns", "8.8.8.8", "8.8.4.4"), opt("ipaddr", "192.168.1.1"), opt("proto", "static")),
			},
			wantOK: true,
		},
		{
			name: "several components",
			in: &Poly{m: map[string]map[string][]string{
				"lan":      {"proto": {"static"}},
				"wan":      {"proto": {"dhcp"}},
				"loopback": {"device": {"lo"}, "proto": {"static"}},
			}},
			want: []Component{
				comp("lan", opt("proto", "static")),
				comp("loopback", opt("device", "lo"), opt("proto", "static")),
				comp("wan", opt("proto", "dhcp")),
			},
			wantOK: true,
		},
		{
			name: "anonymous sections",
			in: &Poly{m: map[string]map[string][]string{
				"@rule[0]": {"name": {"Allow-DHCP"}},
				"@rule[1]": {"name": {"Allow-Ping"}},
			}},
			want: []Component{
				comp("@rule[0]", opt("name", "Allow-DHCP")),
				comp("@rule[1]", opt("name", "Allow-Ping")),
			},
			wantOK: true,
		},
		{
			name:   "kinds are not required",
			in:     &Poly{m: map[string]map[string][]string{"lan": {"proto": {"static"}}}, kinds: nil},
			want:   []Component{comp("lan", opt("proto", "static"))},
			wantOK: true,
		},
		{
			name: "option with an empty name is skipped",
			in: &Poly{m: map[string]map[string][]string{
				"lan": {"": {"x"}, "proto": {"static"}},
			}},
			want:   []Component{comp("lan", opt("proto", "static"))},
			wantOK: true,
		},
		{
			name: "option without values is skipped",
			in: &Poly{m: map[string]map[string][]string{
				"lan": {"empty": {}, "nothing": nil, "proto": {"static"}},
			}},
			want:   []Component{comp("lan", opt("proto", "static"))},
			wantOK: true,
		},
		{
			name: "component without usable options is skipped",
			in: &Poly{m: map[string]map[string][]string{
				"lan": {"proto": {"static"}},
				"wan": {"": {"x"}, "proto": nil},
				"vpn": {},
				"nil": nil,
			}},
			want:   []Component{comp("lan", opt("proto", "static"))},
			wantOK: true,
		},
		{
			name: "values are passed as they are",
			in: &Poly{m: map[string]map[string][]string{
				"lan": {"opt": {" padded ", "it's", ""}},
			}},
			want:   []Component{comp("lan", opt("opt", " padded ", "it's", ""))},
			wantOK: true,
		},

		// Invalid
		{name: "zero value", in: &Poly{}, want: nil, wantOK: false},
		{name: "nil maps", in: &Poly{m: nil, kinds: nil}, want: nil, wantOK: false},
		{name: "empty map", in: &Poly{m: map[string]map[string][]string{}}, want: nil, wantOK: false},
		{name: "component without options", in: &Poly{m: map[string]map[string][]string{"lan": {}}}, want: nil, wantOK: false},
		{name: "component with nil options", in: &Poly{m: map[string]map[string][]string{"lan": nil}}, want: nil, wantOK: false},
		{name: "only options with empty names", in: &Poly{m: map[string]map[string][]string{"lan": {"": {"x"}}}}, want: nil, wantOK: false},
		{name: "only options without values", in: &Poly{m: map[string]map[string][]string{"lan": {"proto": {}, "ipaddr": nil}}}, want: nil, wantOK: false},
		{
			name:   "no component has usable options",
			in:     &Poly{m: map[string]map[string][]string{"lan": {"": {"x"}}, "wan": {"proto": nil}, "vpn": nil}},
			want:   nil,
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.in.All()

			require.Equal(t, tt.wantOK, ok)
			require.Equal(t, sortByName(tt.want), sortByName(normalize(got)))
		})
	}
}

func Test_Poly_View_Unit(t *testing.T) {
	poly := &Poly{m: map[string]map[string][]string{
		"lan":      {"proto": {"static"}, "ipaddr": {"192.168.1.1"}, "dns": {"8.8.8.8", "8.8.4.4"}},
		"wan":      {"proto": {"dhcp"}},
		"@rule[0]": {"name": {"Allow-DHCP"}},
		"padded":   {"opt": {"x"}},
		"emptyopt": {"": {"x"}, "proto": {"static"}},
		"novalues": {"proto": {}, "ipaddr": nil},
		"noopts":   {},
		"nilopts":  nil,
		"  ":       {"proto": {"static"}},
	}}

	tests := []struct {
		name   string
		in     string
		want   Component
		wantOK bool
	}{
		// Valid
		{name: "single option", in: "wan", want: comp("wan", opt("proto", "dhcp")), wantOK: true},
		{
			name:   "several options",
			in:     "lan",
			want:   comp("lan", opt("dns", "8.8.8.8", "8.8.4.4"), opt("ipaddr", "192.168.1.1"), opt("proto", "static")),
			wantOK: true,
		},
		{name: "anonymous section", in: "@rule[0]", want: comp("@rule[0]", opt("name", "Allow-DHCP")), wantOK: true},
		{name: "option with an empty name is skipped", in: "emptyopt", want: comp("emptyopt", opt("proto", "static")), wantOK: true},

		// Invalid
		{name: "empty name", in: "", wantOK: false},
		{name: "whitespace name", in: " \t\n", wantOK: false},
		{name: "whitespace key present in the map", in: "  ", wantOK: false},
		{name: "unknown component", in: "missing", wantOK: false},
		{name: "name is case sensitive", in: "LAN", wantOK: false},
		{name: "name is not trimmed", in: " lan", wantOK: false},
		{name: "component with trailing space", in: "wan ", wantOK: false},
		{name: "component without options", in: "noopts", wantOK: false},
		{name: "component with nil options", in: "nilopts", wantOK: false},
		{name: "component without usable options", in: "novalues", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := poly.View(tt.in)

			require.Equal(t, tt.wantOK, ok)

			if !tt.wantOK {
				require.Equal(t, Component{}, got)

				return
			}

			require.Equal(t, tt.want, normalize([]Component{got})[0])
		})
	}

	t.Run("built through Add", func(t *testing.T) {
		p := NewPoly()

		p.Add("lan", map[string][]string{"proto": {"static"}, "dns": {"a", "b"}})

		got, ok := p.View("lan")

		require.True(t, ok)
		require.Equal(t, comp("lan", opt("dns", "a", "b"), opt("proto", "static")), normalize([]Component{got})[0])
	})

	t.Run("zero value poly", func(t *testing.T) {
		got, ok := (&Poly{}).View("lan")

		require.False(t, ok)
		require.Equal(t, Component{}, got)
	})
}

func Test_Poly_OfKind_Unit(t *testing.T) {
	poly := &Poly{
		m: map[string]map[string][]string{
			"loopback": {"device": {"lo"}, "proto": {"static"}},
			"lan":      {"proto": {"static"}},
			"br":       {"name": {"br-lan"}},
			"empty":    {"proto": {}},
			"emptyopt": {"": {"x"}},
			"noopts":   {},
			"@rule[0]": {"name": {"Allow-DHCP"}},
			"@rule[1]": {"name": {"Allow-Ping"}},
		},
		kinds: map[string][]string{
			"interface": {"loopback", "lan"},
			"device":    {"br"},
			"rule":      {"@rule[0]", "@rule[1]"},
			"mixed":     {"lan", "empty", "br", "emptyopt", "noopts"},
			"ghost":     {"missing"},
			"ghosts":    {"missing", "lan", "gone"},
			"twice":     {"lan", "lan"},
			"unusable":  {"empty", "emptyopt", "noopts"},
			"none":      {},
			"nil":       nil,
		},
	}

	tests := []struct {
		name   string
		in     string
		want   []Component
		wantOK bool
	}{
		// Valid
		{
			name: "several components of one kind keep the kind order",
			in:   "interface",
			want: []Component{
				comp("loopback", opt("device", "lo"), opt("proto", "static")),
				comp("lan", opt("proto", "static")),
			},
			wantOK: true,
		},
		{name: "single component", in: "device", want: []Component{comp("br", opt("name", "br-lan"))}, wantOK: true},
		{
			name: "anonymous sections",
			in:   "rule",
			want: []Component{
				comp("@rule[0]", opt("name", "Allow-DHCP")),
				comp("@rule[1]", opt("name", "Allow-Ping")),
			},
			wantOK: true,
		},
		{
			name: "components without usable options are skipped",
			in:   "mixed",
			want: []Component{
				comp("lan", opt("proto", "static")),
				comp("br", opt("name", "br-lan")),
			},
			wantOK: true,
		},
		{
			name:   "components missing from the model are skipped",
			in:     "ghosts",
			want:   []Component{comp("lan", opt("proto", "static"))},
			wantOK: true,
		},
		{
			name: "a repeated component is returned each time",
			in:   "twice",
			want: []Component{
				comp("lan", opt("proto", "static")),
				comp("lan", opt("proto", "static")),
			},
			wantOK: true,
		},

		// Invalid
		{name: "empty kind", in: "", wantOK: false},
		{name: "whitespace kind", in: " \t\n", wantOK: false},
		{name: "unknown kind", in: "missing", wantOK: false},
		{name: "kind is case sensitive", in: "Interface", wantOK: false},
		{name: "kind is not trimmed", in: " interface", wantOK: false},
		{name: "kind without components", in: "none", wantOK: false},
		{name: "kind with nil components", in: "nil", wantOK: false},
		{name: "kind whose components are all missing", in: "ghost", wantOK: false},
		{name: "kind whose components are all unusable", in: "unusable", wantOK: false},
		{name: "a component name is not a kind", in: "lan", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := poly.OfKind(tt.in)

			require.Equal(t, tt.wantOK, ok)
			require.Equal(t, tt.want, normalize(got))
		})
	}

	t.Run("built through Add and Index", func(t *testing.T) {
		p := NewPoly()

		p.Add("loopback", map[string][]string{"device": {"lo"}})
		p.Add("lan", map[string][]string{"proto": {"static"}})
		p.Index("interface", "loopback")
		p.Index("interface", "lan")

		got, ok := p.OfKind("interface")

		require.True(t, ok)
		require.Equal(t, []Component{
			comp("loopback", opt("device", "lo")),
			comp("lan", opt("proto", "static")),
		}, normalize(got))
	})

	t.Run("zero value poly", func(t *testing.T) {
		got, ok := (&Poly{}).OfKind("interface")

		require.False(t, ok)
		require.Nil(t, got)
	})

	t.Run("kinds without a matching model", func(t *testing.T) {
		got, ok := (&Poly{kinds: map[string][]string{"interface": {"lan"}}}).OfKind("interface")

		require.False(t, ok)
		require.Nil(t, got)
	})
}

func Test_NewPoly_Unit(t *testing.T) {
	t.Run("starts empty", func(t *testing.T) {
		p := NewPoly()

		require.NotNil(t, p)
		require.NotNil(t, p.M())
		require.NotNil(t, p.Kinds())
		require.Empty(t, p.M())
		require.Empty(t, p.Kinds())
		require.Equal(t, 0, p.LenM())
		require.Equal(t, 0, p.LenKinds())
	})

	t.Run("has nothing to show", func(t *testing.T) {
		p := NewPoly()

		all, ok := p.All()
		require.False(t, ok)
		require.Nil(t, all)

		view, ok := p.View("lan")
		require.False(t, ok)
		require.Equal(t, Component{}, view)

		kind, ok := p.OfKind("interface")
		require.False(t, ok)
		require.Nil(t, kind)
	})

	t.Run("accepts additions right away", func(t *testing.T) {
		p := NewPoly()

		require.NotPanics(t, func() {
			p.Add("lan", map[string][]string{"proto": {"static"}})
			p.Index("interface", "lan")
		})
	})

	t.Run("instances do not share state", func(t *testing.T) {
		first, second := NewPoly(), NewPoly()

		first.Add("lan", map[string][]string{"proto": {"static"}})
		first.Index("interface", "lan")

		require.Equal(t, 1, first.LenM())
		require.Equal(t, 1, first.LenKinds())
		require.Equal(t, 0, second.LenM())
		require.Equal(t, 0, second.LenKinds())
	})
}

func Test_Poly_Add_Unit(t *testing.T) {
	type add struct {
		component string
		options   map[string][]string
	}

	tests := []struct {
		name string
		adds []add
		want map[string]map[string][]string
	}{
		// Valid
		{
			name: "single component",
			adds: []add{{"lan", map[string][]string{"proto": {"static"}}}},
			want: map[string]map[string][]string{"lan": {"proto": {"static"}}},
		},
		{
			name: "several options and values",
			adds: []add{{"lan", map[string][]string{"proto": {"static"}, "dns": {"8.8.8.8", "8.8.4.4"}}}},
			want: map[string]map[string][]string{"lan": {"proto": {"static"}, "dns": {"8.8.8.8", "8.8.4.4"}}},
		},
		{
			name: "several components",
			adds: []add{
				{"lan", map[string][]string{"proto": {"static"}}},
				{"wan", map[string][]string{"proto": {"dhcp"}}},
				{"loopback", map[string][]string{"device": {"lo"}}},
			},
			want: map[string]map[string][]string{
				"lan":      {"proto": {"static"}},
				"wan":      {"proto": {"dhcp"}},
				"loopback": {"device": {"lo"}},
			},
		},
		{
			name: "anonymous section",
			adds: []add{{"@rule[0]", map[string][]string{"name": {"Allow-DHCP"}}}},
			want: map[string]map[string][]string{"@rule[0]": {"name": {"Allow-DHCP"}}},
		},
		{
			name: "adding the same component replaces it",
			adds: []add{
				{"lan", map[string][]string{"proto": {"static"}, "ipaddr": {"192.168.1.1"}}},
				{"lan", map[string][]string{"proto": {"dhcp"}}},
			},
			want: map[string]map[string][]string{"lan": {"proto": {"dhcp"}}},
		},
		{
			name: "adding the same component does not touch the others",
			adds: []add{
				{"lan", map[string][]string{"proto": {"static"}}},
				{"wan", map[string][]string{"proto": {"dhcp"}}},
				{"lan", map[string][]string{"proto": {"none"}}},
			},
			want: map[string]map[string][]string{
				"lan": {"proto": {"none"}},
				"wan": {"proto": {"dhcp"}},
			},
		},
		{
			name: "values are stored as they are",
			adds: []add{{"lan", map[string][]string{"opt": {" padded ", "it's", ""}}}},
			want: map[string]map[string][]string{"lan": {"opt": {" padded ", "it's", ""}}},
		},
		{
			name: "empty options are stored",
			adds: []add{{"lan", map[string][]string{}}},
			want: map[string]map[string][]string{"lan": {}},
		},
		{
			name: "nil options are stored",
			adds: []add{{"lan", nil}},
			want: map[string]map[string][]string{"lan": nil},
		},
		{
			name: "empty component name is stored as it is",
			adds: []add{{"", map[string][]string{"proto": {"static"}}}},
			want: map[string]map[string][]string{"": {"proto": {"static"}}},
		},

		// Empty
		{name: "nothing added", adds: nil, want: map[string]map[string][]string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewPoly()

			for _, a := range tt.adds {
				p.Add(a.component, a.options)
			}

			require.Equal(t, tt.want, p.M())
			require.Empty(t, p.Kinds())
		})
	}
}

func Test_Poly_Index_Unit(t *testing.T) {
	type index struct {
		kind      string
		component string
	}

	tests := []struct {
		name    string
		indexes []index
		want    map[string][]string
	}{
		// Valid
		{
			name:    "single component",
			indexes: []index{{"interface", "lan"}},
			want:    map[string][]string{"interface": {"lan"}},
		},
		{
			name:    "several components of one kind keep their order",
			indexes: []index{{"interface", "loopback"}, {"interface", "lan"}, {"interface", "wan"}},
			want:    map[string][]string{"interface": {"loopback", "lan", "wan"}},
		},
		{
			name:    "several kinds",
			indexes: []index{{"interface", "lan"}, {"device", "br"}, {"rule", "@rule[0]"}},
			want:    map[string][]string{"interface": {"lan"}, "device": {"br"}, "rule": {"@rule[0]"}},
		},
		{
			name:    "kinds are filled independently",
			indexes: []index{{"interface", "lan"}, {"device", "br"}, {"interface", "wan"}, {"device", "br2"}},
			want:    map[string][]string{"interface": {"lan", "wan"}, "device": {"br", "br2"}},
		},
		{
			name:    "same component under two kinds",
			indexes: []index{{"interface", "lan"}, {"device", "lan"}},
			want:    map[string][]string{"interface": {"lan"}, "device": {"lan"}},
		},
		{
			name:    "a repeated component is listed again",
			indexes: []index{{"interface", "lan"}, {"interface", "lan"}},
			want:    map[string][]string{"interface": {"lan", "lan"}},
		},
		{
			name:    "empty kind and component are stored as they are",
			indexes: []index{{"", ""}},
			want:    map[string][]string{"": {""}},
		},

		// Empty
		{name: "nothing indexed", indexes: nil, want: map[string][]string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewPoly()

			for _, i := range tt.indexes {
				p.Index(i.kind, i.component)
			}

			require.Equal(t, tt.want, p.Kinds())
			require.Empty(t, p.M())
		})
	}
}

func Test_Poly_LenM_Unit(t *testing.T) {
	tests := []struct {
		name  string
		build func() *Poly
		want  int
	}{
		// Valid
		{
			name: "single component",
			build: func() *Poly {
				p := NewPoly()
				p.Add("lan", map[string][]string{"proto": {"static"}})

				return p
			},
			want: 1,
		},
		{
			name: "several components",
			build: func() *Poly {
				p := NewPoly()
				p.Add("lan", map[string][]string{"proto": {"static"}})
				p.Add("wan", map[string][]string{"proto": {"dhcp"}})
				p.Add("loopback", map[string][]string{"device": {"lo"}})

				return p
			},
			want: 3,
		},
		{
			name: "the same component is counted once",
			build: func() *Poly {
				p := NewPoly()
				p.Add("lan", map[string][]string{"proto": {"static"}})
				p.Add("lan", map[string][]string{"proto": {"dhcp"}})

				return p
			},
			want: 1,
		},
		{
			name: "components without usable options are counted",
			build: func() *Poly {
				p := NewPoly()
				p.Add("lan", nil)
				p.Add("wan", map[string][]string{})
				p.Add("vpn", map[string][]string{"": {"x"}})

				return p
			},
			want: 3,
		},
		{
			name: "indexes are not counted",
			build: func() *Poly {
				p := NewPoly()
				p.Add("lan", map[string][]string{"proto": {"static"}})
				p.Index("interface", "lan")
				p.Index("interface", "wan")

				return p
			},
			want: 1,
		},
		{
			name: "built from a literal",
			build: func() *Poly {
				return &Poly{m: map[string]map[string][]string{"a": nil, "b": nil}}
			},
			want: 2,
		},

		// Empty
		{name: "new poly", build: NewPoly, want: 0},
		{name: "zero value", build: func() *Poly { return &Poly{} }, want: 0},
		{
			name: "only indexes",
			build: func() *Poly {
				p := NewPoly()
				p.Index("interface", "lan")

				return p
			},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.build().LenM())
		})
	}
}

func Test_Poly_LenKinds_Unit(t *testing.T) {
	tests := []struct {
		name  string
		build func() *Poly
		want  int
	}{
		// Valid
		{
			name: "single kind",
			build: func() *Poly {
				p := NewPoly()
				p.Index("interface", "lan")

				return p
			},
			want: 1,
		},
		{
			name: "several kinds",
			build: func() *Poly {
				p := NewPoly()
				p.Index("interface", "lan")
				p.Index("device", "br")
				p.Index("rule", "@rule[0]")

				return p
			},
			want: 3,
		},
		{
			name: "kinds are counted, not components",
			build: func() *Poly {
				p := NewPoly()
				p.Index("interface", "loopback")
				p.Index("interface", "lan")
				p.Index("interface", "wan")

				return p
			},
			want: 1,
		},
		{
			name: "a repeated component is counted once",
			build: func() *Poly {
				p := NewPoly()
				p.Index("interface", "lan")
				p.Index("interface", "lan")

				return p
			},
			want: 1,
		},
		{
			name: "components are not counted",
			build: func() *Poly {
				p := NewPoly()
				p.Add("lan", map[string][]string{"proto": {"static"}})
				p.Add("wan", map[string][]string{"proto": {"dhcp"}})
				p.Index("interface", "lan")

				return p
			},
			want: 1,
		},
		{
			name: "built from a literal",
			build: func() *Poly {
				return &Poly{kinds: map[string][]string{"a": nil, "b": {"x"}}}
			},
			want: 2,
		},

		// Empty
		{name: "new poly", build: NewPoly, want: 0},
		{name: "zero value", build: func() *Poly { return &Poly{} }, want: 0},
		{
			name: "only components",
			build: func() *Poly {
				p := NewPoly()
				p.Add("lan", map[string][]string{"proto": {"static"}})

				return p
			},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.build().LenKinds())
		})
	}
}

func Test_Poly_M_Unit(t *testing.T) {
	tests := []struct {
		name  string
		build func() *Poly
		want  map[string]map[string][]string
	}{
		// Valid
		{
			name: "added components",
			build: func() *Poly {
				p := NewPoly()
				p.Add("lan", map[string][]string{"proto": {"static"}})
				p.Add("wan", map[string][]string{"proto": {"dhcp"}, "dns": {"a", "b"}})

				return p
			},
			want: map[string]map[string][]string{
				"lan": {"proto": {"static"}},
				"wan": {"proto": {"dhcp"}, "dns": {"a", "b"}},
			},
		},
		{
			name: "indexes are not part of it",
			build: func() *Poly {
				p := NewPoly()
				p.Add("lan", map[string][]string{"proto": {"static"}})
				p.Index("interface", "lan")

				return p
			},
			want: map[string]map[string][]string{"lan": {"proto": {"static"}}},
		},
		{
			name:  "built from a literal",
			build: func() *Poly { return &Poly{m: map[string]map[string][]string{"lan": {"proto": {"static"}}}} },
			want:  map[string]map[string][]string{"lan": {"proto": {"static"}}},
		},

		// Empty
		{name: "new poly", build: NewPoly, want: map[string]map[string][]string{}},
		{name: "zero value", build: func() *Poly { return &Poly{} }, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.build().M())
		})
	}
}

func Test_Poly_Kinds_Unit(t *testing.T) {
	tests := []struct {
		name  string
		build func() *Poly
		want  map[string][]string
	}{
		// Valid
		{
			name: "indexed kinds",
			build: func() *Poly {
				p := NewPoly()
				p.Index("interface", "loopback")
				p.Index("interface", "lan")
				p.Index("device", "br")

				return p
			},
			want: map[string][]string{"interface": {"loopback", "lan"}, "device": {"br"}},
		},
		{
			name: "components are not part of it",
			build: func() *Poly {
				p := NewPoly()
				p.Add("lan", map[string][]string{"proto": {"static"}})
				p.Index("interface", "lan")

				return p
			},
			want: map[string][]string{"interface": {"lan"}},
		},
		{
			name:  "built from a literal",
			build: func() *Poly { return &Poly{kinds: map[string][]string{"interface": {"lan"}}} },
			want:  map[string][]string{"interface": {"lan"}},
		},

		// Empty
		{name: "new poly", build: NewPoly, want: map[string][]string{}},
		{name: "zero value", build: func() *Poly { return &Poly{} }, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.build().Kinds())
		})
	}
}
