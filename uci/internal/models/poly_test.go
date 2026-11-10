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
		name      string
		in        string
		want      Component
		wantOK    bool
		wantEmpty bool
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
