package rpc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_buildCommand_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		command   string
		arguments []string
		want      string
	}{
		{name: "no arguments", command: "uci", arguments: nil, want: "uci"},
		{name: "single argument", command: "uci", arguments: []string{"show"}, want: "uci 'show'"},
		{
			name:      "several arguments",
			command:   "uci",
			arguments: []string{"show", "network.lan"},
			want:      "uci 'show' 'network.lan'",
		},
		{name: "empty argument", command: "uci", arguments: []string{""}, want: "uci ''"},
		{
			name:      "argument with spaces",
			command:   "echo",
			arguments: []string{"My Wifi"},
			want:      "echo 'My Wifi'",
		},
		{
			name:      "argument with an apostrophe",
			command:   "echo",
			arguments: []string{"it's"},
			want:      `echo 'it'\''s'`,
		},
		{
			name:      "shell metacharacters are quoted",
			command:   "echo",
			arguments: []string{"; rm -rf /"},
			want:      "echo '; rm -rf /'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.want, buildCommand(tt.command, tt.arguments))
		})
	}
}

func Test_SSH_QueryContext_Unit(t *testing.T) {
	t.Parallel()

	// The empty-command check runs before a session is opened, so no client is
	// needed.
	_, err := (&SSH{}).QueryContext(context.Background(), "  ", []string{"show"})

	require.ErrorIs(t, err, ErrInvalidArgument)
	require.ErrorIs(t, err, ErrEmptyCommand)
}
