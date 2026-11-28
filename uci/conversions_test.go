package uci

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func opt(name string, values ...string) Option {
	return Option{name: name, list: values}
}

func sec(id, tt string, options ...Option) Section {
	return Section{id: id, tt: tt, options: options}
}

func lines(parts ...string) string {
	return strings.Join(parts, "\n")
}

func Test_toConfig_Valid_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want Config
	}{
		{
			name: "single section and option",
			in:   lines("network.lan=interface", "network.lan.proto='static'"),
			want: Config{
				sections: []Section{sec("lan", "interface", opt("proto", "static"))},
				types:    map[string][]string{"interface": {"lan"}},
			},
		},
		{
			name: "options keep their order and list values",
			in: lines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.lan.dns='8.8.8.8' '1.1.1.1'",
			),
			want: Config{
				sections: []Section{sec("lan", "interface", opt("proto", "static"), opt("dns", "8.8.8.8", "1.1.1.1"))},
				types:    map[string][]string{"interface": {"lan"}},
			},
		},
		{
			name: "anonymous sections and types",
			in: lines(
				"firewall.@rule[0]=rule",
				"firewall.@rule[0].name='Allow-DHCP'",
				"firewall.@rule[1]=rule",
				"firewall.@rule[1].name='Allow-Ping'",
			),
			want: Config{
				sections: []Section{
					sec("@rule[0]", "rule", opt("name", "Allow-DHCP")),
					sec("@rule[1]", "rule", opt("name", "Allow-Ping")),
				},
				types: map[string][]string{"rule": {"@rule[0]", "@rule[1]"}},
			},
		},
		{
			name: "multiple types keep the section order",
			in: lines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.br=device",
				"network.br.name='br-lan'",
			),
			want: Config{
				sections: []Section{
					sec("lan", "interface", opt("proto", "static")),
					sec("br", "device", opt("name", "br-lan")),
				},
				types: map[string][]string{
					"interface": {"lan"},
					"device":    {"br"},
				},
			},
		},
		{
			name: "multiline value followed by another option",
			in: lines(
				"foo.bar=baz",
				"foo.bar.text='line one",
				"line two'",
				"foo.bar.other='x'",
			),
			want: Config{
				sections: []Section{sec("bar", "baz", opt("text", "line one line two"), opt("other", "x"))},
				types:    map[string][]string{"baz": {"bar"}},
			},
		},
		{
			name: "repeated option keeps its place and takes the last value",
			in: lines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.lan.ipaddr='10.0.0.1'",
				"network.lan.proto='dhcp'",
			),
			want: Config{
				sections: []Section{sec("lan", "interface", opt("proto", "dhcp"), opt("ipaddr", "10.0.0.1"))},
				types:    map[string][]string{"interface": {"lan"}},
			},
		},
		{
			name: "section without options is skipped",
			in: lines(
				"network.lan=interface",
				"network.wan=interface",
				"network.wan.proto='dhcp'",
			),
			want: Config{
				sections: []Section{sec("wan", "interface", opt("proto", "dhcp"))},
				types:    map[string][]string{"interface": {"wan"}},
			},
		},
		{
			name: "escaped quote is unescaped",
			in: lines(
				"system.cfg=system",
				`system.cfg.hostname='it'\''s'`,
			),
			want: Config{
				sections: []Section{sec("cfg", "system", opt("hostname", "it's"))},
				types:    map[string][]string{"system": {"cfg"}},
			},
		},
		{
			name: "crlf and surrounding whitespace",
			in:   "\n  network.lan=interface\r\n  network.lan.proto='static'\r\n",
			want: Config{
				sections: []Section{sec("lan", "interface", opt("proto", "static"))},
				types:    map[string][]string{"interface": {"lan"}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got, ok := toConfig(tt.in)

			// Assert
			require.True(t, ok)
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_toConfig_Invalid_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{name: "empty", in: ""},
		{name: "whitespace only", in: " \n\t "},
		{name: "line without an equals sign", in: "network.lan"},
		{name: "header only", in: "network.lan=interface"},
		{name: "option before a header", in: "network.lan.proto='static'"},
		{name: "unquoted option value", in: lines("network.lan=interface", "network.lan.proto=static")},
		{name: "empty quoted option value", in: lines("network.lan=interface", "network.lan.proto=''")},
		{name: "unterminated quoted value", in: lines("network.lan=interface", "network.lan.text='line one")},
		{
			name: "different config in the second header",
			in: lines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"firewall.zone=zone",
				"firewall.zone.name='lan'",
			),
		},
		{name: "option for another section", in: lines("network.lan=interface", "network.wan.proto='dhcp'")},
		{
			name: "duplicate section",
			in: lines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.lan=interface",
				"network.lan.ipaddr='10.0.0.1'",
			),
		},
		{name: "invalid config name", in: lines("net-work.lan=interface", "net-work.lan.proto='static'")},
		{name: "invalid section name", in: lines("network.la-n=interface", "network.la-n.proto='static'")},
		{name: "invalid section type", in: lines("network.lan=inter-face", "network.lan.proto='static'")},
		{name: "invalid option name", in: lines("network.lan=interface", "network.lan.pr-oto='static'")},
		{name: "four-part option path", in: lines("network.lan=interface", "network.lan.proto.extra='static'")},
		{name: "empty line between entries", in: lines("network.lan=interface", "", "network.lan.proto='static'")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got, ok := toConfig(tt.in)

			// Assert
			require.False(t, ok)
			require.Equal(t, Config{}, got)
		})
	}
}

func Test_toType_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
		ok   bool
	}{
		{name: "simple type", in: "interface", want: "interface", ok: true},
		{name: "underscore and digits", in: "wan_6", want: "wan_6", ok: true},
		{name: "surrounding whitespace", in: "  interface\n", want: "interface", ok: true},
		{name: "crlf", in: "interface\r\n", want: "interface", ok: true},
		{name: "empty", in: "", want: "", ok: false},
		{name: "whitespace only", in: " \t\n", want: "", ok: false},
		{name: "two lines", in: "a\nb", want: "", ok: false},
		{name: "invalid character", in: "inter-face", want: "", ok: false},
		{name: "quoted", in: "'interface'", want: "", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got, ok := toType(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.ok, ok)
		})
	}
}

func Test_toList_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
		ok   bool
	}{
		{name: "single value", in: "'a'", want: []string{"a"}, ok: true},
		{name: "two values on one line", in: "'a' 'b'", want: []string{"a", "b"}, ok: true},
		{name: "values on separate lines", in: "'a'\n'b'", want: []string{"a", "b"}, ok: true},
		{name: "multiline value", in: "'line one\nline two'", want: []string{"line one line two"}, ok: true},
		{name: "escaped quote", in: `'it'\''s'`, want: []string{"it's"}, ok: true},
		{name: "empty entries are skipped", in: "'a' '' 'b'", want: []string{"a", "b"}, ok: true},
		{name: "empty", in: "", want: nil, ok: false},
		{name: "whitespace only", in: " \n\t", want: nil, ok: false},
		{name: "empty quoted value", in: "''", want: nil, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got, ok := toList(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.ok, ok)
		})
	}
}
