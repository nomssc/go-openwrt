package helpers

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_IsValidTarget_Unit(t *testing.T) {
	tests := []struct {
		name   string
		target string
		want   bool
	}{
		// Valid
		{name: "lower case name", target: "network", want: true},
		{name: "upper case name", target: "Network", want: true},
		{name: "mixed case name", target: "dnsMasq", want: true},
		{name: "single letter", target: "a", want: true},
		{name: "single digit", target: "7", want: true},
		{name: "single underscore", target: "_", want: true},
		{name: "digits only", target: "99", want: true},
		{name: "start order prefix", target: "S99foo", want: true},
		{name: "starts with a digit", target: "6to4", want: true},
		{name: "starts with an underscore", target: "_internal", want: true},
		{name: "with an underscore", target: "my_service", want: true},
		{name: "with a dash", target: "my-service", want: true},
		{name: "with a dot", target: "dnsmasq.main", want: true},
		{name: "all allowed characters", target: "a-b_c.d9", want: true},
		{name: "ends with a dot", target: "name.", want: true},
		{name: "ends with a dash", target: "name-", want: true},
		{name: "consecutive dots inside", target: "a..b", want: true},
		{name: "consecutive dashes inside", target: "a--b", want: true},
		{name: "long name", target: strings.Repeat("a", 4096), want: true},

		// Invalid: empty
		{name: "empty", target: "", want: false},
		{name: "single space", target: " ", want: false},
		{name: "tab", target: "\t", want: false},
		{name: "newline", target: "\n", want: false},

		// Invalid: first character
		{name: "single dot", target: ".", want: false},
		{name: "two dots", target: "..", want: false},
		{name: "starts with a dot", target: ".hidden", want: false},
		{name: "single dash", target: "-", want: false},
		{name: "starts with a dash", target: "-network", want: false},
		{name: "option like", target: "--help", want: false},

		// Invalid: path
		{name: "path separator", target: "a/b", want: false},
		{name: "trailing path separator", target: "network/", want: false},
		{name: "absolute path", target: "/etc/init.d/network", want: false},
		{name: "parent directory", target: "../network", want: false},
		{name: "backslash", target: `a\b`, want: false},

		// Invalid: whitespace
		{name: "inner space", target: "my service", want: false},
		{name: "leading space", target: " network", want: false},
		{name: "trailing space", target: "network ", want: false},
		{name: "trailing newline", target: "network\n", want: false},
		{name: "inner newline", target: "a\nb", want: false},
		{name: "carriage return", target: "a\rb", want: false},
		{name: "inner tab", target: "a\tb", want: false},
		{name: "non-breaking space", target: "a b", want: false},

		// Invalid: shell syntax
		{name: "semicolon", target: "a;b", want: false},
		{name: "single quote", target: "a'b", want: false},
		{name: "quote injection", target: "a'; reboot #", want: false},
		{name: "double quote", target: `a"b`, want: false},
		{name: "command substitution", target: "$(reboot)", want: false},
		{name: "variable", target: "$HOME", want: false},
		{name: "backticks", target: "`reboot`", want: false},
		{name: "ampersand", target: "a&b", want: false},
		{name: "pipe", target: "a|b", want: false},
		{name: "redirect", target: "a>b", want: false},
		{name: "glob star", target: "*", want: false},
		{name: "glob question", target: "a?", want: false},
		{name: "comment", target: "a#b", want: false},
		{name: "parentheses", target: "a(b)", want: false},
		{name: "braces", target: "{a,b}", want: false},
		{name: "equals", target: "a=b", want: false},
		{name: "colon", target: "a:b", want: false},

		// Invalid: other characters
		{name: "non-ascii letters", target: "żółw", want: false},
		{name: "non-ascii inside", target: "naïve", want: false},
		{name: "non-ascii digit", target: "a٣", want: false},
		{name: "emoji", target: "a😀", want: false},
		{name: "null byte", target: "a\x00b", want: false},
		{name: "invalid utf-8", target: "a\xffb", want: false},
		{name: "one bad character in a long name", target: strings.Repeat("a", 4096) + "/", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, IsValidTarget(tt.target))
		})
	}
}
