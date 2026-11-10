package models

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Option_Name_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   Option
		want string
	}{
		// Valid
		{name: "plain name", in: Option{name: "proto"}, want: "proto"},
		{name: "name with underscore", in: Option{name: "ip6_assign"}, want: "ip6_assign"},
		{name: "name with values", in: opt("dns", "8.8.8.8", "8.8.4.4"), want: "dns"},

		// Empty
		{name: "zero value", in: Option{}, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.in.Name())
		})
	}
}

func Test_Option_Count_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   Option
		want int
	}{
		// Valid
		{name: "single value", in: opt("proto", "static"), want: 1},
		{name: "several values", in: opt("dns", "8.8.8.8", "8.8.4.4", "1.1.1.1"), want: 3},

		// Empty
		{name: "no values", in: opt("proto"), want: 0},
		{name: "zero value", in: Option{}, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.in.Count())
		})
	}
}
