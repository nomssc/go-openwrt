package initd

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nomssc/go-openwrt/initd/internal/utility"
	"github.com/nomssc/go-openwrt/tools/execution"
)

// Both connections must satisfy the initd Connector interface, which now
// requires Close() in addition to Route() and PrepareRemote().
var (
	_ Connector = (*ConnectionDefault)(nil)
	_ Connector = (*ConnectionSSH)(nil)
)

type ctxKey struct{}

type processCall struct {
	ctx   context.Context
	query utility.Query
}

// MockProcessor records every call and answers with the configured result.
type mockProcessor struct {
	out   string
	err   error
	calls []processCall
}

func (m *mockProcessor) ProcessContext(ctx context.Context, q utility.Query) (string, error) {
	m.calls = append(m.calls, processCall{ctx: ctx, query: q})

	return m.out, m.err
}

// Sentinels are all the errors that the package answers with itself. A case
// names the ones it expects, and every other one must be absent.
var sentinels = []error{ErrInvalidInput, ErrProcessingFailure}

func requireOnly(t *testing.T, err error, want ...error) {
	t.Helper()

	for _, s := range sentinels {
		var wanted bool

		for _, w := range want {
			if errors.Is(w, s) {
				wanted = true
			}
		}

		if wanted {
			require.ErrorIs(t, err, s)
		} else {
			require.NotErrorIs(t, err, s)
		}
	}
}

// Safely turns a panic into an error, so that one broken case does not stop
// the rest of the table.
func safely(f func() error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panicked: %v", p)
		}
	}()

	return f()
}

var errProcessor = errors.New("processor failed")

// BlankTargets are refused by every method before anything else happens.
var blankTargets = []string{"", " ", "   ", "\t", "\n", " \t\n"}

func Test_New_Unit(t *testing.T) {
	ssh := NewConnectionSSH("root", "192.168.1.1", 22, "/root/.ssh/id")

	tests := []struct {
		name   string
		target string
		conn   Connector
	}{
		// Valid
		{name: "default connection", target: "network", conn: NewConnectionDefault()},
		{name: "ssh connection", target: "network", conn: ssh},
		{name: "service name", target: "passwall", conn: ssh},
		{name: "with a dash", target: "my-service", conn: ssh},
		{name: "with an underscore", target: "my_service", conn: ssh},
		{name: "with a dot", target: "dnsmasq.main", conn: ssh},

		// New only stores what it is given: the methods refuse an unusable target
		{name: "empty target is not checked", target: "", conn: ssh},
		{name: "whitespace target is not checked", target: " ", conn: ssh},
		{name: "unsafe target is not checked", target: "a'; reboot #", conn: ssh},
		{name: "nil connection is not checked", target: "network", conn: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *InitD

			require.NotPanics(t, func() { got = New(tt.target, tt.conn) })

			require.NotNil(t, got)
			require.Equal(t, tt.target, got.target)
			require.Equal(t, utility.New(tt.conn), got.utility)
		})
	}
}

type lifecycleCase struct {
	name string

	target string
	out    string
	err    error

	wantQuery utility.Query
	wantErrs  []error
	wantSub   string
	wantCalls int
}

// LifecycleCases is shared by all five actions, because they differ only in
// the command that is sent.
func lifecycleCases(command string) []lifecycleCase {
	q := func(target string) utility.Query { return utility.Query{Target: target, Command: command} }

	cases := []lifecycleCase{
		// Valid
		{name: "service name", target: "network", wantQuery: q("network"), wantCalls: 1},
		{name: "another service", target: "firewall", wantQuery: q("firewall"), wantCalls: 1},
		{name: "with a dash, a dot and an underscore", target: "my-service_v2.d", wantQuery: q("my-service_v2.d"), wantCalls: 1},
		{name: "output is ignored", target: "network", out: "Starting network...\n", wantQuery: q("network"), wantCalls: 1},
		{name: "target is not checked beyond being blank", target: "a'; reboot #", wantQuery: q("a'; reboot #"), wantCalls: 1},
		{name: "target with a path is not checked here", target: "../network", wantQuery: q("../network"), wantCalls: 1},
		{name: "target with spaces around is not trimmed", target: " network ", wantQuery: q(" network "), wantCalls: 1},

		// Invalid: processing
		{
			name: "processor fails", target: "network", err: errProcessor,
			wantQuery: q("network"), wantErrs: []error{ErrProcessingFailure, errProcessor}, wantCalls: 1,
		},
		{
			name: "processor fails with an output", target: "network", out: "partial", err: errProcessor,
			wantQuery: q("network"), wantErrs: []error{ErrProcessingFailure, errProcessor}, wantCalls: 1,
		},
		{
			name: "processor refuses the target", target: "a/b", err: fmt.Errorf("%w, unusable target", utility.ErrInvalidInput),
			wantQuery: q("a/b"), wantErrs: []error{ErrProcessingFailure, utility.ErrInvalidInput}, wantSub: "unusable target", wantCalls: 1,
		},
		{
			name: "processor has no route", target: "network", err: fmt.Errorf("%w, some parts are missing", utility.ErrWrongQuery),
			wantQuery: q("network"), wantErrs: []error{ErrProcessingFailure, utility.ErrWrongQuery}, wantCalls: 1,
		},
		{
			name: "script fails", target: "network", err: fmt.Errorf("%w: exit status 1", utility.ErrExecutionFailure),
			wantQuery: q("network"), wantErrs: []error{ErrProcessingFailure, utility.ErrExecutionFailure}, wantSub: "exit status 1", wantCalls: 1,
		},
		{
			name: "connection is impossible", target: "network", err: fmt.Errorf("%w: ssh: Connection refused", execution.ErrConnectionImpossible),
			wantQuery: q("network"), wantErrs: []error{ErrProcessingFailure, execution.ErrConnectionImpossible}, wantSub: "Connection refused", wantCalls: 1,
		},
	}

	// Invalid: target
	for _, target := range blankTargets {
		cases = append(cases, lifecycleCase{
			name: fmt.Sprintf("blank target %q", target), target: target,
			wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target",
		})
	}

	return cases
}

func requireLifecycle(t *testing.T, tt lifecycleCase, call func(*InitD, context.Context) error) {
	t.Helper()

	m := &mockProcessor{out: tt.out, err: tt.err}
	i := &InitD{utility: m, target: tt.target}

	ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

	err := safely(func() error { return call(i, ctx) })

	if len(tt.wantErrs) == 0 {
		require.NoError(t, err)
	} else {
		require.Error(t, err)

		requireOnly(t, err, tt.wantErrs...)

		for _, want := range tt.wantErrs {
			require.ErrorIs(t, err, want)
		}

		if tt.wantSub != "" {
			require.Contains(t, err.Error(), tt.wantSub)
		}
	}

	require.Len(t, m.calls, tt.wantCalls)

	if tt.wantCalls == 1 {
		require.Equal(t, tt.wantQuery, m.calls[0].query)
		require.Same(t, ctx, m.calls[0].ctx)
	}
}

func Test_InitD_StartContext_Unit(t *testing.T) {
	for _, tt := range lifecycleCases("start") {
		t.Run(tt.name, func(t *testing.T) {
			requireLifecycle(t, tt, (*InitD).StartContext)
		})
	}
}

func Test_InitD_StopContext_Unit(t *testing.T) {
	for _, tt := range lifecycleCases("stop") {
		t.Run(tt.name, func(t *testing.T) {
			requireLifecycle(t, tt, (*InitD).StopContext)
		})
	}
}

func Test_InitD_RestartContext_Unit(t *testing.T) {
	for _, tt := range lifecycleCases("restart") {
		t.Run(tt.name, func(t *testing.T) {
			requireLifecycle(t, tt, (*InitD).RestartContext)
		})
	}
}

func Test_InitD_EnableContext_Unit(t *testing.T) {
	for _, tt := range lifecycleCases("enable") {
		t.Run(tt.name, func(t *testing.T) {
			requireLifecycle(t, tt, (*InitD).EnableContext)
		})
	}
}

func Test_InitD_DisableContext_Unit(t *testing.T) {
	for _, tt := range lifecycleCases("disable") {
		t.Run(tt.name, func(t *testing.T) {
			requireLifecycle(t, tt, (*InitD).DisableContext)
		})
	}
}

// The five methods share one implementation, so what matters most is that
// each of them sends its own command and nothing else.
func Test_InitD_Commands_Unit(t *testing.T) {
	tests := []struct {
		name string
		call func(*InitD, context.Context) error
		want string
	}{
		{name: "start", call: (*InitD).StartContext, want: "start"},
		{name: "stop", call: (*InitD).StopContext, want: "stop"},
		{name: "restart", call: (*InitD).RestartContext, want: "restart"},
		{name: "enable", call: (*InitD).EnableContext, want: "enable"},
		{name: "disable", call: (*InitD).DisableContext, want: "disable"},
	}

	seen := make(map[string]bool)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockProcessor{}
			i := &InitD{utility: m, target: "network"}

			require.NoError(t, tt.call(i, context.Background()))
			require.Len(t, m.calls, 1)
			require.Equal(t, tt.want, m.calls[0].query.Command)
			require.Equal(t, "network", m.calls[0].query.Target)

			require.False(t, seen[m.calls[0].query.Command], "two methods send the same command")

			seen[m.calls[0].query.Command] = true
		})
	}

	t.Run("calls do not share state", func(t *testing.T) {
		m := &mockProcessor{err: errProcessor}
		i := &InitD{utility: m, target: "network"}

		require.ErrorIs(t, i.StartContext(context.Background()), errProcessor)

		m.err = nil

		require.NoError(t, i.StopContext(context.Background()))
		require.Len(t, m.calls, 2)
		require.Equal(t, "start", m.calls[0].query.Command)
		require.Equal(t, "stop", m.calls[1].query.Command)
	})

	t.Run("blank target is refused before the processor is used", func(t *testing.T) {
		for _, tt := range tests {
			m := &mockProcessor{}
			i := &InitD{utility: m, target: " "}

			err := tt.call(i, context.Background())

			require.ErrorIs(t, err, ErrInvalidInput, tt.name)
			require.Empty(t, m.calls, tt.name)
		}
	})
}

func Test_ConnectionDefault_Close_Unit(t *testing.T) {
	c := NewConnectionDefault()

	require.NoError(t, c.CloseContext(context.Background()))
}

func Test_ConnectionSSH_Close_Unit(t *testing.T) {
	c := NewConnectionSSH("root", "192.168.1.1", 22, "/root/.ssh/id")

	require.NoError(t, c.CloseContext(context.Background()))
}
