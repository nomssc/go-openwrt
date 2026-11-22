package utility

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nomssc/go-openwrt/tools/connection"
	"github.com/nomssc/go-openwrt/tools/execution"
)

type ctxKey struct{}

type runCall struct {
	ctx       context.Context
	command   string
	arguments []string
}

// MockExecutor records every call and answers with the configured result.
type mockExecutor struct {
	out   string
	err   error
	calls []runCall
}

func (m *mockExecutor) RunContext(ctx context.Context, command string, arguments ...string) (string, error) {
	m.calls = append(m.calls, runCall{ctx: ctx, command: command, arguments: append([]string(nil), arguments...)})

	return m.out, m.err
}

// MockConnector marks what it touches, so that a test can see which part of
// the query went through which method: PrepareRemote puts "P:" in front of
// each argument.
type mockConnector struct {
	route        []string
	prepareEmpty bool

	routeCalls   int
	prepareCalls [][]string
}

func (m *mockConnector) Close() error {
	return nil
}

func (m *mockConnector) Route() []string {
	m.routeCalls++

	return m.route
}

func (m *mockConnector) PrepareRemote(arguments []string) []string {
	m.prepareCalls = append(m.prepareCalls, append([]string(nil), arguments...))

	if m.prepareEmpty {
		return nil
	}

	remote := make([]string, len(arguments))
	for i, argument := range arguments {
		remote[i] = "P:" + argument
	}

	return remote
}

// Sentinels are all the errors that the package can answer with. A case names
// the ones it expects, and every other one must be absent.
var sentinels = []error{
	ErrInvalidInput,
	ErrWrongQuery,
	ErrExecutionFailure,
	execution.ErrInvalidInput,
	execution.ErrConnectionImpossible,
}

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
func safely(f func() (string, error)) (out string, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panicked: %v", p)
		}
	}()

	return f()
}

func Test_New_Unit(t *testing.T) {
	c := &mockConnector{}

	tests := []struct {
		name       string
		connection Connector
	}{
		// Valid
		{name: "usual values", connection: c},

		// New only stores what it is given: ProcessContext refuses what is not usable
		{name: "nil connection is not checked", connection: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *Utility

			require.NotPanics(t, func() { got = New(tt.connection) })

			require.NotNil(t, got)
			require.Equal(t, tt.connection, got.connection)
			require.Equal(t, "/etc/init.d", got.binary)
			require.NotNil(t, got.execution)
		})
	}
}

type processCase struct {
	name string

	query Query

	route        []string // The mock answers with ssh and host when it is not set.
	noRoute      bool
	prepareEmpty bool

	runOut string
	runErr error

	wantCommand   string   // The first part of the route when it is not set.
	wantArguments []string // Everything after the command.
	wantOut       string
	wantErrs      []error
	wantSub       string
	wantRunCalls  int
}

func processCases() []processCase {
	var (
		errUnknown = errors.New("something else")

		invalidCommands = []string{
			"", " ", "   ", "\t", "\n", " \t\n",
			"a b", " start", "start ", "start\n", "st-art", "st.art", "st/art", "start;reboot", "start'", "start; reboot #",
			"$(reboot)", "`reboot`", "a&b", "a|b", "*", "-h", "--help", "żółw",
		}

		invalidTargets = []string{
			"", " ", "   ", "\t", "\n", " \t\n",
			"a/b", "/etc/init.d/network", "../network", "..", ".", ".hidden", "-network", "--help",
			"my service", " network", "network ", "network\n", "a\nb", "a;b", "a'b", "a'; reboot #", `a"b`,
			"$(reboot)", "`reboot`", "a&b", "a|b", "*", "żółw",
		}
	)

	cases := []processCase{
		// Valid: commands
		{
			name: "start", query: Query{Target: "network", Command: "start"},
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "stop", query: Query{Target: "network", Command: "stop"},
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:stop"}, wantRunCalls: 1,
		},
		{
			name: "restart", query: Query{Target: "network", Command: "restart"},
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:restart"}, wantRunCalls: 1,
		},
		{
			name: "enable", query: Query{Target: "network", Command: "enable"},
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:enable"}, wantRunCalls: 1,
		},
		{
			name: "disable", query: Query{Target: "network", Command: "disable"},
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:disable"}, wantRunCalls: 1,
		},
		{
			name: "command is not checked against a list", query: Query{Target: "network", Command: "reload"},
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:reload"}, wantRunCalls: 1,
		},
		{
			name: "command with digits and an underscore", query: Query{Target: "network", Command: "Re_load2"},
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:Re_load2"}, wantRunCalls: 1,
		},

		// Valid: targets
		{
			name: "target with a dash", query: Query{Target: "my-service", Command: "start"},
			wantArguments: []string{"host", "P:/etc/init.d/my-service", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "target with a dot", query: Query{Target: "dnsmasq.main", Command: "start"},
			wantArguments: []string{"host", "P:/etc/init.d/dnsmasq.main", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "target with a dash, a dot and an underscore", query: Query{Target: "my-service_v2.d", Command: "start"},
			wantArguments: []string{"host", "P:/etc/init.d/my-service_v2.d", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "target with a digit first", query: Query{Target: "6relayd", Command: "start"},
			wantArguments: []string{"host", "P:/etc/init.d/6relayd", "P:start"}, wantRunCalls: 1,
		},

		// Valid: route
		{
			name: "route of one part", query: Query{Target: "network", Command: "start"}, route: []string{"ssh"},
			wantArguments: []string{"P:/etc/init.d/network", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "route of many parts", query: Query{Target: "network", Command: "start"}, route: []string{"ssh", "-i", "key", "root@host"},
			wantArguments: []string{"-i", "key", "root@host", "P:/etc/init.d/network", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "empty route runs the script itself", query: Query{Target: "network", Command: "start"}, route: []string{},
			wantCommand: "P:/etc/init.d/network", wantArguments: []string{"P:start"}, wantRunCalls: 1,
		},

		// Valid: output
		{
			name: "output is returned as it is", query: Query{Target: "network", Command: "start"}, runOut: "  started\n\n",
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:start"}, wantOut: "  started\n\n", wantRunCalls: 1,
		},
		{
			name: "no output", query: Query{Target: "network", Command: "start"}, runOut: "",
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:start"}, wantOut: "", wantRunCalls: 1,
		},

		// Invalid: query
		{name: "no route", query: Query{Target: "network", Command: "start"}, noRoute: true, wantErrs: []error{ErrWrongQuery}, wantSub: "some parts are missing"},
		{name: "remote that is lost", query: Query{Target: "network", Command: "start"}, route: []string{"ssh"}, prepareEmpty: true, wantErrs: []error{ErrWrongQuery}, wantSub: "some parts are missing"},
		{name: "empty route and a remote that is lost", query: Query{Target: "network", Command: "start"}, route: []string{}, prepareEmpty: true, wantErrs: []error{ErrWrongQuery}},

		// Invalid: execution, errors of the execution
		{
			name: "execution refuses the input", query: Query{Target: "network", Command: "start"},
			runErr:        fmt.Errorf("%w, unusable command", execution.ErrInvalidInput),
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:start"}, wantErrs: []error{execution.ErrInvalidInput}, wantRunCalls: 1,
		},
		{
			name: "connection is impossible", query: Query{Target: "network", Command: "start"},
			runErr:        fmt.Errorf("%w: ssh: Connection refused", execution.ErrConnectionImpossible),
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:start"}, wantErrs: []error{execution.ErrConnectionImpossible}, wantSub: "Connection refused", wantRunCalls: 1,
		},

		// Invalid: execution, anything else
		{
			name: "script fails", query: Query{Target: "network", Command: "start"},
			runErr:        errUnknown,
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:start"}, wantErrs: []error{ErrExecutionFailure, errUnknown}, wantSub: "something else", wantRunCalls: 1,
		},
		{
			name: "text of uci is not mapped", query: Query{Target: "network", Command: "start"},
			runErr:        errors.New("uci: Entry not found"),
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:start"}, wantErrs: []error{ErrExecutionFailure}, wantRunCalls: 1,
		},
		{
			name: "error without a message", query: Query{Target: "network", Command: "start"},
			runErr:        errors.New(""),
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:start"}, wantErrs: []error{ErrExecutionFailure}, wantRunCalls: 1,
		},
		{
			name: "output is dropped when the script fails", query: Query{Target: "network", Command: "start"},
			runOut: "partial", runErr: errUnknown,
			wantArguments: []string{"host", "P:/etc/init.d/network", "P:start"}, wantErrs: []error{ErrExecutionFailure, errUnknown}, wantRunCalls: 1,
		},
	}

	// Invalid: command
	for _, command := range invalidCommands {
		cases = append(cases, processCase{
			name: fmt.Sprintf("invalid command %q", command), query: Query{Target: "network", Command: command},
			wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command",
		})
	}

	// Invalid: target
	for _, target := range invalidTargets {
		cases = append(cases, processCase{
			name: fmt.Sprintf("invalid target %q", target), query: Query{Target: target, Command: "start"},
			wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target",
		})
	}

	return cases
}

func Test_Utility_ProcessContext_Unit(t *testing.T) {
	for _, tt := range processCases() {
		t.Run(tt.name, func(t *testing.T) {
			c := &mockConnector{route: tt.route, prepareEmpty: tt.prepareEmpty}
			if c.route == nil && !tt.noRoute {
				c.route = []string{"ssh", "host"}
			}

			e := &mockExecutor{out: tt.runOut, err: tt.runErr}
			u := &Utility{binary: "/etc/init.d", connection: c, execution: e}

			ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

			got, err := safely(func() (string, error) { return u.ProcessContext(ctx, tt.query) })

			if len(tt.wantErrs) == 0 {
				require.NoError(t, err)
				require.Equal(t, tt.wantOut, got)
			} else {
				require.Error(t, err)
				require.Equal(t, "", got)

				requireOnly(t, err, tt.wantErrs...)

				for _, want := range tt.wantErrs {
					require.ErrorIs(t, err, want)
				}

				if tt.wantSub != "" {
					require.Contains(t, err.Error(), tt.wantSub)
				}
			}

			require.Len(t, e.calls, tt.wantRunCalls)

			if tt.wantRunCalls == 1 {
				first := e.calls[0]

				wantCommand := tt.wantCommand
				if wantCommand == "" {
					wantCommand = c.route[0]
				}

				require.Equal(t, wantCommand, first.command)
				require.Equal(t, tt.wantArguments, first.arguments)
				require.Same(t, ctx, first.ctx)
			}
		})
	}
}

func Test_Utility_ProcessContext_Binary_Unit(t *testing.T) {
	tests := []struct {
		name   string
		binary string

		wantArguments []string
		wantErrs      []error
	}{
		// Valid
		{name: "usual directory", binary: "/etc/init.d", wantArguments: []string{"host", "P:/etc/init.d/network", "P:start"}},
		{name: "another directory", binary: "/tmp/rc.d", wantArguments: []string{"host", "P:/tmp/rc.d/network", "P:start"}},
		{name: "relative directory", binary: "init.d", wantArguments: []string{"host", "P:init.d/network", "P:start"}},

		// Invalid
		{name: "empty", binary: "", wantErrs: []error{ErrInvalidInput}},
		{name: "single space", binary: " ", wantErrs: []error{ErrInvalidInput}},
		{name: "whitespace", binary: " \t\n", wantErrs: []error{ErrInvalidInput}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &mockConnector{route: []string{"ssh", "host"}}
			e := &mockExecutor{}
			u := &Utility{binary: tt.binary, connection: c, execution: e}

			_, err := safely(func() (string, error) {
				return u.ProcessContext(context.Background(), Query{Target: "network", Command: "start"})
			})

			if len(tt.wantErrs) == 0 {
				require.NoError(t, err)
				require.Len(t, e.calls, 1)
				require.Equal(t, tt.wantArguments, e.calls[0].arguments)

				return
			}

			require.Error(t, err)
			requireOnly(t, err, tt.wantErrs...)
			require.Contains(t, err.Error(), "unusable binary")
			require.Empty(t, e.calls)
		})
	}

	t.Run("binary is checked before the command", func(t *testing.T) {
		u := &Utility{binary: "", connection: &mockConnector{}, execution: &mockExecutor{}}

		_, err := u.ProcessContext(context.Background(), Query{Target: "", Command: ""})

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable binary")
	})

	t.Run("command is checked before the target", func(t *testing.T) {
		u := &Utility{binary: "/etc/init.d", connection: &mockConnector{}, execution: &mockExecutor{}}

		_, err := u.ProcessContext(context.Background(), Query{Target: "", Command: ""})

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable command")
	})
}

func Test_Utility_ProcessContext_Connection_Unit(t *testing.T) {
	t.Run("connection is not used when the query is refused", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}}
		e := &mockExecutor{}
		u := &Utility{binary: "/etc/init.d", connection: c, execution: e}

		for _, q := range []Query{
			{Target: "network", Command: ""},
			{Target: "", Command: "start"},
			{Target: "a/b", Command: "start"},
			{Target: "network", Command: "a b"},
		} {
			_, err := u.ProcessContext(context.Background(), q)

			require.ErrorIs(t, err, ErrInvalidInput, "%+v", q)
		}

		require.Zero(t, c.routeCalls)
		require.Empty(t, c.prepareCalls)
		require.Empty(t, e.calls)
	})

	t.Run("route and remote are asked for once", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}}
		u := &Utility{binary: "/etc/init.d", connection: c, execution: &mockExecutor{}}

		_, err := u.ProcessContext(context.Background(), Query{Target: "network", Command: "start"})

		require.NoError(t, err)
		require.Equal(t, 1, c.routeCalls)
		require.Equal(t, [][]string{{"/etc/init.d/network", "start"}}, c.prepareCalls)
	})

	t.Run("remote is not prepared without a route", func(t *testing.T) {
		c := &mockConnector{}
		e := &mockExecutor{}
		u := &Utility{binary: "/etc/init.d", connection: c, execution: e}

		_, err := u.ProcessContext(context.Background(), Query{Target: "network", Command: "start"})

		require.ErrorIs(t, err, ErrWrongQuery)
		require.Equal(t, 1, c.routeCalls)
		require.Empty(t, e.calls)
	})

	t.Run("calls do not share state", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}}
		e := &mockExecutor{err: errors.New("exit status 1")}
		u := &Utility{binary: "/etc/init.d", connection: c, execution: e}

		_, err := u.ProcessContext(context.Background(), Query{Target: "network", Command: "start"})
		require.ErrorIs(t, err, ErrExecutionFailure)

		e.err = nil
		e.out = "ok"

		got, err := u.ProcessContext(context.Background(), Query{Target: "firewall", Command: "stop"})

		require.NoError(t, err)
		require.Equal(t, "ok", got)
		require.Equal(t, []string{"host", "P:/etc/init.d/firewall", "P:stop"}, e.calls[1].arguments)
	})

	t.Run("route of the connection is not changed", func(t *testing.T) {
		route := make([]string, 2, 8)
		route[0], route[1] = "ssh", "host"

		c := &mockConnector{route: route}
		u := &Utility{binary: "/etc/init.d", connection: c, execution: &mockExecutor{}}

		_, err := u.ProcessContext(context.Background(), Query{Target: "network", Command: "start"})

		require.NoError(t, err)
		require.Equal(t, []string{"ssh", "host"}, route)
		require.Equal(t, make([]string, 6), route[2:8], "the spare room of the route must stay untouched")
	})
}

// The real connections quote the query in their own way, so what reaches the
// executor is checked with each of them.
func Test_Utility_ProcessContext_Real_Unit(t *testing.T) {
	ssh := connection.NewConnectionSSH("root", "192.168.1.1", 22, "/root/.ssh/id")
	route := ssh.Route()

	t.Run("ssh quotes every part of the remote", func(t *testing.T) {
		e := &mockExecutor{}
		u := &Utility{binary: "/etc/init.d", connection: ssh, execution: e}

		_, err := u.ProcessContext(context.Background(), Query{Target: "my-service_v2.d", Command: "restart"})

		require.NoError(t, err)
		require.Len(t, e.calls, 1)
		require.Equal(t, "ssh", e.calls[0].command)
		require.Equal(t, append(append([]string(nil), route[1:]...), "'/etc/init.d/my-service_v2.d'", "'restart'"), e.calls[0].arguments)
	})

	t.Run("default connection runs the script itself", func(t *testing.T) {
		e := &mockExecutor{}
		u := &Utility{binary: "/etc/init.d", connection: connection.NewConnectionDefault(), execution: e}

		_, err := u.ProcessContext(context.Background(), Query{Target: "network", Command: "start"})

		require.NoError(t, err)
		require.Len(t, e.calls, 1)
		require.Equal(t, "/etc/init.d/network", e.calls[0].command)
		require.Equal(t, []string{"start"}, e.calls[0].arguments)
	})

	t.Run("ssh connection that is not complete", func(t *testing.T) {
		for _, c := range []*connection.ConnectionSSH{
			connection.NewConnectionSSH("", "192.168.1.1", 22, "/root/.ssh/id"),
			connection.NewConnectionSSH("root", "", 22, "/root/.ssh/id"),
			connection.NewConnectionSSH("root", "192.168.1.1", 0, "/root/.ssh/id"),
			connection.NewConnectionSSH("root", "192.168.1.1", 22, ""),
		} {
			e := &mockExecutor{}
			u := &Utility{binary: "/etc/init.d", connection: c, execution: e}

			_, err := u.ProcessContext(context.Background(), Query{Target: "network", Command: "start"})

			require.ErrorIs(t, err, ErrWrongQuery)
			require.Empty(t, e.calls)
		}
	})

	t.Run("a target that is refused never reaches the connection", func(t *testing.T) {
		e := &mockExecutor{}
		u := &Utility{binary: "/etc/init.d", connection: ssh, execution: e}

		_, err := u.ProcessContext(context.Background(), Query{Target: "a'; reboot #", Command: "start"})

		require.ErrorIs(t, err, ErrInvalidInput)
		require.False(t, strings.Contains(fmt.Sprint(e.calls), "reboot"))
		require.Empty(t, e.calls)
	})
}
