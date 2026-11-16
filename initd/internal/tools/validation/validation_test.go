package validation

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_IsValidTarget_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		// Valid
		{name: "service name", in: "network", want: true},
		{name: "single char", in: "a", want: true},
		{name: "upper case", in: "Network", want: true},
		{name: "with digits", in: "dnsmasq2", want: true},
		{name: "digit first", in: "6relayd", want: true},
		{name: "digits only", in: "123", want: true},
		{name: "underscore first", in: "_private", want: true},
		{name: "underscore inside", in: "my_service", want: true},
		{name: "dash inside", in: "my-service", want: true},
		{name: "dot inside", in: "dnsmasq.main", want: true},
		{name: "dash, dot and underscore", in: "my-service_v2.d", want: true},
		{name: "dash last", in: "a-", want: true},
		{name: "dot last", in: "a.", want: true},
		{name: "two dots inside", in: "a..b", want: true},
		{name: "dot after dash", in: "a-.b", want: true},

		// Invalid: empty and whitespace
		{name: "empty", in: "", want: false},
		{name: "single space", in: " ", want: false},
		{name: "only whitespace", in: " \t\n", want: false},
		{name: "inner space", in: "my service", want: false},
		{name: "leading space", in: " network", want: false},
		{name: "trailing space", in: "network ", want: false},
		{name: "trailing newline", in: "network\n", want: false},
		{name: "inner newline", in: "a\nb", want: false},
		{name: "tab inside", in: "a\tb", want: false},
		{name: "null inside", in: "a\x00b", want: false},

		// Invalid: first character
		{name: "dot", in: ".", want: false},
		{name: "two dots", in: "..", want: false},
		{name: "hidden", in: ".hidden", want: false},
		{name: "dash", in: "-", want: false},
		{name: "looks like an option", in: "-network", want: false},
		{name: "two dashes", in: "--help", want: false},

		// Invalid: path
		{name: "slash inside", in: "a/b", want: false},
		{name: "slash first", in: "/network", want: false},
		{name: "slash last", in: "network/", want: false},
		{name: "whole path", in: "/etc/init.d/network", want: false},
		{name: "parent directory", in: "../network", want: false},
		{name: "backslash", in: `a\b`, want: false},

		// Invalid: shell symbols
		{name: "semicolon", in: "a;b", want: false},
		{name: "single quote", in: "a'b", want: false},
		{name: "quote and a command", in: "a'; reboot #", want: false},
		{name: "double quote", in: `a"b`, want: false},
		{name: "command substitution", in: "$(reboot)", want: false},
		{name: "dollar", in: "a$b", want: false},
		{name: "backtick", in: "`reboot`", want: false},
		{name: "ampersand", in: "a&b", want: false},
		{name: "pipe", in: "a|b", want: false},
		{name: "asterisk", in: "*", want: false},
		{name: "question mark", in: "a?", want: false},
		{name: "redirect", in: "a>b", want: false},
		{name: "equals", in: "a=b", want: false},
		{name: "colon", in: "a:b", want: false},
		{name: "at sign", in: "a@b", want: false},
		{name: "brackets", in: "a[0]", want: false},

		// Invalid: non-ascii
		{name: "latin non-ascii", in: "réseau", want: false},
		{name: "cyrillic", in: "сеть", want: false},
		{name: "cjk", in: "世界", want: false},
		{name: "emoji", in: "net😀", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, IsValidTarget(tt.in))
		})
	}
}
