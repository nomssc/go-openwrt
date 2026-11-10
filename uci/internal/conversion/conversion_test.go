package conversion

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func testLines(l ...string) string {
	return strings.Join(l, "\n")
}

func Test_sanitizeValue_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		// Valid
		{name: "plain value", in: "value", want: "value"},
		{name: "surrounding spaces", in: "  value  ", want: "value"},
		{name: "surrounding tab and newline", in: "\tvalue\n", want: "value"},
		{name: "inner spaces preserved", in: "hello world", want: "hello world"},
		{name: "lone quote untouched", in: "it's", want: "it's"},
		{name: "escaped quote", in: `it'\''s`, want: "it's"},
		{name: "only escaped quote", in: `'\''`, want: "'"},
		{name: "multiple escaped quotes", in: `a'\''b'\''c`, want: "a'b'c"},
		{name: "escaped quote with surrounding spaces", in: `  it'\''s  `, want: "it's"},

		// Empty
		{name: "empty", in: "", want: ""},
		{name: "only spaces", in: "   ", want: ""},
		{name: "only tab and newline", in: "\t\n", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, sanitizeValue(tt.in))
		})
	}
}

func Test_parseValues_Unit(t *testing.T) {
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
		{name: "inner padding is trimmed", in: "'  a  '", want: []string{"a"}},
		{name: "escaped quote", in: `'it'\''s'`, want: []string{"it's"}},
		{name: "escaped quote and another value", in: `'it'\''s' 'ok'`, want: []string{"it's", "ok"}},
		{name: "ip addresses", in: "'192.168.1.1' '10.0.0.1'", want: []string{"192.168.1.1", "10.0.0.1"}},
		{name: "value with equals sign", in: "'a=b'", want: []string{"a=b"}},

		// Invalid
		{name: "empty", in: "", want: nil},
		{name: "only spaces", in: "   ", want: nil},
		{name: "single quote", in: "'", want: nil},
		{name: "empty quoted value", in: "''", want: nil},
		{name: "quoted space", in: "' '", want: nil},
		{name: "quoted spaces", in: "'   '", want: nil},
		{name: "empty value in the middle", in: "'a' '' 'b'", want: nil},
		{name: "empty value at the end", in: "'a' ''", want: nil},
		{name: "empty value at the start", in: "'' 'a'", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, parseValues(tt.in))
		})
	}
}

func Test_parseLine_Unit(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		wantPath  []string
		wantValue string
	}{
		// Valid
		{name: "section header", in: "network.lan=interface", wantPath: []string{"network", "lan"}, wantValue: "interface"},
		{name: "option", in: "network.lan.proto='static'", wantPath: []string{"network", "lan", "proto"}, wantValue: "'static'"},
		{name: "multi value option", in: "network.lan.dns='8.8.8.8' '8.8.4.4'", wantPath: []string{"network", "lan", "dns"}, wantValue: "'8.8.8.8' '8.8.4.4'"},
		{name: "dots in value are not split", in: "network.lan.ipaddr='192.168.1.1'", wantPath: []string{"network", "lan", "ipaddr"}, wantValue: "'192.168.1.1'"},
		{name: "equals sign in value", in: "network.lan.opt='a=b'", wantPath: []string{"network", "lan", "opt"}, wantValue: "'a=b'"},
		{name: "inner spaces in value", in: "network.lan.opt='a  b'", wantPath: []string{"network", "lan", "opt"}, wantValue: "'a  b'"},
		{name: "anonymous section header", in: "firewall.@rule[0]=rule", wantPath: []string{"firewall", "@rule[0]"}, wantValue: "rule"},
		{name: "anonymous section option", in: "firewall.@rule[0].name='Allow'", wantPath: []string{"firewall", "@rule[0]", "name"}, wantValue: "'Allow'"},
		{name: "config only", in: "network=x", wantPath: []string{"network"}, wantValue: "x"},
		{name: "surrounding whitespace", in: "  network.lan=interface  ", wantPath: []string{"network", "lan"}, wantValue: "interface"},
		{name: "trailing carriage return", in: "network.lan=interface\r", wantPath: []string{"network", "lan"}, wantValue: "interface"},
		{name: "empty value", in: "network.lan.proto=", wantPath: []string{"network", "lan", "proto"}, wantValue: ""},
		{name: "empty key", in: "=value", wantPath: []string{""}, wantValue: "value"},

		{name: "bare equals sign", in: "=", wantPath: []string{""}, wantValue: ""},

		// Empty
		{name: "empty", in: "", wantPath: nil, wantValue: ""},
		{name: "only spaces", in: "   ", wantPath: nil, wantValue: ""},
		{name: "only tab and newline", in: "\t\n", wantPath: nil, wantValue: ""},

		// No equals sign
		{name: "section path without equals sign", in: "network.lan", wantPath: nil, wantValue: ""},
		{name: "option path without equals sign", in: "network.lan.proto", wantPath: nil, wantValue: ""},
		{name: "anonymous section path without equals sign", in: "firewall.@rule[0]", wantPath: nil, wantValue: ""},
		{name: "single word without equals sign", in: "x", wantPath: nil, wantValue: ""},
		{name: "quoted value without equals sign", in: "'static'", wantPath: nil, wantValue: ""},
		{name: "whitespace around line without equals sign", in: "  network.lan  \r", wantPath: nil, wantValue: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path, value := parseLine(tt.in)

			require.Equal(t, tt.wantPath, path)
			require.Equal(t, tt.wantValue, value)
		})
	}
}

func Test_ToType_Unit(t *testing.T) {
	tests := []struct {
		name    string
		trust   bool
		in      string
		want    []string
		wantErr error
	}{
		// Valid
		{name: "simple word", in: "interface", want: []string{"interface"}},
		{name: "with underscore", in: "wan_6", want: []string{"wan_6"}},
		{name: "digits only", in: "123", want: []string{"123"}},
		{name: "surrounding whitespace", in: "  interface\n", want: []string{"interface"}},
		{name: "trust mode accepts dash", trust: true, in: "inter-face", want: []string{"inter-face"}},
		{name: "trust mode accepts space", trust: true, in: "inter face", want: []string{"inter face"}},

		// Forbidden data
		{name: "empty", in: "", wantErr: ErrConversionForbidData},
		{name: "only whitespace", in: "  \n\t ", wantErr: ErrConversionForbidData},
		{name: "empty in trust mode", trust: true, in: "", wantErr: ErrConversionForbidData},
		{name: "two lines", in: "a\nb", wantErr: ErrConversionForbidData},
		{name: "two lines in trust mode", trust: true, in: "a\nb", wantErr: ErrConversionForbidData},
		{name: "two lines with blank between", in: "a\n\nb", wantErr: ErrConversionForbidData},

		// Rejected data
		{name: "dash", in: "inter-face", wantErr: ErrConversionRejectedInvalidData},
		{name: "inner space", in: "inter face", wantErr: ErrConversionRejectedInvalidData},
		{name: "dot", in: "inter.face", wantErr: ErrConversionRejectedInvalidData},
		{name: "at sign", in: "inter@face", wantErr: ErrConversionRejectedInvalidData},
		{name: "non-ascii", in: "über", wantErr: ErrConversionRejectedInvalidData},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Conversion{trustMode: tt.trust}

			got, err := c.ToType(tt.in)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_ToValues_Unit(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    []string
		wantErr error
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

		// Forbidden data
		{name: "empty", in: "", wantErr: ErrConversionForbidData},
		{name: "only spaces", in: "   ", wantErr: ErrConversionForbidData},
		{name: "only whitespace and newlines", in: "\n \t\n", wantErr: ErrConversionForbidData},

		// Rejected data
		{name: "single quote", in: "'", wantErr: ErrConversionRejectedInvalidData},
		{name: "empty quoted value", in: "''", wantErr: ErrConversionRejectedInvalidData},
		{name: "quoted space", in: "' '", wantErr: ErrConversionRejectedInvalidData},
		{name: "quoted spaces", in: "'   '", wantErr: ErrConversionRejectedInvalidData},
		{name: "empty value at the end", in: "'a' ''", wantErr: ErrConversionRejectedInvalidData},
		{name: "empty value on its own line", in: "'a'\n''", wantErr: ErrConversionRejectedInvalidData},
	}

	c := &Conversion{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.ToValues(tt.in)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_ToPoly_Unit(t *testing.T) {
	tests := []struct {
		name      string
		trust     bool
		in        string
		wantM     map[string]map[string][]string
		wantKinds map[string][]string
		wantErr   error
	}{
		// Valid
		{
			name: "single section with single option",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
			),
			wantM: map[string]map[string][]string{
				"lan": {"proto": {"static"}},
			},
			wantKinds: map[string][]string{
				"interface": {"lan"},
			},
		},
		{
			name: "single section with several options",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.lan.ipaddr='192.168.1.1'",
				"network.lan.netmask='255.255.255.0'",
			),
			wantM: map[string]map[string][]string{
				"lan": {
					"proto":   {"static"},
					"ipaddr":  {"192.168.1.1"},
					"netmask": {"255.255.255.0"},
				},
			},
			wantKinds: map[string][]string{
				"interface": {"lan"},
			},
		},
		{
			name: "option with several values",
			in: testLines(
				"network.lan=interface",
				"network.lan.dns='8.8.8.8' '8.8.4.4'",
			),
			wantM: map[string]map[string][]string{
				"lan": {"dns": {"8.8.8.8", "8.8.4.4"}},
			},
			wantKinds: map[string][]string{
				"interface": {"lan"},
			},
		},
		{
			name: "option value with equals sign",
			in: testLines(
				"network.lan=interface",
				"network.lan.opt='a=b'",
			),
			wantM: map[string]map[string][]string{
				"lan": {"opt": {"a=b"}},
			},
			wantKinds: map[string][]string{
				"interface": {"lan"},
			},
		},
		{
			name: "two sections of the same type",
			in: testLines(
				"network.loopback=interface",
				"network.loopback.device='lo'",
				"network.loopback.proto='static'",
				"network.lan=interface",
				"network.lan.proto='static'",
			),
			wantM: map[string]map[string][]string{
				"loopback": {
					"device": {"lo"},
					"proto":  {"static"},
				},
				"lan": {"proto": {"static"}},
			},
			wantKinds: map[string][]string{
				"interface": {"loopback", "lan"},
			},
		},
		{
			name: "sections of different types",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.br=device",
				"network.br.name='br-lan'",
			),
			wantM: map[string]map[string][]string{
				"lan": {"proto": {"static"}},
				"br":  {"name": {"br-lan"}},
			},
			wantKinds: map[string][]string{
				"interface": {"lan"},
				"device":    {"br"},
			},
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
			wantM: map[string]map[string][]string{
				"@rule[0]": {
					"name":  {"Allow-DHCP"},
					"proto": {"udp"},
				},
				"@rule[1]": {"name": {"Allow-Ping"}},
			},
			wantKinds: map[string][]string{
				"rule": {"@rule[0]", "@rule[1]"},
			},
		},
		{
			name: "multiline value followed by another option",
			in: testLines(
				"foo.bar=baz",
				"foo.bar.text='line one",
				"line two'",
				"foo.bar.other='x'",
			),
			wantM: map[string]map[string][]string{
				"bar": {
					"text":  {"line one line two"},
					"other": {"x"},
				},
			},
			wantKinds: map[string][]string{
				"baz": {"bar"},
			},
		},
		{
			name: "escaped quote in value",
			in: testLines(
				"system.cfg=system",
				`system.cfg.hostname='it'\''s'`,
			),
			wantM: map[string]map[string][]string{
				"cfg": {"hostname": {"it's"}},
			},
			wantKinds: map[string][]string{
				"system": {"cfg"},
			},
		},
		{
			name: "surrounding whitespace and crlf line endings",
			in:   "\n  network.lan=interface\r\n  network.lan.proto='static'\r\n",
			wantM: map[string]map[string][]string{
				"lan": {"proto": {"static"}},
			},
			wantKinds: map[string][]string{
				"interface": {"lan"},
			},
		},
		{
			name: "section without options is skipped",
			in: testLines(
				"network.lan=interface",
				"network.wan=interface",
				"network.wan.proto='dhcp'",
			),
			wantM: map[string]map[string][]string{
				"wan": {"proto": {"dhcp"}},
			},
			wantKinds: map[string][]string{
				"interface": {"wan"},
			},
		},
		{
			name:  "trust mode skips name validation",
			trust: true,
			in: testLines(
				"net-work.la-n=inter face",
				"net-work.la-n.pr-oto='stat ic'",
			),
			wantM: map[string]map[string][]string{
				"la-n": {"pr-oto": {"stat ic"}},
			},
			wantKinds: map[string][]string{
				"inter face": {"la-n"},
			},
		},

		// Forbidden data
		{name: "empty", in: "", wantErr: ErrConversionForbidData},
		{name: "only whitespace", in: "  \n\t ", wantErr: ErrConversionForbidData},

		// Rejected data: lines without an equals sign
		{
			name:    "header without equals sign",
			in:      "network.lan",
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:    "header without equals sign in trust mode",
			trust:   true,
			in:      "network.lan",
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:    "bare equals sign",
			in:      "=",
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:    "bare equals sign in trust mode",
			trust:   true,
			in:      "=",
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:    "option without equals sign",
			in:      testLines("network.lan=interface", "network.lan.proto"),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:    "option without equals sign in trust mode",
			trust:   true,
			in:      testLines("network.lan=interface", "network.lan.proto"),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name: "second header without equals sign",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.wan",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:  "second header without equals sign in trust mode",
			trust: true,
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.wan",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name: "option without equals sign after a valid option",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"network.lan.ipaddr",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:    "multiline value without equals sign on first line",
			in:      testLines("network.lan=interface", "network.lan.text 'line one", "line two'"),
			wantErr: ErrConversionRejectedInvalidData,
		},

		// Rejected data: structure
		{
			name:    "empty line between lines",
			in:      testLines("network.lan=interface", "", "network.lan.proto='static'"),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:    "first line is an option",
			in:      "network.lan.proto='static'",
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:    "first line is an option in trust mode",
			trust:   true,
			in:      "network.lan.proto='static'",
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:    "header only",
			in:      "network.lan=interface",
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:    "headers only",
			in:      testLines("network.lan=interface", "network.wan=interface"),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:    "header with config only path",
			in:      testLines("network=interface", "network.lan.proto='static'"),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:    "header with three part path",
			in:      "network.lan.proto=interface",
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name: "different config in second header",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto='static'",
				"firewall.zone=zone",
				"firewall.zone.name='lan'",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name: "option belongs to a different section",
			in: testLines(
				"network.lan=interface",
				"network.wan.proto='dhcp'",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name: "option belongs to a different config",
			in: testLines(
				"network.lan=interface",
				"firewall.lan.proto='static'",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name: "four part option path",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto.extra='static'",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name:  "four part option path in trust mode",
			trust: true,
			in: testLines(
				"network.lan=interface",
				"network.lan.proto.extra='static'",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},

		// Rejected data: names (untrusted mode only)
		{
			name: "invalid config name",
			in: testLines(
				"net-work.lan=interface",
				"net-work.lan.proto='static'",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name: "invalid section type",
			in: testLines(
				"network.lan=inter-face",
				"network.lan.proto='static'",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name: "invalid option name",
			in: testLines(
				"network.lan=interface",
				"network.lan.pr-oto='static'",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},

		// Rejected data: values
		{
			name: "unquoted option value",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto=static",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name: "empty option value",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto=",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},
		{
			name: "empty quoted option value",
			in: testLines(
				"network.lan=interface",
				"network.lan.proto=''",
			),
			wantErr: ErrConversionRejectedInvalidData,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Conversion{trustMode: tt.trust}

			got, err := c.ToPoly(tt.in)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			require.Equal(t, tt.wantM, got.M())
			require.Equal(t, tt.wantKinds, got.Kinds())
		})
	}
}
