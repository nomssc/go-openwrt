package validation

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// wordCases are shared by IsValidKey and IsValidType: both accept the same
// names (letters, digits and underscores, with no whitespace).
var wordCases = []struct {
	name string
	in   string
	want bool
}{
	{name: "lowercase letters", in: "lan", want: true},
	{name: "uppercase letters", in: "WAN", want: true},
	{name: "mixed case", in: "wAn", want: true},
	{name: "digits only", in: "123", want: true},
	{name: "letters and digits", in: "wan6", want: true},
	{name: "underscore", in: "wan_6", want: true},
	{name: "underscore only", in: "_", want: true},
	{name: "all allowed characters", in: "aZ_09", want: true},

	{name: "empty", in: "", want: false},
	{name: "space only", in: " ", want: false},
	{name: "whitespace only", in: " \t\n", want: false},
	{name: "inner space", in: "a b", want: false},
	{name: "leading space", in: " lan", want: false},
	{name: "trailing space", in: "lan ", want: false},
	{name: "dash", in: "a-b", want: false},
	{name: "dot", in: "a.b", want: false},
	{name: "at sign", in: "a@b", want: false},
	{name: "brackets", in: "a[0]", want: false},
	{name: "null byte", in: "a\x00b", want: false},
	{name: "non-ascii letter", in: "über", want: false},
	{name: "cjk", in: "世界", want: false},
	{name: "emoji", in: "lan😀", want: false},
}

func Test_IsValidKey_Unit(t *testing.T) {
	t.Parallel()

	for _, tt := range wordCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Act
			got := IsValidKey(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_IsValidType_Unit(t *testing.T) {
	t.Parallel()

	for _, tt := range wordCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Act
			got := IsValidType(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_IsValidSection_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want bool
	}{
		{name: "named section", in: "lan", want: true},
		{name: "uppercase named section", in: "LAN", want: true},
		{name: "section with digits and underscore", in: "wan_6", want: true},
		{name: "section that is only digits", in: "0", want: true},

		{name: "anonymous section", in: "@rule[0]", want: true},
		{name: "anonymous section with a long index", in: "@rule[12]", want: true},
		{name: "anonymous section with a negative index", in: "@rule[-1]", want: true},
		{name: "anonymous section with an explicit plus", in: "@rule[+1]", want: true},
		{name: "anonymous section without a type", in: "@[0]", want: true},
		{name: "anonymous section with a numeric type", in: "@1[0]", want: true},
		{name: "anonymous section with an underscore in the type", in: "@my_rule[0]", want: true},

		{name: "empty", in: "", want: false},
		{name: "space only", in: " ", want: false},
		{name: "inner space", in: "la n", want: false},
		{name: "leading space", in: " lan", want: false},
		{name: "trailing space", in: "lan ", want: false},
		{name: "dash", in: "la-n", want: false},
		{name: "dot", in: "la.n", want: false},
		{name: "newline", in: "la\nn", want: false},
		{name: "null byte", in: "la\x00n", want: false},
		{name: "quote", in: "la'n", want: false},
		{name: "equals sign", in: "a=b", want: false},
		{name: "non-ascii", in: "lán", want: false},
		{name: "non-ascii digit", in: "١", want: false},
		{name: "at sign in the middle", in: "la@n", want: false},

		{name: "only an at sign", in: "@", want: false},
		{name: "anonymous without brackets", in: "@rule", want: false},
		{name: "anonymous with only an opening bracket", in: "@rule[", want: false},
		{name: "anonymous with only a closing bracket", in: "@rule]", want: false},
		{name: "anonymous with empty brackets", in: "@[]", want: false},
		{name: "anonymous without a closing bracket", in: "@rule[0", want: false},
		{name: "anonymous without an opening bracket", in: "@rule0]", want: false},
		{name: "anonymous with an empty index", in: "@rule[]", want: false},
		{name: "anonymous with a non-numeric index", in: "@rule[x]", want: false},
		{name: "anonymous index with a leading space", in: "@rule[ 1]", want: false},
		{name: "anonymous index with a trailing space", in: "@rule[1 ]", want: false},
		{name: "anonymous index with a fraction", in: "@rule[1.5]", want: false},
		{name: "anonymous index in hex", in: "@rule[0x1]", want: false},
		{name: "anonymous index with an underscore", in: "@rule[1_0]", want: false},
		{name: "anonymous index too large for an int", in: "@rule[99999999999999999999]", want: false},
		{name: "anonymous index with a non-ascii digit", in: "@rule[١]", want: false},
		{name: "text after the brackets", in: "@rule[0]x", want: false},
		{name: "two bracket groups", in: "@rule[0][1]", want: false},
		{name: "double closing bracket", in: "@rule[0]]", want: false},
		{name: "double opening bracket", in: "@rule[[0]", want: false},
		{name: "two at signs", in: "@@rule[0]", want: false},
		{name: "dash in the type", in: "@ru-le[0]", want: false},
		{name: "space in the type", in: "@ru le[0]", want: false},
		{name: "non-ascii in the type", in: "@rulé[0]", want: false},
		{name: "bracket in the type", in: "@ru]le[0]", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Act
			got := IsValidSection(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_IsValidPath_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   []string
		want bool
	}{
		{name: "config only", in: []string{"network"}, want: true},
		{name: "config and section", in: []string{"network", "lan"}, want: true},
		{name: "config, section and option", in: []string{"network", "lan", "proto"}, want: true},
		{name: "all parts with digits and underscores", in: []string{"a_1", "b_2", "c_3"}, want: true},
		{name: "anonymous section", in: []string{"network", "@rule[0]"}, want: true},
		{name: "anonymous section with an option", in: []string{"firewall", "@rule[0]", "name"}, want: true},
		{name: "anonymous section with a negative index", in: []string{"firewall", "@rule[-1]", "name"}, want: true},

		{name: "nil", in: nil, want: false},
		{name: "empty", in: []string{}, want: false},
		{name: "four parts", in: []string{"network", "lan", "proto", "extra"}, want: false},
		{name: "empty config", in: []string{""}, want: false},
		{name: "empty section", in: []string{"network", ""}, want: false},
		{name: "empty option", in: []string{"network", "lan", ""}, want: false},
		{name: "empty config with a section", in: []string{"", "lan"}, want: false},
		{name: "whitespace config", in: []string{" "}, want: false},
		{name: "whitespace section", in: []string{"network", " "}, want: false},
		{name: "whitespace option", in: []string{"network", "lan", " "}, want: false},
		{name: "dash in config", in: []string{"net-work"}, want: false},
		{name: "dash in section", in: []string{"network", "la-n"}, want: false},
		{name: "dash in option", in: []string{"network", "lan", "pr-oto"}, want: false},
		{name: "space in section", in: []string{"network", "la n"}, want: false},
		{name: "dot in config", in: []string{"network.x"}, want: false},
		{name: "dot in option", in: []string{"network", "lan", "pr.oto"}, want: false},
		{name: "newline in option", in: []string{"network", "lan", "proto\n"}, want: false},
		{name: "non-ascii section", in: []string{"network", "lán"}, want: false},
		{name: "at sign in config", in: []string{"@rule[0]", "lan"}, want: false},
		{name: "anonymous config alone", in: []string{"@rule[0]"}, want: false},
		{name: "at sign in option", in: []string{"network", "lan", "@x"}, want: false},
		{name: "anonymous section as an option", in: []string{"network", "lan", "@rule[0]"}, want: false},
		{name: "at sign in the middle of a section", in: []string{"network", "la@n"}, want: false},
		{name: "invalid anonymous section", in: []string{"network", "@rule[x]"}, want: false},
		{name: "valid anonymous section with an invalid option", in: []string{"network", "@rule[0]", "na-me"}, want: false},
		{name: "valid anonymous section with an invalid config", in: []string{"net-work", "@rule[0]"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Act
			got := IsValidPath(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
		})
	}

	t.Run("does not mutate the path", func(t *testing.T) {
		t.Parallel()

		// Arrange
		in := []string{"network", "@rule[0]", "name"}

		// Act
		got := IsValidPath(in)

		// Assert
		require.True(t, got)
		require.Equal(t, []string{"network", "@rule[0]", "name"}, in)
	})
}
