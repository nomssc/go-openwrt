package uci

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_sanitize_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "plain value", in: "static", want: "static"},
		{name: "value with a space", in: "hello world", want: "hello world"},
		{name: "single quote is kept", in: "it's", want: "it's"},
		{name: "escaped quote", in: `it'\''s`, want: "it's"},
		{name: "several escaped quotes", in: `a'\''b'\''c`, want: "a'b'c"},
		{name: "empty", in: "", want: ""},
		{name: "whitespace only", in: " \t\n", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := sanitize(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_parseLine_Unit(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		wantKeys []string
		wantList string
	}{
		{name: "section header", in: "network.lan=interface", wantKeys: []string{"network", "lan"}, wantList: "interface"},
		{name: "option", in: "network.lan.proto='static'", wantKeys: []string{"network", "lan", "proto"}, wantList: "'static'"},
		{name: "anonymous section", in: "firewall.@rule[0]=rule", wantKeys: []string{"firewall", "@rule[0]"}, wantList: "rule"},
		{name: "surrounding whitespace", in: "  network.lan=interface  ", wantKeys: []string{"network", "lan"}, wantList: "interface"},
		{name: "value containing an equals sign", in: "a.b.c=x=y", wantKeys: []string{"a", "b", "c"}, wantList: "x=y"},
		{name: "empty", in: "", wantKeys: nil, wantList: ""},
		{name: "whitespace only", in: " \t\n", wantKeys: nil, wantList: ""},
		{name: "no equals sign", in: "network.lan", wantKeys: nil, wantList: ""},
		{name: "empty value", in: "network.lan.proto=", wantKeys: nil, wantList: ""},
		{name: "whitespace value", in: "network.lan.proto=   ", wantKeys: nil, wantList: ""},
		{name: "four keys", in: "a.b.c.d=x", wantKeys: nil, wantList: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			keys, list := parseLine(tt.in)

			// Assert
			require.Equal(t, tt.wantKeys, keys)
			require.Equal(t, tt.wantList, list)
		})
	}
}

func Test_parseList_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{name: "single value", in: "'a'", want: []string{"a"}},
		{name: "two values", in: "'a' 'b'", want: []string{"a", "b"}},
		{name: "value with a space", in: "'hello world'", want: []string{"hello world"}},
		{name: "escaped quote", in: `'it'\''s'`, want: []string{"it's"}},
		{name: "empty entries are skipped", in: "'a' '' 'b'", want: []string{"a", "b"}},
		{name: "surrounding whitespace", in: "  'a' 'b'  ", want: []string{"a", "b"}},
		{name: "empty", in: "", want: nil},
		{name: "whitespace only", in: " \t\n", want: nil},
		{name: "empty quoted value", in: "''", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			got := parseList(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
		})
	}
}
