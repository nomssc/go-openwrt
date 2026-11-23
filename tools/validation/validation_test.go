package validation

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_isAllowed_Unit(t *testing.T) {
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
			require.Equal(t, tt.want, isAllowed(tt.in))
		})
	}
}

// words holds the strings that a key and a type have to accept. Both are
// checked the same way, so they share the cases.
var words = []struct {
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

func Test_IsValidKey_Unit(t *testing.T) {
	for _, tt := range words {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, IsValidKey(tt.in))
		})
	}
}

func Test_IsValidType_Unit(t *testing.T) {
	for _, tt := range words {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, IsValidType(tt.in))
		})
	}
}

func Test_IsValidSection_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		// Valid: named sections
		{name: "lowercase", in: "lan", want: true},
		{name: "upper case", in: "LAN", want: true},
		{name: "digits only", in: "0", want: true},
		{name: "underscore only", in: "_", want: true},
		{name: "letters, digits and underscore", in: "wan_6", want: true},

		// Valid: anonymous sections
		{name: "anonymous section", in: "@rule[0]", want: true},
		{name: "anonymous section with a long index", in: "@rule[12]", want: true},
		{name: "anonymous section counted from the end", in: "@rule[-1]", want: true},
		{name: "anonymous section with a positive index", in: "@rule[+1]", want: true},
		{name: "anonymous section without a type", in: "@[0]", want: true},
		{name: "anonymous section with a type of digits", in: "@1[0]", want: true},
		{name: "anonymous section with an underscore", in: "@my_rule[0]", want: true},

		// Invalid: empty and whitespace
		{name: "empty", in: "", want: false},
		{name: "single space", in: " ", want: false},
		{name: "inner space", in: "la n", want: false},
		{name: "space around", in: " lan ", want: false},

		// Invalid: named sections
		{name: "dash", in: "la-n", want: false},
		{name: "dot", in: "la.n", want: false},
		{name: "newline", in: "la\nn", want: false},
		{name: "null character", in: "la\x00n", want: false},
		{name: "quote", in: "la'n", want: false},
		{name: "equals sign", in: "a=b", want: false},
		{name: "non-ascii", in: "lán", want: false},
		{name: "non-ascii digit", in: "١", want: false},
		{name: "at sign in the middle", in: "la@n", want: false},

		// Invalid: anonymous sections
		{name: "only an at sign", in: "@", want: false},
		{name: "no brackets", in: "@rule", want: false},
		{name: "only an opening bracket", in: "@rule[", want: false},
		{name: "only a closing bracket", in: "@rule]", want: false},
		{name: "only brackets", in: "@[]", want: false},
		{name: "no closing bracket", in: "@rule[0", want: false},
		{name: "no opening bracket", in: "@rule0]", want: false},
		{name: "empty index", in: "@rule[]", want: false},
		{name: "index is not a number", in: "@rule[x]", want: false},
		{name: "index with a space", in: "@rule[ 1]", want: false},
		{name: "index with a space after", in: "@rule[1 ]", want: false},
		{name: "index with a fraction", in: "@rule[1.5]", want: false},
		{name: "index in hex", in: "@rule[0x1]", want: false},
		{name: "index with an underscore", in: "@rule[1_0]", want: false},
		{name: "index too big for a number", in: "@rule[99999999999999999999]", want: false},
		{name: "index with a non-ascii digit", in: "@rule[١]", want: false},
		{name: "text after the brackets", in: "@rule[0]x", want: false},
		{name: "brackets twice", in: "@rule[0][1]", want: false},
		{name: "closing bracket twice", in: "@rule[0]]", want: false},
		{name: "opening bracket twice", in: "@rule[[0]", want: false},
		{name: "two at signs", in: "@@rule[0]", want: false},
		{name: "dash in the type", in: "@ru-le[0]", want: false},
		{name: "space in the type", in: "@ru le[0]", want: false},
		{name: "non-ascii in the type", in: "@rulé[0]", want: false},
		{name: "bracket in the type", in: "@ru]le[0]", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, IsValidSection(tt.in))
		})
	}
}

// NoPanic runs f and fails the test, instead of stopping the whole run, when f
// panics. The function indexes into the strings it is given, so a bad input
// could do that.
func noPanic[T any](t *testing.T, f func() T) (out T) {
	t.Helper()

	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("panicked: %v", p)
		}
	}()

	return f()
}

func Test_IsValidPath_Unit(t *testing.T) {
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
		{name: "single character parts", in: []string{"a", "b", "c"}, want: true},
		{name: "anonymous section", in: []string{"network", "@rule[0]"}, want: true},
		{name: "anonymous section option", in: []string{"firewall", "@rule[0]", "name"}, want: true},
		{name: "anonymous section with a long index", in: []string{"firewall", "@rule[12]", "name"}, want: true},
		{name: "anonymous section counted from the end", in: []string{"firewall", "@rule[-1]", "name"}, want: true},
		{name: "anonymous section without a type", in: []string{"firewall", "@[0]"}, want: true},
		{name: "anonymous section without a type and with an option", in: []string{"firewall", "@[0]", "name"}, want: true},
		{name: "anonymous section with a type of digits", in: []string{"firewall", "@1[0]", "name"}, want: true},
		{name: "anonymous section with a type with an underscore", in: []string{"firewall", "@my_rule[0]"}, want: true},

		// Invalid: size
		{name: "nil", in: nil, want: false},
		{name: "empty", in: []string{}, want: false},
		{name: "four parts", in: []string{"network", "lan", "proto", "extra"}, want: false},
		{name: "four valid parts of one character", in: []string{"a", "b", "c", "d"}, want: false},

		// Invalid: empty parts
		{name: "empty config", in: []string{""}, want: false},
		{name: "empty section", in: []string{"network", ""}, want: false},
		{name: "empty option", in: []string{"network", "lan", ""}, want: false},
		{name: "empty config with a section", in: []string{"", "lan"}, want: false},
		{name: "empty config with a section and an option", in: []string{"", "lan", "proto"}, want: false},
		{name: "whitespace config", in: []string{" "}, want: false},
		{name: "whitespace section", in: []string{"network", " "}, want: false},
		{name: "whitespace option", in: []string{"network", "lan", " "}, want: false},

		// Invalid: characters
		{name: "dash in config", in: []string{"net-work"}, want: false},
		{name: "dash in section", in: []string{"network", "la-n"}, want: false},
		{name: "dash in option", in: []string{"network", "lan", "pr-oto"}, want: false},
		{name: "space in config", in: []string{"net work"}, want: false},
		{name: "space in section", in: []string{"network", "la n"}, want: false},
		{name: "space around the section", in: []string{"network", " lan "}, want: false},
		{name: "space in option", in: []string{"network", "lan", "pr oto"}, want: false},
		{name: "dot in config", in: []string{"network.x"}, want: false},
		{name: "dot in section", in: []string{"network", "la.n"}, want: false},
		{name: "dot in option", in: []string{"network", "lan", "pr.oto"}, want: false},
		{name: "newline in config", in: []string{"net\nwork"}, want: false},
		{name: "newline in section", in: []string{"network", "la\nn"}, want: false},
		{name: "newline at the end of the option", in: []string{"network", "lan", "proto\n"}, want: false},
		{name: "null character in config", in: []string{"net\x00work"}, want: false},
		{name: "quote in section", in: []string{"network", "la'n"}, want: false},
		{name: "equals sign in option", in: []string{"network", "lan", "a=b"}, want: false},
		{name: "non-ascii config", in: []string{"réseau"}, want: false},
		{name: "non-ascii section", in: []string{"network", "lán"}, want: false},
		{name: "non-ascii option", in: []string{"network", "lan", "protó"}, want: false},
		{name: "non-ascii digit in section", in: []string{"network", "١"}, want: false},
		{name: "non-ascii after a valid prefix in section", in: []string{"network", "lan_ż"}, want: false},
		{name: "at sign in config", in: []string{"@rule[0]", "lan"}, want: false},
		{name: "anonymous config alone", in: []string{"@rule[0]"}, want: false},
		{name: "at sign in option", in: []string{"network", "lan", "@x"}, want: false},
		{name: "anonymous section as an option", in: []string{"network", "lan", "@rule[0]"}, want: false},
		{name: "at sign in the middle of a section", in: []string{"network", "la@n"}, want: false},

		// Invalid: anonymous sections
		{name: "only an at sign", in: []string{"network", "@"}, want: false},
		{name: "no brackets", in: []string{"network", "@rule"}, want: false},
		{name: "only an opening bracket", in: []string{"network", "@rule["}, want: false},
		{name: "only a closing bracket", in: []string{"network", "@rule]"}, want: false},
		{name: "only brackets", in: []string{"network", "@[]"}, want: false},
		{name: "no closing bracket", in: []string{"network", "@rule[0"}, want: false},
		{name: "no opening bracket", in: []string{"network", "@rule0]"}, want: false},
		{name: "empty index", in: []string{"network", "@rule[]"}, want: false},
		{name: "index is not a number", in: []string{"network", "@rule[x]"}, want: false},
		{name: "index with a space", in: []string{"network", "@rule[ 1]"}, want: false},
		{name: "index with a space after", in: []string{"network", "@rule[1 ]"}, want: false},
		{name: "index with a fraction", in: []string{"network", "@rule[1.5]"}, want: false},
		{name: "index in hex", in: []string{"network", "@rule[0x1]"}, want: false},
		{name: "index with an underscore", in: []string{"network", "@rule[1_0]"}, want: false},
		{name: "index too big for a number", in: []string{"network", "@rule[99999999999999999999]"}, want: false},
		{name: "index with a non-ascii digit", in: []string{"network", "@rule[١]"}, want: false},
		{name: "text after the brackets", in: []string{"network", "@rule[0]x"}, want: false},
		{name: "brackets twice", in: []string{"network", "@rule[0][1]"}, want: false},
		{name: "closing bracket twice", in: []string{"network", "@rule[0]]"}, want: false},
		{name: "opening bracket twice", in: []string{"network", "@rule[[0]"}, want: false},
		{name: "two at signs", in: []string{"network", "@@rule[0]"}, want: false},
		{name: "dash in the type", in: []string{"network", "@ru-le[0]"}, want: false},
		{name: "space in the type", in: []string{"network", "@ru le[0]"}, want: false},
		{name: "non-ascii in the type", in: []string{"network", "@rulé[0]"}, want: false},
		{name: "bracket in the type", in: []string{"network", "@ru]le[0]"}, want: false},
		{name: "valid anonymous section with an invalid option", in: []string{"network", "@rule[0]", "na-me"}, want: false},
		{name: "valid anonymous section with an invalid config", in: []string{"net-work", "@rule[0]"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := noPanic(t, func() bool { return IsValidPath(tt.in) })

			require.Equal(t, tt.want, got)
		})
	}

	t.Run("does not change what it is given", func(t *testing.T) {
		in := []string{"network", "@rule[0]", "name"}

		require.True(t, IsValidPath(in))
		require.Equal(t, []string{"network", "@rule[0]", "name"}, in)
	})

	t.Run("is the same on every call", func(t *testing.T) {
		in := []string{"network", "@rule[0]", "name"}

		for range 3 {
			require.True(t, IsValidPath(in))
		}
	})
}

// A word is what the config and the option have to be, and what a section has to
// be when it is named. Anything the function accepts is checked against a regular
// expression, over every string that can be built from a small alphabet.
func Test_IsValidPath_Differential_Unit(t *testing.T) {
	word := regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	section := regexp.MustCompile(`^([A-Za-z0-9_]+|@[A-Za-z0-9_]*\[[+-]?[0-9]+\])$`)

	alphabet := []string{"a", "_", "-", "@", "[", "]", "0", "1", " ", ".", "é"}

	var build func(n int) []string

	build = func(n int) []string {
		if n == 0 {
			return []string{""}
		}

		var out []string

		for _, prefix := range build(n - 1) {
			for _, a := range alphabet {
				out = append(out, prefix+a)
			}
		}

		return out
	}

	var inputs []string

	for n := 0; n <= 4; n++ {
		inputs = append(inputs, build(n)...)
	}

	t.Run("section", func(t *testing.T) {
		for _, s := range inputs {
			got := noPanic(t, func() bool { return IsValidPath([]string{"network", s}) })

			require.Equal(t, section.MatchString(s), got, "section %q", s)
		}
	})

	t.Run("config", func(t *testing.T) {
		for _, s := range inputs {
			got := noPanic(t, func() bool { return IsValidPath([]string{s}) })

			require.Equal(t, word.MatchString(s), got, "config %q", s)
		}
	})

	t.Run("option", func(t *testing.T) {
		for _, s := range inputs {
			got := noPanic(t, func() bool { return IsValidPath([]string{"network", "lan", s}) })

			require.Equal(t, word.MatchString(s), got, "option %q", s)
		}
	})

	t.Run("config of a section", func(t *testing.T) {
		for _, s := range inputs {
			got := noPanic(t, func() bool { return IsValidPath([]string{s, "lan"}) })

			require.Equal(t, word.MatchString(s), got, "config %q", s)
		}
	})

	t.Run("a long anonymous section", func(t *testing.T) {
		long := strings.Repeat("a", 10000)

		require.True(t, IsValidPath([]string{"network", "@" + long + "[0]", long}))
		require.False(t, IsValidPath([]string{"network", "@" + long + "-[0]", long}))
	})
}
