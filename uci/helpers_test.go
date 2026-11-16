package uci

import (
	"fmt"
	ucivalidation "github.com/nomssc/go-openwrt/uci/internal/tools/validation"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Opt builds the Option that the converter is expected to produce.
func opt(name string, values ...string) Option {
	return Option{name: name, values: values}
}

// Sec builds the Section that the converter is expected to produce.
func sec(name, stype string, options ...Option) Section {
	return Section{name: name, stype: stype, options: options}
}

func testLines(l ...string) string {
	return strings.Join(l, "\n")
}

// NoPanic runs f and fails the test, instead of stopping the whole run, when f
// panics. The parsers index into what they split, so a bad input could do that.
func noPanic[T any](t *testing.T, f func() T) (out T) {
	t.Helper()

	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("panicked: %v", p)
		}
	}()

	return f()
}

func Test_sanitize_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		// Valid
		{name: "plain value", in: "value", want: "value"},
		{name: "surrounding spaces are kept", in: "  value  ", want: "  value  "},
		{name: "surrounding tab and newline are kept", in: "\tvalue\n", want: "\tvalue\n"},
		{name: "inner spaces preserved", in: "hello world", want: "hello world"},
		{name: "lone quote untouched", in: "it's", want: "it's"},
		{name: "escaped quote", in: `it'\''s`, want: "it's"},
		{name: "only escaped quote", in: `'\''`, want: "'"},
		{name: "multiple escaped quotes", in: `a'\''b'\''c`, want: "a'b'c"},
		{name: "escaped quote with surrounding spaces", in: `  it'\''s  `, want: "  it's  "},

		// Empty
		{name: "empty", in: "", want: ""},
		{name: "only spaces", in: "   ", want: ""},
		{name: "only tab and newline", in: "\t\n", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, sanitize(tt.in))
		})
	}
}

func Test_isValidKeys_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want bool
	}{
		// Valid
		{name: "config only", in: []string{"network"}, want: true},
		{name: "config and section", in: []string{"network", "lan"}, want: true},
		{name: "config, section and option", in: []string{"network", "lan", "proto"}, want: true},
		{name: "underscore and digits", in: []string{"a_1", "b_2", "c_3"}, want: true},
		{name: "section with an underscore and a digit", in: []string{"network", "wan_6", "proto"}, want: true},
		{name: "upper case", in: []string{"Network", "LAN", "Proto"}, want: true},
		{name: "digits only section", in: []string{"network", "0"}, want: true},
		{name: "anonymous section", in: []string{"network", "@rule[0]"}, want: true},
		{name: "anonymous section option", in: []string{"firewall", "@rule[0]", "name"}, want: true},
		{name: "anonymous section with a long index", in: []string{"firewall", "@rule[12]", "name"}, want: true},
		{name: "anonymous section counted from the end", in: []string{"firewall", "@rule[-1]", "name"}, want: true},

		// Invalid: size
		{name: "nil", in: nil, want: false},
		{name: "empty", in: []string{}, want: false},
		{name: "four parts", in: []string{"network", "lan", "proto", "extra"}, want: false},

		// Invalid: empty parts
		{name: "empty config", in: []string{""}, want: false},
		{name: "empty section", in: []string{"network", ""}, want: false},
		{name: "empty option", in: []string{"network", "lan", ""}, want: false},
		{name: "whitespace config", in: []string{" "}, want: false},

		// Invalid: characters
		{name: "dash in config", in: []string{"net-work"}, want: false},
		{name: "dash in section", in: []string{"network", "la-n"}, want: false},
		{name: "dash in option", in: []string{"network", "lan", "pr-oto"}, want: false},
		{name: "space in config", in: []string{"net work"}, want: false},
		{name: "space in section", in: []string{"network", "la n"}, want: false},
		{name: "dot in config", in: []string{"network.x"}, want: false},
		{name: "dot in option", in: []string{"network", "lan", "pr.oto"}, want: false},
		{name: "non-ascii config", in: []string{"réseau"}, want: false},
		{name: "non-ascii section", in: []string{"network", "lán"}, want: false},
		{name: "at sign in config", in: []string{"@rule[0]", "lan"}, want: false},
		{name: "at sign in option", in: []string{"network", "lan", "@x"}, want: false},

		// Invalid: anonymous sections
		{name: "only an at sign", in: []string{"network", "@"}, want: false},
		{name: "no brackets", in: []string{"network", "@rule"}, want: false},
		{name: "only an opening bracket", in: []string{"network", "@rule["}, want: false},
		{name: "only a closing bracket", in: []string{"network", "@rule]"}, want: false},
		{name: "no closing bracket", in: []string{"network", "@rule[0"}, want: false},
		{name: "no opening bracket", in: []string{"network", "@rule0]"}, want: false},
		{name: "empty index", in: []string{"network", "@rule[]"}, want: false},
		{name: "index is not a number", in: []string{"network", "@rule[x]"}, want: false},
		{name: "index with a space", in: []string{"network", "@rule[ 1]"}, want: false},
		{name: "index with a fraction", in: []string{"network", "@rule[1.5]"}, want: false},
		{name: "text after the brackets", in: []string{"network", "@rule[0]x"}, want: false},
		{name: "dash in the type", in: []string{"network", "@ru-le[0]"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := noPanic(t, func() bool { return ucivalidation.IsValidKeys(tt.in) })

			require.Equal(t, tt.want, got)
		})
	}
}

func Test_toEntry_Unit(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		wantKeys  []string
		wantValue string
	}{
		// Valid
		{name: "section header", in: "network.lan=interface", wantKeys: []string{"network", "lan"}, wantValue: "interface"},
		{name: "option", in: "network.lan.proto='static'", wantKeys: []string{"network", "lan", "proto"}, wantValue: "'static'"},
		{name: "multi value option", in: "network.lan.dns='8.8.8.8' '8.8.4.4'", wantKeys: []string{"network", "lan", "dns"}, wantValue: "'8.8.8.8' '8.8.4.4'"},
		{name: "dots in value are not split", in: "network.lan.ipaddr='192.168.1.1'", wantKeys: []string{"network", "lan", "ipaddr"}, wantValue: "'192.168.1.1'"},
		{name: "equals sign in value", in: "network.lan.opt='a=b'", wantKeys: []string{"network", "lan", "opt"}, wantValue: "'a=b'"},
		{name: "inner spaces in value", in: "network.lan.opt='a  b'", wantKeys: []string{"network", "lan", "opt"}, wantValue: "'a  b'"},
		{name: "anonymous section header", in: "firewall.@rule[0]=rule", wantKeys: []string{"firewall", "@rule[0]"}, wantValue: "rule"},
		{name: "anonymous section option", in: "firewall.@rule[0].name='Allow'", wantKeys: []string{"firewall", "@rule[0]", "name"}, wantValue: "'Allow'"},
		{name: "config only", in: "network=x", wantKeys: []string{"network"}, wantValue: "x"},
		{name: "surrounding whitespace", in: "  network.lan=interface  ", wantKeys: []string{"network", "lan"}, wantValue: "interface"},
		{name: "trailing carriage return", in: "network.lan=interface\r", wantKeys: []string{"network", "lan"}, wantValue: "interface"},
		{name: "space after the equals sign is kept", in: "network.lan= interface", wantKeys: []string{"network", "lan"}, wantValue: " interface"},
		{name: "empty key is returned for the caller to refuse", in: "=value", wantKeys: []string{""}, wantValue: "value"},
		{name: "empty part is returned for the caller to refuse", in: "network..proto=x", wantKeys: []string{"network", "", "proto"}, wantValue: "x"},

		// Empty
		{name: "empty", in: "", wantKeys: nil, wantValue: ""},
		{name: "only spaces", in: "   ", wantKeys: nil, wantValue: ""},
		{name: "only tab and newline", in: "\t\n", wantKeys: nil, wantValue: ""},

		// No equals sign
		{name: "section path without equals sign", in: "network.lan", wantKeys: nil, wantValue: ""},
		{name: "option path without equals sign", in: "network.lan.proto", wantKeys: nil, wantValue: ""},
		{name: "anonymous section path without equals sign", in: "firewall.@rule[0]", wantKeys: nil, wantValue: ""},
		{name: "single word without equals sign", in: "x", wantKeys: nil, wantValue: ""},
		{name: "quoted value without equals sign", in: "'static'", wantKeys: nil, wantValue: ""},
		{name: "whitespace around line without equals sign", in: "  network.lan  \r", wantKeys: nil, wantValue: ""},

		// No value
		{name: "empty value", in: "network.lan.proto=", wantKeys: nil, wantValue: ""},
		{name: "whitespace value", in: "network.lan.proto=   ", wantKeys: nil, wantValue: ""},
		{name: "bare equals sign", in: "=", wantKeys: nil, wantValue: ""},

		// Too many keys
		{name: "four keys", in: "network.lan.proto.extra='x'", wantKeys: nil, wantValue: ""},
		{name: "five keys", in: "a.b.c.d.e=x", wantKeys: nil, wantValue: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys, value := toEntry(tt.in)

			require.Equal(t, tt.wantKeys, keys)
			require.Equal(t, tt.wantValue, value)
		})
	}
}

func Test_toData_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		// Valid
		{name: "single quoted value", in: "'a'", want: []string{"a"}},
		{name: "two values", in: "'a' 'b'", want: []string{"a", "b"}},
		{name: "three values", in: "'a' 'b' 'c'", want: []string{"a", "b", "c"}},
		{name: "value with inner space", in: "'a b'", want: []string{"a b"}},
		{name: "values with inner spaces", in: "'a b' 'c d'", want: []string{"a b", "c d"}},
		{name: "unquoted value", in: "a", want: []string{"a"}},
		{name: "surrounding whitespace", in: "  'a' 'b'  ", want: []string{"a", "b"}},
		{name: "inner padding is kept", in: "'  a  '", want: []string{"  a  "}},
		{name: "escaped quote", in: `'it'\''s'`, want: []string{"it's"}},
		{name: "escaped quote and another value", in: `'it'\''s' 'ok'`, want: []string{"it's", "ok"}},
		{name: "ip addresses", in: "'192.168.1.1' '10.0.0.1'", want: []string{"192.168.1.1", "10.0.0.1"}},
		{name: "value with equals sign", in: "'a=b'", want: []string{"a=b"}},

		// Blank entries are skipped
		{name: "empty value in the middle", in: "'a' '' 'b'", want: []string{"a", "b"}},
		{name: "empty value at the end", in: "'a' ''", want: []string{"a"}},
		{name: "empty value at the start", in: "'' 'a'", want: []string{"a"}},
		{name: "quoted space between values", in: "'a' ' ' 'b'", want: []string{"a", "b"}},

		// Empty
		{name: "empty", in: "", want: nil},
		{name: "only spaces", in: "   ", want: nil},
		{name: "single quote", in: "'", want: nil},
		{name: "empty quoted value", in: "''", want: nil},
		{name: "quoted space", in: "' '", want: nil},
		{name: "quoted spaces", in: "'   '", want: nil},
		{name: "only empty values", in: "'' ''", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, toData(tt.in))
		})
	}
}

func Test_toType_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		// Valid
		{name: "simple word", in: "interface", want: "interface"},
		{name: "with underscore", in: "wan_6", want: "wan_6"},
		{name: "digits only", in: "123", want: "123"},
		{name: "surrounding whitespace", in: "  interface\n", want: "interface"},
		{name: "crlf line ending", in: "interface\r\n", want: "interface"},

		// Empty
		{name: "empty", in: "", want: ""},
		{name: "only whitespace", in: "  \n\t ", want: ""},

		// Several lines
		{name: "two lines", in: "a\nb", want: ""},
		{name: "two lines with blank between", in: "a\n\nb", want: ""},

		// Invalid characters
		{name: "dash", in: "inter-face", want: ""},
		{name: "inner space", in: "inter face", want: ""},
		{name: "dot", in: "inter.face", want: ""},
		{name: "at sign", in: "inter@face", want: ""},
		{name: "quotes", in: "'interface'", want: ""},
		{name: "non-ascii", in: "über", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, toType(tt.in))
		})
	}
}

func Test_toValues_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		// Valid
		{name: "single value", in: "'a'", want: []string{"a"}},
		{name: "two values on one line", in: "'a' 'b'", want: []string{"a", "b"}},
		{name: "values on separate lines", in: "'a'\n'b'", want: []string{"a", "b"}},
		{name: "indented values on separate lines", in: "'a'\n  'b'\n\t'c'", want: []string{"a", "b", "c"}},
		{name: "value spanning lines", in: "'line one\nline two'", want: []string{"line one line two"}},
		{name: "value spanning lines and another value", in: "'a\nb' 'c'", want: []string{"a b", "c"}},
		{name: "crlf line endings", in: "'a'\r\n'b'", want: []string{"a", "b"}},
		{name: "surrounding whitespace", in: "\n  'a'  \n", want: []string{"a"}},
		{name: "unquoted value", in: "a", want: []string{"a"}},
		{name: "escaped quote", in: `'it'\''s'`, want: []string{"it's"}},
		{name: "empty value at the end is skipped", in: "'a' ''", want: []string{"a"}},
		{name: "empty value on its own line is skipped", in: "'a'\n''", want: []string{"a"}},

		// Empty
		{name: "empty", in: "", want: nil},
		{name: "only spaces", in: "   ", want: nil},
		{name: "only whitespace and newlines", in: "\n \t\n", want: nil},
		{name: "single quote", in: "'", want: nil},
		{name: "empty quoted value", in: "''", want: nil},
		{name: "quoted space", in: "' '", want: nil},
		{name: "quoted spaces", in: "'   '", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, toValues(tt.in))
		})
	}
}

func Test_toPoly_Unit(t *testing.T) {
	tests := []struct {
		name         string
		in           string
		wantSections []Section
		wantKinds    map[string][]string
	}{
		// Valid
		{
			name: "single section with single option",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
			),
			wantSections: []Section{sec("lan", "interface", opt("proto", "static"))},
			wantKinds:    map[string][]string{"interface": {"lan"}},
		},
		{
			name: "options keep the order of the input",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.lan.ipaddr='192.168.1.1'",
				"network.lan.netmask='255.255.255.0'",
			),
			wantSections: []Section{sec("lan", "interface",
				opt("proto", "static"),
				opt("ipaddr", "192.168.1.1"),
				opt("netmask", "255.255.255.0"),
			)},
			wantKinds: map[string][]string{"interface": {"lan"}},
		},
		{
			name: "option with several values",
			in: testLines(
				"network.lan=interface",
				"network.lan.dns='8.8.8.8' '8.8.4.4'",
			),
			wantSections: []Section{sec("lan", "interface", opt("dns", "8.8.8.8", "8.8.4.4"))},
			wantKinds:    map[string][]string{"interface": {"lan"}},
		},
		{
			name: "option value with equals sign",
			in: testLines(
				"network.lan=interface",
				"network.lan.opt='a=b'",
			),
			wantSections: []Section{sec("lan", "interface", opt("opt", "a=b"))},
			wantKinds:    map[string][]string{"interface": {"lan"}},
		},
		{
			name: "value keeps its padding",
			in: testLines(
				"network.lan=interface",
				"network.lan.opt='  padded  '",
			),
			wantSections: []Section{sec("lan", "interface", opt("opt", "  padded  "))},
			wantKinds:    map[string][]string{"interface": {"lan"}},
		},
		{
			name: "two sections of the same type keep the order of the input",
			in: testLines(
				"network.loopback=interface",
				"network.loopback.device='lo'",
				"network.loopback.proto='static'",
				"network.lan=interface",
				"network.lan.proto='static'",
			),
			wantSections: []Section{
				sec("loopback", "interface", opt("device", "lo"), opt("proto", "static")),
				sec("lan", "interface", opt("proto", "static")),
			},
			wantKinds: map[string][]string{"interface": {"loopback", "lan"}},
		},
		{
			name: "sections are not sorted",
			in: testLines(
				"network.wan=interface",
				"network.wan.proto='dhcp'",
				"network.lan=interface",
				"network.lan.proto='static'",
			),
			wantSections: []Section{
				sec("wan", "interface", opt("proto", "dhcp")),
				sec("lan", "interface", opt("proto", "static")),
			},
			wantKinds: map[string][]string{"interface": {"wan", "lan"}},
		},
		{
			name: "sections of different types",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.br=device",
				"network.br.name='br-lan'",
			),
			wantSections: []Section{
				sec("lan", "interface", opt("proto", "static")),
				sec("br", "device", opt("name", "br-lan")),
			},
			wantKinds: map[string][]string{"interface": {"lan"}, "device": {"br"}},
		},
		{
			name: "types are collected across the input",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.br=device",
				"network.br.name='br-lan'",
				"network.wan=interface",
				"network.wan.proto='dhcp'",
			),
			wantSections: []Section{
				sec("lan", "interface", opt("proto", "static")),
				sec("br", "device", opt("name", "br-lan")),
				sec("wan", "interface", opt("proto", "dhcp")),
			},
			wantKinds: map[string][]string{"interface": {"lan", "wan"}, "device": {"br"}},
		},
		{
			name: "anonymous sections",
			in: testLines(
				"firewall.@rule[0]=rule",
				"firewall.@rule[0].name='Allow-DHCP'",
				"firewall.@rule[0].proto='udp'",
				"firewall.@rule[1]=rule",
				"firewall.@rule[1].name='Allow-Ping'",
			),
			wantSections: []Section{
				sec("@rule[0]", "rule", opt("name", "Allow-DHCP"), opt("proto", "udp")),
				sec("@rule[1]", "rule", opt("name", "Allow-Ping")),
			},
			wantKinds: map[string][]string{"rule": {"@rule[0]", "@rule[1]"}},
		},
		{
			name: "multiline value followed by another option",
			in: testLines(
				"foo.bar=baz",
				"foo.bar.text='line one",
				"line two'",
				"foo.bar.other='x'",
			),
			wantSections: []Section{sec("bar", "baz", opt("text", "line one line two"), opt("other", "x"))},
			wantKinds:    map[string][]string{"baz": {"bar"}},
		},
		{
			name: "multiline value over three lines",
			in: testLines(
				"foo.bar=baz",
				"foo.bar.text='one",
				"two",
				"three'",
			),
			wantSections: []Section{sec("bar", "baz", opt("text", "one two three"))},
			wantKinds:    map[string][]string{"baz": {"bar"}},
		},
		{
			name: "multiline value with crlf line endings followed by another option",
			in:   "foo.bar=baz\r\nfoo.bar.text='line one\r\nline two'\r\nfoo.bar.other='x'\r\n",
			wantSections: []Section{
				sec("bar", "baz", opt("text", "line one line two"), opt("other", "x")),
			},
			wantKinds: map[string][]string{"baz": {"bar"}},
		},
		{
			name: "multiline value with a trailing space after the closing quote",
			in: testLines(
				"foo.bar=baz",
				"foo.bar.text='line one",
				"line two' ",
				"foo.bar.other='x'",
			),
			wantSections: []Section{sec("bar", "baz", opt("text", "line one line two"), opt("other", "x"))},
			wantKinds:    map[string][]string{"baz": {"bar"}},
		},
		{
			name: "escaped quote in value",
			in: testLines(
				"system.cfg=system",
				`system.cfg.hostname='it'\''s'`,
			),
			wantSections: []Section{sec("cfg", "system", opt("hostname", "it's"))},
			wantKinds:    map[string][]string{"system": {"cfg"}},
		},
		{
			name:         "surrounding whitespace and crlf line endings",
			in:           "\n  network.lan=interface\r\n  network.lan.proto='static'\r\n",
			wantSections: []Section{sec("lan", "interface", opt("proto", "static"))},
			wantKinds:    map[string][]string{"interface": {"lan"}},
		},
		{
			name: "section without options is skipped",
			in: testLines(
				"network.lan=interface",
				"network.wan=interface",
				"network.wan.proto='dhcp'",
			),
			wantSections: []Section{sec("wan", "interface", opt("proto", "dhcp"))},
			wantKinds:    map[string][]string{"interface": {"wan"}},
		},
		{
			name: "section without options at the end is skipped",
			in: testLines(
				"network.wan=interface",
				"network.wan.proto='dhcp'",
				"network.lan=interface",
			),
			wantSections: []Section{sec("wan", "interface", opt("proto", "dhcp"))},
			wantKinds:    map[string][]string{"interface": {"wan"}},
		},
		{
			name: "a repeated option keeps its place and takes the last value",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.lan.ipaddr='10.0.0.1'",
				"network.lan.proto='dhcp'",
			),
			wantSections: []Section{sec("lan", "interface", opt("proto", "dhcp"), opt("ipaddr", "10.0.0.1"))},
			wantKinds:    map[string][]string{"interface": {"lan"}},
		},
		{
			name: "empty entries of a value are skipped",
			in: testLines(
				"network.lan=interface",
				"network.lan.dns='8.8.8.8' '' '8.8.4.4'",
			),
			wantSections: []Section{sec("lan", "interface", opt("dns", "8.8.8.8", "8.8.4.4"))},
			wantKinds:    map[string][]string{"interface": {"lan"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := noPanic(t, func() Poly { return toPoly(tt.in) })

			require.Equal(t, tt.wantSections, got.sections)
			require.Equal(t, tt.wantKinds, got.ctypes)
		})
	}

	invalid := []struct {
		name string
		in   string
	}{
		// Empty
		{name: "empty", in: ""},
		{name: "only whitespace", in: "  \n\t "},

		// Lines without an equals sign
		{name: "header without equals sign", in: "network.lan"},
		{name: "bare equals sign", in: "="},
		{name: "option without equals sign", in: testLines("network.lan=interface", "network.lan.proto")},
		{
			name: "second header without equals sign",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.wan",
			),
		},
		{
			name: "option without equals sign after a valid option",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.lan.ipaddr",
			),
		},
		{
			name: "multiline value without equals sign on first line",
			in:   testLines("network.lan=interface", "network.lan.text 'line one", "line two'"),
		},

		// Structure
		{name: "empty line between lines", in: testLines("network.lan=interface", "", "network.lan.proto='static'")},
		{name: "first line is an option", in: "network.lan.proto='static'"},
		{name: "header only", in: "network.lan=interface"},
		{name: "headers only", in: testLines("network.lan=interface", "network.wan=interface")},
		{name: "config only line", in: "network=interface"},
		{name: "header with config only path", in: testLines("network=interface", "network.lan.proto='static'")},
		{name: "header with three part path", in: "network.lan.proto=interface"},
		{
			name: "option line with a plain word value is not a header",
			in:   testLines("network.lan.proto=interface", "network.lan.dns='8.8.8.8'"),
		},
		{
			name: "invalid header without options",
			in: testLines(
				"network.la-n=interface",
				"network.lan=interface",
				"network.lan.proto='static'",
			),
		},
		{
			name: "invalid config in a header without options",
			in: testLines(
				"net-work.lan=interface",
				"network.lan=interface",
				"network.lan.proto='static'",
			),
		},
		{
			name: "different config in second header",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"firewall.zone=zone",
				"firewall.zone.name='lan'",
			),
		},
		{
			name: "option belongs to a different section",
			in:   testLines("network.lan=interface", "network.wan.proto='dhcp'"),
		},
		{
			name: "option belongs to a different config",
			in:   testLines("network.lan=interface", "firewall.lan.proto='static'"),
		},
		{
			name: "four part option path",
			in:   testLines("network.lan=interface", "network.lan.proto.extra='static'"),
		},
		{
			name: "the same section twice",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.lan=interface",
				"network.lan.ipaddr='10.0.0.1'",
			),
		},

		// Names
		{
			name: "invalid config name",
			in:   testLines("net-work.lan=interface", "net-work.lan.proto='static'"),
		},
		{
			name: "invalid section name",
			in:   testLines("network.la-n=interface", "network.la-n.proto='static'"),
		},
		{
			name: "invalid section type",
			in:   testLines("network.lan=inter-face", "network.lan.proto='static'"),
		},
		{
			name: "quoted section type",
			in:   testLines("network.lan='interface'", "network.lan.proto='static'"),
		},
		{
			name: "invalid option name",
			in:   testLines("network.lan=interface", "network.lan.pr-oto='static'"),
		},
		{
			name: "broken anonymous section",
			in:   testLines("firewall.@rule[x]=rule", "firewall.@rule[x].name='Allow'"),
		},

		// Values
		{name: "unquoted option value", in: testLines("network.lan=interface", "network.lan.proto=static")},
		{name: "empty option value", in: testLines("network.lan=interface", "network.lan.proto=")},
		{name: "empty quoted option value", in: testLines("network.lan=interface", "network.lan.proto=''")},
		{name: "quoted space option value", in: testLines("network.lan=interface", "network.lan.proto=' '")},
		{name: "single quote option value", in: testLines("network.lan=interface", "network.lan.proto='")},
		{name: "unterminated quoted option value", in: testLines("network.lan=interface", "network.lan.text='line one")},
		{
			name: "valid option after an invalid one",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto=static",
				"network.lan.ipaddr='10.0.0.1'",
			),
		},
	}

	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			got := noPanic(t, func() Poly { return toPoly(tt.in) })

			require.Equal(t, Poly{}, got)
		})
	}

	t.Run("many sections", func(t *testing.T) {
		const count = 200

		var (
			lines     []string
			sections  []Section
			wantNames []string
		)

		for i := 0; i < count; i++ {
			name := fmt.Sprintf("s%d", i)

			lines = append(lines,
				fmt.Sprintf("network.%s=interface", name),
				fmt.Sprintf("network.%s.proto='static'", name),
				fmt.Sprintf("network.%s.ipaddr='10.0.%d.1'", name, i),
			)
			sections = append(sections, sec(name, "interface", opt("proto", "static"), opt("ipaddr", fmt.Sprintf("10.0.%d.1", i))))
			wantNames = append(wantNames, name)
		}

		got := noPanic(t, func() Poly { return toPoly(testLines(lines...)) })

		require.Equal(t, sections, got.sections)
		require.Equal(t, map[string][]string{"interface": wantNames}, got.ctypes)
	})

	t.Run("sections and types do not share storage", func(t *testing.T) {
		got := toPoly(testLines(
			"network.lan=interface",
			"network.lan.proto='static'",
		))

		other := toPoly(testLines(
			"network.lan=interface",
			"network.lan.proto='static'",
		))

		got.sections[0].options[0].values[0] = "changed"
		got.ctypes["interface"][0] = "changed"

		require.Equal(t, []Section{sec("lan", "interface", opt("proto", "static"))}, other.sections)
		require.Equal(t, map[string][]string{"interface": {"lan"}}, other.ctypes)
	})
}
