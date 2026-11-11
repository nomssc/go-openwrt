package run

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nomssc/go-openwrt/internal/execution"
)

func Test_New_Unit(t *testing.T) {
	got := New(execution.New())

	require.NotNil(t, got)
	require.NotNil(t, got.e)
	require.Equal(t, &Run{e: execution.New()}, got)
}

func Test_RunContext_Unit(t *testing.T) {
	tests := []struct {
		name      string
		command   string
		arguments []string
		wantErr   error
	}{
		// Invalid: command
		{name: "empty command", command: "", arguments: []string{"status"}, wantErr: execution.ErrForbidCommand},
		{name: "single space command", command: " ", arguments: []string{"status"}, wantErr: execution.ErrForbidCommand},
		{name: "whitespace command", command: " \t\n", arguments: []string{"status"}, wantErr: execution.ErrForbidCommand},
		{name: "empty command without arguments", command: "", arguments: nil, wantErr: execution.ErrForbidCommand},

		// Invalid: arguments
		{name: "nil arguments", command: "/etc/init.d/network", arguments: nil, wantErr: execution.ErrForbidArguments},
		{name: "empty arguments", command: "/etc/init.d/network", arguments: []string{}, wantErr: execution.ErrForbidArguments},
		{name: "missing binary is not reached without arguments", command: "/nonexistent/binary", arguments: nil, wantErr: execution.ErrForbidArguments},
	}

	r := New(execution.New())

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := r.RunContext(context.Background(), tt.command, tt.arguments...)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, "", got)
		})
	}
}
