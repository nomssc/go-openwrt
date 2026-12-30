package rpc

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func testContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	return ctx
}

// shellPath returns the path to a POSIX shell, skipping the test when none is
// available.
func shellPath(t *testing.T) string {
	t.Helper()

	path, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not available")
	}

	return path
}

func Test_Default_QueryContext_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		command         func(t *testing.T) string
		arguments       []string
		cancel          bool
		want            string
		wantErrIs       []error
		wantErrText     string
		wantErrContains string
	}{
		// valid calls
		{
			name:      "returns trimmed stdout",
			command:   shellPath,
			arguments: []string{"-c", "printf '  hello \\n'"},
			want:      "hello",
		},

		// invalid calls and failures
		{
			name:        "rejects an empty command",
			command:     func(t *testing.T) string { t.Helper(); return " " },
			wantErrIs:   []error{ErrArgumentsMalformed},
			wantErrText: "go-rpc: arguments are malformed",
		},
		{
			name:      "returns the context error when cancelled",
			command:   shellPath,
			arguments: []string{"-c", "sleep 5"},
			cancel:    true,
			wantErrIs: []error{context.Canceled},
		},
		{
			name:        "reports a missing utility",
			command:     func(t *testing.T) string { t.Helper(); return "definitely-not-a-real-binary" },
			wantErrIs:   []error{ErrUtilityNotInstalled},
			wantErrText: "go-rpc: utility is not installed",
		},
		{
			name: "reports a missing utility path",
			command: func(t *testing.T) string {
				t.Helper()

				return filepath.Join(t.TempDir(), "missing")
			},
			wantErrIs: []error{ErrUtilityNotInstalled},
		},
		{
			name:        "reports stderr on a non-zero exit",
			command:     shellPath,
			arguments:   []string{"-c", "echo boom >&2; exit 3"},
			wantErrText: "go-rpc: process failed (boom)",
		},
		{
			name:            "reports the exit status without stderr",
			command:         shellPath,
			arguments:       []string{"-c", "exit 3"},
			wantErrContains: "go-rpc: process failed (exit status 3)",
		},
		{
			name:        "treats exit code 127 as a process failure",
			command:     shellPath,
			arguments:   []string{"-c", "exit 127"},
			wantErrText: "go-rpc: process failed (exit status 127)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := testContext(t)

			if tt.cancel {
				cancelled, cancel := context.WithCancel(ctx)
				cancel()

				ctx = cancelled
			}

			got, err := NewDefault().QueryContext(ctx, tt.command(t), tt.arguments)

			if len(tt.wantErrIs) != 0 || tt.wantErrText != "" || tt.wantErrContains != "" {
				require.Error(t, err)

				for _, target := range tt.wantErrIs {
					require.ErrorIs(t, err, target)
				}

				if tt.wantErrText != "" {
					require.EqualError(t, err, tt.wantErrText)
				}

				if tt.wantErrContains != "" {
					require.ErrorContains(t, err, tt.wantErrContains)
				}

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_Default_Query_Unit(t *testing.T) {
	t.Parallel()

	got, err := NewDefault().Query(shellPath(t), []string{"-c", "printf hi"})

	require.NoError(t, err)
	require.Equal(t, "hi", got)
}
