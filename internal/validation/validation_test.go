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
