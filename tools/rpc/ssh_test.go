package rpc

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_SSH_QueryContext_Unit(t *testing.T) {
	t.Parallel()

	// The empty-command check runs before a session is opened, so no client is
	// needed.
	_, err := (&SSH{}).QueryContext(context.Background(), "  ", []string{"show"})

	require.ErrorIs(t, err, ErrArgumentsMalformed)
	require.EqualError(t, err, "go-rpc: arguments are malformed")
}

func Test_buildCommand_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		command         string
		arguments       []string
		want            string
		wantErrText     string
		wantErrContains string
	}{
		// Success
		{
			name:      "returns stdout",
			command:   "sh",
			arguments: []string{"-c", "printf hi"},
			want:      "hi",
		},
		{
			name:      "preserves arguments with spaces and quotes",
			command:   "sh",
			arguments: []string{"-c", `printf '%s' "$1"`, "sh", "it's fine"},
			want:      "it's fine",
		},

		// Errors
		{
			name:        "preserves stderr and exit status",
			command:     "sh",
			arguments:   []string{"-c", "echo boom >&2; exit 3"},
			wantErrText: "boom",
		},
		{
			name:            "preserves exit status without stderr",
			command:         "sh",
			arguments:       []string{"-c", "exit 3"},
			wantErrContains: "exit status 3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cmd := exec.Command("sh", "-c", buildCommand(tt.command, tt.arguments))

			var stdout, stderr bytes.Buffer

			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			stdin, err := cmd.StdinPipe()
			require.NoError(t, err)

			require.NoError(t, cmd.Start())

			err = cmd.Wait()
			_ = stdin.Close()

			if tt.wantErrText != "" || tt.wantErrContains != "" {
				require.Error(t, err)

				if tt.wantErrText != "" {
					require.Equal(t, tt.wantErrText, strings.TrimSpace(stderr.String()))
				}

				if tt.wantErrContains != "" {
					require.ErrorContains(t, err, tt.wantErrContains)
				}

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, stdout.String())
		})
	}
}

func Test_buildCommand_Cancel_Unit(t *testing.T) {
	t.Parallel()

	childFile := filepath.Join(t.TempDir(), "child.pid")

	cmd := exec.Command(
		"sh",
		"-c",
		buildCommand("sh", []string{"-c", `sleep 30 & echo $! > "$1"; wait`, "sh", childFile}),
	)

	stdin, err := cmd.StdinPipe()
	require.NoError(t, err)

	require.NoError(t, cmd.Start())

	t.Cleanup(func() {
		_ = stdin.Close()

		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	})

	var childPID int

	require.Eventually(t, func() bool {
		data, err := os.ReadFile(childFile)
		if err != nil {
			return false
		}

		pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil || pid <= 0 {
			return false
		}

		childPID = pid

		return true
	}, 2*time.Second, 10*time.Millisecond)

	require.NoError(t, stdin.Close())

	complete := make(chan error, 1)

	go func() {
		complete <- cmd.Wait()
	}()

	select {
	case err := <-complete:
		require.Error(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("wrapped command did not exit after stdin was closed")
	}

	if _, err := exec.LookPath("setsid"); err == nil {
		require.Eventually(t, func() bool {
			return errors.Is(syscall.Kill(childPID, 0), syscall.ESRCH)
		}, 2*time.Second, 20*time.Millisecond)
	} else {
		_ = syscall.Kill(childPID, syscall.SIGKILL)
	}
}
