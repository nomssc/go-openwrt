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

func Test_toConfig_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want Config
		ok   bool
	}{
		// valid configurations
		{
			name: "single section and option",
			in:   lines("network.lan=interface", "network.lan.proto='static'"),
			want: Config{
				sections: []Section{sec("lan", "interface", opt("proto", "static"))},
				types:    map[string][]string{"interface": {"lan"}},
			},
			ok: true,
		},
		{
			name: "options keep their order and list values",
			in: lines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.lan.dns='8.8.8.8'\x1f'1.1.1.1'",
			),
			want: Config{
				sections: []Section{sec("lan", "interface", opt("proto", "static"), opt("dns", "8.8.8.8", "1.1.1.1"))},
				types:    map[string][]string{"interface": {"lan"}},
			},
			ok: true,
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
			ok: true,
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
			ok: true,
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
			ok: true,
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
			ok: true,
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
			ok: true,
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
			ok: true,
		},
		{
			name: "crlf and surrounding whitespace",
			in:   "\n  network.lan=interface\r\n  network.lan.proto='static'\r\n",
			want: Config{
				sections: []Section{sec("lan", "interface", opt("proto", "static"))},
				types:    map[string][]string{"interface": {"lan"}},
			},
			ok: true,
		},

		// invalid configurations
		{name: "empty", in: "", ok: false},
		{name: "whitespace only", in: " \n\t ", ok: false},
		{name: "line without an equals sign", in: "network.lan", ok: false},
		{name: "header only", in: "network.lan=interface", ok: false},
		{name: "option before a header", in: "network.lan.proto='static'", ok: false},
		{name: "unquoted option value", in: lines("network.lan=interface", "network.lan.proto=static"), ok: false},
		{name: "empty quoted option value", in: lines("network.lan=interface", "network.lan.proto=''"), ok: false},
		{name: "unterminated quoted value", in: lines("network.lan=interface", "network.lan.text='line one"), ok: false},
		{
			name: "different config in the second header",
			in: lines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"firewall.zone=zone",
				"firewall.zone.name='lan'",
			),
			ok: false,
		},
		{name: "option for another section", in: lines("network.lan=interface", "network.wan.proto='dhcp'"), ok: false},
		{
			name: "duplicate section",
			in: lines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.lan=interface",
				"network.lan.ipaddr='10.0.0.1'",
			),
			ok: false,
		},
		{name: "invalid config name", in: lines("net-work.lan=interface", "net-work.lan.proto='static'"), ok: false},
		{name: "invalid section name", in: lines("network.la-n=interface", "network.la-n.proto='static'"), ok: false},
		{name: "invalid section type", in: lines("network.lan=inter-face", "network.lan.proto='static'"), ok: false},
		{name: "invalid option name", in: lines("network.lan=interface", "network.lan.pr-oto='static'"), ok: false},
		{name: "four-part option path", in: lines("network.lan=interface", "network.lan.proto.extra='static'"), ok: false},
		{name: "empty line between entries", in: lines("network.lan=interface", "", "network.lan.proto='static'"), ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Act
			got, ok := toConfig(tt.in)

			// Assert
			require.Equal(t, tt.ok, ok)
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_toType_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
		ok   bool
	}{
		// valid types
		{name: "simple type", in: "interface", want: "interface", ok: true},
		{name: "underscore and digits", in: "wan_6", want: "wan_6", ok: true},
		{name: "surrounding whitespace", in: "  interface\n", want: "interface", ok: true},
		{name: "crlf", in: "interface\r\n", want: "interface", ok: true},

		// invalid types
		{name: "empty", in: "", want: "", ok: false},
		{name: "whitespace only", in: " \t\n", want: "", ok: false},
		{name: "two lines", in: "a\nb", want: "", ok: false},
		{name: "invalid character", in: "inter-face", want: "", ok: false},
		{name: "quoted", in: "'interface'", want: "", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Act
			got, ok := toType(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.ok, ok)
		})
	}
}

func Test_toList_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want []string
		ok   bool
	}{
		// valid lists
		{name: "single value", in: "'a'", want: []string{"a"}, ok: true},
		{name: "multiple values", in: "a\x1fb", want: []string{"a", "b"}, ok: true},
		{name: "quoted values", in: "'a'\x1f'b'", want: []string{"a", "b"}, ok: true},
		{name: "multiline value", in: "'line one\nline two'", want: []string{"line one line two"}, ok: true},
		{name: "escaped quote", in: `'it'\''s'`, want: []string{"it's"}, ok: true},
		{name: "trailing apostrophe", in: `'dogs'\'''`, want: []string{"dogs'"}, ok: true},
		{name: "leading apostrophe", in: `''\''cats'`, want: []string{"'cats"}, ok: true},
		{name: "apostrophe with spaces", in: `'it'\''s here'`, want: []string{"it's here"}, ok: true},
		{name: "empty entries are skipped", in: "'a'\x1f''\x1fb", want: []string{"a", "b"}, ok: true},

		// invalid lists
		{name: "empty", in: "", want: nil, ok: false},
		{name: "whitespace only", in: " \n\t", want: nil, ok: false},
		{name: "empty quoted value", in: "''", want: nil, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Act
			got, ok := toList(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.ok, ok)
		})
	}
}
