package models

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Component_Name_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   Component
		want string
	}{
		// Valid
		{name: "plain name", in: Component{name: "lan"}, want: "lan"},
		{name: "anonymous section name", in: Component{name: "@rule[0]"}, want: "@rule[0]"},
		{name: "name with options", in: comp("lan", opt("proto", "static")), want: "lan"},

		// Empty
		{name: "zero value", in: Component{}, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.in.Name())
		})
	}
}

func Test_Component_Count_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   Component
		want int
	}{
		// Valid
		{name: "single option", in: comp("lan", opt("proto", "static")), want: 1},
		{name: "several options", in: comp("lan", opt("proto", "static"), opt("ipaddr", "10.0.0.1"), opt("dns", "a", "b")), want: 3},

		// Empty
		{name: "no options", in: comp("lan"), want: 0},
		{name: "zero value", in: Component{}, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.in.Count())
		})
	}
}

func Test_Component_Options_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   Component
		want []Option
	}{
		// Valid
		{name: "single option", in: comp("lan", opt("proto", "static")), want: []Option{opt("proto", "static")}},
		{
			name: "several options keep their order",
			in:   comp("lan", opt("proto", "static"), opt("ipaddr", "10.0.0.1"), opt("dns", "a", "b")),
			want: []Option{opt("proto", "static"), opt("ipaddr", "10.0.0.1"), opt("dns", "a", "b")},
		},

		// Empty
		{name: "nil options", in: Component{name: "lan"}, want: nil},
		{name: "zero value", in: Component{}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.in.Options())
		})
	}

	t.Run("empty non-nil options", func(t *testing.T) {
		c := Component{name: "lan", options: []Option{}}

		require.Empty(t, c.Options())
	})

	t.Run("returned slice is a copy", func(t *testing.T) {
		c := comp("lan", opt("proto", "static"), opt("ipaddr", "10.0.0.1"))

		got := c.Options()
		got[0] = opt("changed", "x")
		got = append(got, opt("added", "y"))

		require.Equal(t, []Option{opt("proto", "static"), opt("ipaddr", "10.0.0.1")}, c.options)
		require.Equal(t, 2, c.Count())
		require.Len(t, got, 3)
	})

	t.Run("every call returns its own copy", func(t *testing.T) {
		c := comp("lan", opt("proto", "static"))

		first := c.Options()
		first[0] = opt("changed", "x")

		require.Equal(t, []Option{opt("proto", "static")}, c.Options())
	})
}
