package invocation

import (
	"context"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

func shell(t *testing.T) string {
	t.Helper()

	path, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not available")
	}

	return path
}

func Test_ProcessContext_InvalidInput_Unit(t *testing.T) {
	tests := []struct {
		name      string
		command   string
		arguments []string
		wantErr   error
		wantMsg   string
	}{
		{name: "empty command", command: "", arguments: []string{"x"}, wantErr: ErrNoCommand, wantMsg: "invalid argument, no command"},
		{name: "blank command", command: " \t\n", arguments: []string{"x"}, wantErr: ErrNoCommand, wantMsg: "invalid argument, no command"},
		{name: "no arguments", command: "sh", arguments: nil, wantErr: ErrNoArguments, wantMsg: "invalid argument, no arguments"},
		{name: "empty arguments", command: "sh", arguments: []string{}, wantErr: ErrNoArguments, wantMsg: "invalid argument, no arguments"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			inv := New()

			// Act
			out, code, err := inv.ProcessContext(context.Background(), tt.command, tt.arguments...)

			// Assert
			require.Equal(t, "", out)
			require.Zero(t, code)
			require.ErrorIs(t, err, ErrInvalidArgument)
			require.ErrorIs(t, err, tt.wantErr)
			require.EqualError(t, err, tt.wantMsg)
		})
	}
}

func Test_ProcessContext_Success_Unit(t *testing.T) {
	tests := []struct {
		name   string
		script string
		want   string
	}{
		{name: "output", script: "printf hello", want: "hello"},
		{name: "output is trimmed", script: "printf '  hello  '", want: "hello"},
		{name: "no output", script: ":", want: ""},
		{name: "stderr is ignored", script: "printf out; printf err >&2", want: "out"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			sh := shell(t)
			inv := New()

			// Act
			out, code, err := inv.ProcessContext(context.Background(), sh, "-c", tt.script)

			// Assert
			require.NoError(t, err)
			require.Zero(t, code)
			require.Equal(t, tt.want, out)
		})
	}
}

func Test_ProcessContext_Failure_Unit(t *testing.T) {
	t.Run("returns the exit code and stderr", func(t *testing.T) {
		// Arrange
		sh := shell(t)
		inv := New()

		// Act
		out, code, err := inv.ProcessContext(context.Background(), sh, "-c", "printf out; printf 'boom\n' >&2; exit 7")

		// Assert
		require.Equal(t, "", out)
		require.Equal(t, 7, code)
		require.EqualError(t, err, "boom")
	})

	t.Run("trims stderr", func(t *testing.T) {
		// Arrange
		sh := shell(t)
		inv := New()

		// Act
		out, code, err := inv.ProcessContext(context.Background(), sh, "-c", "printf '  boom  \n' >&2; exit 3")

		// Assert
		require.Equal(t, "", out)
		require.Equal(t, 3, code)
		require.EqualError(t, err, "boom")
	})

	t.Run("falls back to the exec error when stderr is empty", func(t *testing.T) {
		// Arrange
		sh := shell(t)
		inv := New()

		// Act
		out, code, err := inv.ProcessContext(context.Background(), sh, "-c", "exit 7")

		// Assert
		require.Equal(t, "", out)
		require.Equal(t, 7, code)
		require.Error(t, err)
		require.Contains(t, err.Error(), "exit status 7")
	})

	t.Run("reports a missing binary", func(t *testing.T) {
		// Arrange
		inv := New()

		// Act
		out, code, err := inv.ProcessContext(context.Background(), "definitely-not-a-real-binary-passwall", "arg")

		// Assert
		require.Equal(t, "", out)
		require.Zero(t, code)
		require.Error(t, err)
		require.ErrorIs(t, err, exec.ErrNotFound)
	})
}
