package connection

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_NewConnectionDefault_Unit(t *testing.T) {
	got := NewConnectionDefault()

	require.NotNil(t, got)
	require.Equal(t, &ConnectionDefault{}, got)
}

func Test_ConnectionDefault_Credentials_Unit(t *testing.T) {
	tests := []struct {
		name string
		want []string
	}{
		// valid
		{name: "returns an empty non-nil slice", want: []string{}},
	}

	c := NewConnectionDefault()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.Credentials()

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_ConnectionDefault_BuildRemote_Unit(t *testing.T) {
	tests := []struct {
		name    string
		in      []string
		want    []string
		wantErr error
	}{
		// Valid
		{name: "single argument", in: []string{"uci"}, want: []string{"uci"}},
		{name: "several arguments", in: []string{"uci", "show", "network"}, want: []string{"uci", "show", "network"}},
		{name: "arguments are not quoted", in: []string{"uci", "get", "network.lan.proto"}, want: []string{"uci", "get", "network.lan.proto"}},
		{name: "already quoted argument is untouched", in: []string{"uci", "set", "a='b'"}, want: []string{"uci", "set", "a='b'"}},
		{name: "argument with spaces is untouched", in: []string{"echo", "hello world"}, want: []string{"echo", "hello world"}},
		{name: "empty string argument is accepted", in: []string{""}, want: []string{""}},

		// Invalid
		{name: "nil arguments", in: nil, wantErr: ErrConnectionForbidArguments},
		{name: "empty arguments", in: []string{}, wantErr: ErrConnectionForbidArguments},
	}

	c := NewConnectionDefault()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.BuildRemote(tt.in...)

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

func Test_ConnectionDefault_Sanitize_Unit(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr error
	}{
		// Valid
		{name: "plain value", in: "value", want: `'value'`},
		{name: "digits", in: "123", want: `'123'`},
		{name: "value with spaces", in: "a b", want: `'a b'`},
		{name: "surrounding spaces are preserved", in: "  padded  ", want: `'  padded  '`},
		{name: "value with equals sign", in: "a=b", want: `'a=b'`},
		{name: "value with dollar sign", in: "$HOME", want: `'$HOME'`},
		{name: "value with backslash", in: `back\slash`, want: `'back\slash'`},
		{name: "value with double quote", in: `say "hi"`, want: `'say "hi"'`},
		{name: "value with newline", in: "a\nb", want: "'a\nb'"},
		{name: "non-ascii value", in: "über", want: `'über'`},
		{name: "single quote inside", in: "it's", want: `'it'\''s'`},
		{name: "only a single quote", in: "'", want: `''\'''`},
		{name: "two single quotes", in: "''", want: `''\'''\'''`},
		{name: "already quoted value is quoted again", in: "'a'", want: `''\''a'\'''`},

		// Invalid
		{name: "empty", in: "", wantErr: ErrConnectionForbidArguments},
		{name: "single space", in: " ", wantErr: ErrConnectionForbidArguments},
		{name: "only whitespace", in: " \t\n", wantErr: ErrConnectionForbidArguments},
	}

	c := NewConnectionDefault()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.Sanitize(tt.in)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Equal(t, "", got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_ConnectionDefault_Delimit_Unit(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		// Valid
		{name: "delimiter closes and reopens a quoted value", want: `' '`},
	}

	c := NewConnectionDefault()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, c.Delimit())
		})
	}
}
