package validation

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_IsAlphanumeric_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   rune
		want bool
	}{
		// Valid
		{name: "lowercase first", in: 'a', want: true},
		{name: "lowercase middle", in: 'm', want: true},
		{name: "lowercase last", in: 'z', want: true},
		{name: "uppercase first", in: 'A', want: true},
		{name: "uppercase middle", in: 'M', want: true},
		{name: "uppercase last", in: 'Z', want: true},
		{name: "digit first", in: '0', want: true},
		{name: "digit last", in: '9', want: true},
		{name: "underscore", in: '_', want: true},

		// Invalid: whitespace and control
		{name: "space", in: ' ', want: false},
		{name: "tab", in: '\t', want: false},
		{name: "newline", in: '\n', want: false},
		{name: "null", in: 0, want: false},

		// Invalid: ascii punctuation
		{name: "dash", in: '-', want: false},
		{name: "dot", in: '.', want: false},

		// Invalid: neighbours of the allowed ranges
		{name: "slash (right before '0')", in: '/', want: false},
		{name: "colon (right after '9')", in: ':', want: false},
		{name: "at sign (right before 'A')", in: '@', want: false},
		{name: "open bracket (right after 'Z')", in: '[', want: false},
		{name: "close bracket", in: ']', want: false},
		{name: "backtick (right before 'a')", in: '`', want: false},
		{name: "open brace (right after 'z')", in: '{', want: false},

		// Invalid: non-ascii
		{name: "latin non-ascii", in: 'é', want: false},
		{name: "cyrillic", in: 'ж', want: false},
		{name: "cjk", in: '世', want: false},
		{name: "emoji", in: '😀', want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, IsAlphanumeric(tt.in))
		})
	}
}

func Test_IsAlphanumericWord_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		// Valid
		{name: "lowercase letters", in: "lan", want: true},
		{name: "uppercase letters", in: "WAN", want: true},
		{name: "mixed case", in: "wAn", want: true},
		{name: "digits only", in: "123", want: true},
		{name: "letters and digits", in: "wan6", want: true},
		{name: "with underscore", in: "wan_6", want: true},
		{name: "underscore only", in: "_", want: true},
		{name: "leading underscore", in: "_private", want: true},
		{name: "trailing underscore", in: "name_", want: true},
		{name: "single char", in: "a", want: true},
		{name: "everything allowed", in: "aZ_09", want: true},

		// Invalid: empty and whitespace
		{name: "empty", in: "", want: false},
		{name: "single space", in: " ", want: false},
		{name: "only whitespace", in: " \t\n", want: false},
		{name: "inner space", in: "a b", want: false},
		{name: "leading space", in: " lan", want: false},
		{name: "trailing space", in: "lan ", want: false},
		{name: "trailing newline", in: "lan\n", want: false},

		// Invalid: special characters
		{name: "dash", in: "a-b", want: false},
		{name: "dot", in: "a.b", want: false},
		{name: "at sign", in: "a@b", want: false},
		{name: "brackets", in: "a[0]", want: false},
		{name: "single special char", in: "-", want: false},

		// Invalid: non-ascii
		{name: "non-ascii letter", in: "über", want: false},
		{name: "cjk", in: "世界", want: false},
		{name: "emoji", in: "lan😀", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, IsAlphanumericWord(tt.in))
		})
	}
}

func Test_IsValidPath_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want bool
	}{
		// Valid: config only
		{name: "config only", in: []string{"network"}, want: true},
		{name: "config with underscore and digits", in: []string{"my_cfg1"}, want: true},

		// Valid: config + named section
		{name: "config and named section", in: []string{"network", "lan"}, want: true},
		{name: "section with underscore", in: []string{"network", "wan_6"}, want: true},
		{name: "section with digits only", in: []string{"network", "123"}, want: true},

		// Valid: config + anonymous section
		{name: "anonymous section index 0", in: []string{"firewall", "@rule[0]"}, want: true},
		{name: "anonymous section index 12", in: []string{"firewall", "@rule[12]"}, want: true},
		{name: "anonymous section negative index", in: []string{"firewall", "@rule[-1]"}, want: true},
		{name: "anonymous section explicit plus index", in: []string{"firewall", "@rule[+1]"}, want: true},
		{name: "anonymous section type with underscore", in: []string{"firewall", "@port_forward[3]"}, want: true},
		{name: "anonymous section without type", in: []string{"firewall", "@[0]"}, want: true},

		// Valid: config + section + option
		{name: "config section option", in: []string{"network", "lan", "proto"}, want: true},
		{name: "option with underscore", in: []string{"network", "lan", "ip6_assign"}, want: true},
		{name: "anonymous section with option", in: []string{"firewall", "@rule[0]", "target"}, want: true},
		{name: "anonymous negative index with option", in: []string{"firewall", "@rule[-1]", "target"}, want: true},

		// Invalid: wrong length
		{name: "nil slice", in: nil, want: false},
		{name: "empty slice", in: []string{}, want: false},
		{name: "too many parts", in: []string{"network", "lan", "proto", "extra"}, want: false},

		// Invalid: config (first part)
		{name: "empty config", in: []string{""}, want: false},
		{name: "whitespace config", in: []string{" "}, want: false},
		{name: "config with dash", in: []string{"net-work"}, want: false},
		{name: "config with space", in: []string{"net work"}, want: false},
		{name: "config with dot", in: []string{"network.lan"}, want: false},
		{name: "empty config with section", in: []string{"", "lan"}, want: false},
		{name: "bad config with valid section and option", in: []string{"net-work", "lan", "proto"}, want: false},

		// Invalid: option (third part)
		{name: "empty option", in: []string{"network", "lan", ""}, want: false},
		{name: "whitespace option", in: []string{"network", "lan", " "}, want: false},
		{name: "option with dash", in: []string{"network", "lan", "ip-assign"}, want: false},
		{name: "option with space", in: []string{"network", "lan", "ip assign"}, want: false},
		{name: "option looks like anonymous section", in: []string{"network", "lan", "@opt[0]"}, want: false},

		// Invalid: named section
		{name: "empty section", in: []string{"network", ""}, want: false},
		{name: "section with dash", in: []string{"network", "la-n"}, want: false},
		{name: "section with space", in: []string{"network", "la n"}, want: false},
		{name: "section with dot", in: []string{"network", "la.n"}, want: false},
		{name: "section with non-ascii", in: []string{"network", "lań"}, want: false},
		{name: "section with brackets but no at sign", in: []string{"network", "rule[0]"}, want: false},
		{name: "section with at sign in the middle", in: []string{"network", "ru@le"}, want: false},

		// Invalid: anonymous section
		{name: "only at sign", in: []string{"firewall", "@"}, want: false},
		{name: "at sign and open bracket", in: []string{"firewall", "@["}, want: false},
		{name: "at sign and close bracket", in: []string{"firewall", "@]"}, want: false},
		{name: "no brackets", in: []string{"firewall", "@rule"}, want: false},
		{name: "missing open bracket", in: []string{"firewall", "@rule0]"}, want: false},
		{name: "missing close bracket", in: []string{"firewall", "@rule[0"}, want: false},
		{name: "trailing chars after close bracket", in: []string{"firewall", "@rule[0]x"}, want: false},
		{name: "empty index", in: []string{"firewall", "@rule[]"}, want: false},
		{name: "non-numeric index", in: []string{"firewall", "@rule[a]"}, want: false},
		{name: "float index", in: []string{"firewall", "@rule[1.5]"}, want: false},
		{name: "index with space", in: []string{"firewall", "@rule[ 1]"}, want: false},
		{name: "type with dash", in: []string{"firewall", "@ru-le[0]"}, want: false},
		{name: "type with space", in: []string{"firewall", "@ru le[0]"}, want: false},
		{name: "type with non-ascii", in: []string{"firewall", "@rulé[0]"}, want: false},
		{name: "reversed brackets", in: []string{"firewall", "@rule]0["}, want: false},
		{name: "valid anonymous section with bad option", in: []string{"firewall", "@rule[0]", "tar-get"}, want: false},
		{name: "valid anonymous section with empty option", in: []string{"firewall", "@rule[0]", ""}, want: false},
		{name: "valid anonymous section with bad config", in: []string{"fire wall", "@rule[0]"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, IsValidPath(tt.in))
		})
	}
}
