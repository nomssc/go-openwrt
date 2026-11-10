package execution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_RunContext_Unit(t *testing.T) {
	tests := []struct {
		name      string
		command   string
		arguments []string
		wantErr   error
	}{
		// Invalid: command
		{name: "empty command", command: "", arguments: []string{"show"}, wantErr: ErrExecutionForbidCommand},
		{name: "single space command", command: " ", arguments: []string{"show"}, wantErr: ErrExecutionForbidCommand},
		{name: "whitespace command", command: " \t\n", arguments: []string{"show"}, wantErr: ErrExecutionForbidCommand},
		{name: "empty command without arguments", command: "", arguments: nil, wantErr: ErrExecutionForbidCommand},
		{name: "command is checked before arguments", command: " ", arguments: []string{}, wantErr: ErrExecutionForbidCommand},

		// Invalid: arguments
		{name: "nil arguments", command: "uci", arguments: nil, wantErr: ErrExecutionForbidArguments},
		{name: "empty arguments", command: "uci", arguments: []string{}, wantErr: ErrExecutionForbidArguments},
		{name: "missing binary is not reached without arguments", command: "/nonexistent/binary", arguments: nil, wantErr: ErrExecutionForbidArguments},
	}

	e := &Execution{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _, err := e.RunContext(context.Background(), tt.command, tt.arguments...)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, "", got)
		})
	}
}
