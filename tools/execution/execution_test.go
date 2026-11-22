package execution

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// RequireShell skips the test where there is no sh to run the scripts with.
func requireShell(t *testing.T) {
	t.Helper()

	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh is not available")
	}
}

// Script builds the arguments that run a shell script. The script is the only
// part that is interpreted, everything after it is passed as $1, $2 and so on.
func script(body string, arguments ...string) []string {
	return append([]string{"-c", body, "sh"}, arguments...)
}

func Test_New_Unit(t *testing.T) {
	got := New()

	require.NotNil(t, got)
	require.Equal(t, &Execution{}, got)
}

func Test_Execution_RunContext_Unit(t *testing.T) {
	requireShell(t)

	tests := []struct {
		name      string
		command   string
		arguments []string

		wantOut string
		wantErr error  // Sentinel that the error has to wrap.
		wantMsg string // Whole message of the error, checked only when wantErr is not set.
		wantAny bool   // Any error is enough.
		wantSub string // Part of the message that the error has to contain.
	}{
		// Valid
		{name: "output", command: "sh", arguments: script(`printf hello`), wantOut: "hello"},
		{name: "output is not trimmed", command: "sh", arguments: script(`printf '  hello\n\n'`), wantOut: "  hello\n\n"},
		{name: "multiline output", command: "sh", arguments: script(`printf 'a\nb\nc\n'`), wantOut: "a\nb\nc\n"},
		{name: "no output", command: "sh", arguments: script(`:`), wantOut: ""},
		{name: "stderr is not part of the output", command: "sh", arguments: script(`printf out; printf err >&2`), wantOut: "out"},
		{name: "stderr alone on success", command: "sh", arguments: script(`printf err >&2`), wantOut: ""},
		{name: "arguments are passed one by one", command: "sh", arguments: script(`printf '%s|%s|%s' "$1" "$2" "$3"`, "a", "b c", "d"), wantOut: "a|b c|d"},
		{name: "empty argument is kept", command: "sh", arguments: script(`printf '[%s]' "$1"`, ""), wantOut: "[]"},
		{name: "shell symbols in an argument are not interpreted", command: "sh", arguments: script(`printf '%s' "$1"`, "a'; reboot #$(reboot)`reboot`"), wantOut: "a'; reboot #$(reboot)`reboot`"},
		{name: "newline in an argument", command: "sh", arguments: script(`printf '%s' "$1"`, "a\nb"), wantOut: "a\nb"},
		{name: "non-ascii argument", command: "sh", arguments: script(`printf '%s' "$1"`, "żółw"), wantOut: "żółw"},
		{name: "command without a path", command: "printf", arguments: []string{"%s", "x"}, wantOut: "x"},

		// Invalid: command
		{name: "empty command", command: "", arguments: []string{"x"}, wantErr: ErrInvalidInput, wantSub: "unusable command"},
		{name: "single space command", command: " ", arguments: []string{"x"}, wantErr: ErrInvalidInput, wantSub: "unusable command"},
		{name: "whitespace command", command: " \t\n", arguments: []string{"x"}, wantErr: ErrInvalidInput, wantSub: "unusable command"},
		{name: "empty command without arguments", command: "", arguments: nil, wantErr: ErrInvalidInput, wantSub: "unusable command"},

		// Invalid: arguments
		{name: "nil arguments", command: "sh", arguments: nil, wantErr: ErrInvalidInput, wantSub: "unusable arguments"},
		{name: "empty arguments", command: "sh", arguments: []string{}, wantErr: ErrInvalidInput, wantSub: "unusable arguments"},
		{name: "missing binary is not reached without arguments", command: "/nonexistent/binary", arguments: nil, wantErr: ErrInvalidInput, wantSub: "unusable arguments"},

		// Invalid: connection
		{name: "exit code 255", command: "sh", arguments: script(`printf 'ssh: connect to host x port 22: Connection refused' >&2; exit 255`), wantErr: ErrConnectionImpossible, wantSub: "Connection refused"},
		{name: "exit code 255 trims stderr", command: "sh", arguments: script(`printf '\n  refused  \n\n' >&2; exit 255`), wantErr: ErrConnectionImpossible, wantSub: ": refused"},
		{name: "exit code 255 without stderr", command: "sh", arguments: script(`exit 255`), wantErr: ErrConnectionImpossible},
		{name: "exit code 255 drops the output", command: "sh", arguments: script(`printf out; printf err >&2; exit 255`), wantErr: ErrConnectionImpossible, wantSub: "err"},

		// Invalid: running
		{name: "exit code 1 reports stderr", command: "sh", arguments: script(`printf 'uci: Entry not found' >&2; exit 1`), wantMsg: "uci: Entry not found"},
		{name: "exit code 1 trims stderr", command: "sh", arguments: script(`printf '\n  uci: Parse error \n\n' >&2; exit 1`), wantMsg: "uci: Parse error"},
		{name: "exit code 1 drops the output", command: "sh", arguments: script(`printf out; printf err >&2; exit 1`), wantMsg: "err"},
		{name: "exit code 1 without stderr", command: "sh", arguments: script(`printf out; exit 1`), wantAny: true},
		{name: "exit code 2", command: "sh", arguments: script(`printf bad >&2; exit 2`), wantMsg: "bad"},
		{name: "exit code 254 is not a connection error", command: "sh", arguments: script(`printf bad >&2; exit 254`), wantMsg: "bad"},
		{name: "exit code 127", command: "sh", arguments: script(`printf nope >&2; exit 127`), wantMsg: "nope"},
		{name: "multiline stderr", command: "sh", arguments: script(`printf 'a\nb' >&2; exit 1`), wantMsg: "a\nb"},
		{name: "missing binary", command: "/nonexistent/binary", arguments: []string{"x"}, wantAny: true},
		{name: "binary that is not executable", command: "/etc/passwd", arguments: []string{"x"}, wantAny: true},
		{name: "directory instead of a binary", command: "/tmp", arguments: []string{"x"}, wantAny: true},
	}

	e := New()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				got string
				err error
			)

			require.NotPanics(t, func() { got, err = e.RunContext(context.Background(), tt.command, tt.arguments...) })

			if tt.wantErr == nil && !tt.wantAny && tt.wantMsg == "" && tt.wantSub == "" {
				require.NoError(t, err)
				require.Equal(t, tt.wantOut, got)

				return
			}

			require.Error(t, err)
			require.Equal(t, "", got)

			switch {
			case tt.wantErr != nil:
				require.ErrorIs(t, err, tt.wantErr)
			case !tt.wantAny:
				require.Equal(t, tt.wantMsg, err.Error())
			default:
				// Without stderr the error has to explain itself.
				require.NotEmpty(t, err.Error())
				require.NotContains(t, err.Error(), "&{")
			}

			if tt.wantSub != "" {
				require.Contains(t, err.Error(), tt.wantSub)
			}

			// Only the failing stage is reported.
			if tt.wantErr != ErrInvalidInput {
				require.NotErrorIs(t, err, ErrInvalidInput)
			}

			if tt.wantErr != ErrConnectionImpossible {
				require.NotErrorIs(t, err, ErrConnectionImpossible)
			}
		})
	}
}

func Test_Execution_RunContext_Context_Unit(t *testing.T) {
	requireShell(t)

	e := New()

	t.Run("canceled before the run", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		marker := t.TempDir() + "/started"

		got, err := e.RunContext(ctx, "sh", script(`: > "$1"`, marker)...)

		require.Error(t, err)
		require.Equal(t, "", got)
		require.NoFileExists(t, marker, "a canceled context must not start the command")
	})

	t.Run("deadline stops a long command", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		start := time.Now()

		got, err := e.RunContext(ctx, "sh", script(`printf out; exec sleep 5`)...)

		require.Error(t, err)
		require.Equal(t, "", got)
		require.Less(t, time.Since(start), 3*time.Second)
		require.NotErrorIs(t, err, ErrInvalidInput)
		require.NotErrorIs(t, err, ErrConnectionImpossible)
	})

	t.Run("canceled while running", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())

		time.AfterFunc(100*time.Millisecond, cancel)

		start := time.Now()

		got, err := e.RunContext(ctx, "sh", script(`exec sleep 5`)...)

		require.Error(t, err)
		require.Equal(t, "", got)
		require.Less(t, time.Since(start), 3*time.Second)
	})

	t.Run("live context does not interfere", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()

		got, err := e.RunContext(ctx, "sh", script(`printf ok`)...)

		require.NoError(t, err)
		require.Equal(t, "ok", got)
	})

	t.Run("input validation comes before the context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := e.RunContext(ctx, "", "x")

		require.ErrorIs(t, err, ErrInvalidInput)
	})

	t.Run("calls do not share state", func(t *testing.T) {
		_, err := e.RunContext(context.Background(), "sh", script(`printf bad >&2; exit 1`)...)
		require.Error(t, err)

		got, err := e.RunContext(context.Background(), "sh", script(`printf ok`)...)

		require.NoError(t, err)
		require.Equal(t, "ok", got)
	})
}
