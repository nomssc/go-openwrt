package execution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_New_Unit(t *testing.T) {
	got := New()

	require.NotNil(t, got)
	require.Equal(t, &Execution{}, got)
}

func Test_RunContext_Unit(t *testing.T) {
	tests := []struct {
		name      string
		command   string
		arguments []string
		wantErr   error
	}{
		// Invalid: command
		{name: "empty command", command: "", arguments: []string{"show"}, wantErr: ErrForbidCommand},
		{name: "single space command", command: " ", arguments: []string{"show"}, wantErr: ErrForbidCommand},
		{name: "whitespace command", command: " \t\n", arguments: []string{"show"}, wantErr: ErrForbidCommand},
		{name: "empty command without arguments", command: "", arguments: nil, wantErr: ErrForbidCommand},
		{name: "command is checked before arguments", command: " ", arguments: []string{}, wantErr: ErrForbidCommand},

		// Invalid: arguments
		{name: "nil arguments", command: "uci", arguments: nil, wantErr: ErrForbidArguments},
		{name: "empty arguments", command: "uci", arguments: []string{}, wantErr: ErrForbidArguments},
		{name: "missing binary is not reached without arguments", command: "/nonexistent/binary", arguments: nil, wantErr: ErrForbidArguments},
	}

	e := &Execution{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := e.RunContext(context.Background(), tt.command, tt.arguments...)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, "", got)
		})
	}
}
