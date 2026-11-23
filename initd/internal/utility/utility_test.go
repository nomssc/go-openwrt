package utility

import (
	"context"
	"errors"
	"fmt"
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

		// New only stores what it is given: QueryContext refuses what is not usable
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

type queryCase struct {
	name string

	service string
	command string

	route        []string // The mock answers with ssh and host when it is nil.
	routeEmpty   bool     // The mock answers with no credentials at all.
	prepareEmpty bool

	runOut string
	runErr error

	wantExec     []string // The command followed by its arguments.
	wantOut      string
	wantErrs     []error
	wantSub      string
	wantRunCalls int
}

func Test_Utility_QueryContext_Unit(t *testing.T) {
	tests := []queryCase{
		// Valid: commands
		{
			name: "start", service: "network", command: "start",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "stop", service: "network", command: "stop",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:stop"}, wantRunCalls: 1,
		},
		{
			name: "restart", service: "network", command: "restart",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:restart"}, wantRunCalls: 1,
		},
		{
			name: "enable", service: "network", command: "enable",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:enable"}, wantRunCalls: 1,
		},
		{
			name: "disable", service: "network", command: "disable",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:disable"}, wantRunCalls: 1,
		},
		{
			name: "command is not checked against a list", service: "network", command: "reload",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:reload"}, wantRunCalls: 1,
		},
		{
			name: "command with digits and an underscore", service: "network", command: "Re_load2",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:Re_load2"}, wantRunCalls: 1,
		},

		// Valid: services
		{
			name: "service with a dash", service: "my-service", command: "start",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/my-service", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "service with a dot", service: "dnsmasq.main", command: "start",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/dnsmasq.main", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "service with a dash, a dot and an underscore", service: "my-service_v2.d", command: "start",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/my-service_v2.d", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "service with a digit first", service: "6relayd", command: "start",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/6relayd", "P:start"}, wantRunCalls: 1,
		},

		// Valid: only blank values are refused
		{
			name: "service with spaces is passed on", service: "my service", command: "start",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/my service", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "service with a slash is passed on", service: "../network", command: "start",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/../network", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "command with spaces is passed on", service: "network", command: "a b",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:a b"}, wantRunCalls: 1,
		},
		{
			name: "service with a command is passed on", service: "a'; reboot #", command: "start",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/a'; reboot #", "P:start"}, wantRunCalls: 1,
		},

		// Valid: route
		{
			name: "route of one part", service: "network", command: "start", route: []string{"ssh"},
			wantExec: []string{"ssh", "P:/etc/init.d/network", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "route of many parts", service: "network", command: "start", route: []string{"ssh", "-i", "key", "root@host"},
			wantExec: []string{"ssh", "-i", "key", "root@host", "P:/etc/init.d/network", "P:start"}, wantRunCalls: 1,
		},
		{
			name: "empty route runs the script itself", service: "network", command: "start", routeEmpty: true,
			wantExec: []string{"P:/etc/init.d/network", "P:start"}, wantRunCalls: 1,
		},

		// Valid: output
		{
			name: "output is ignored", service: "network", command: "start", runOut: "  started\n\n",
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:start"}, wantOut: "", wantRunCalls: 1,
		},

		// Invalid: service
		{name: "empty service", service: "", command: "start", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable service"},
		{name: "single space service", service: " ", command: "start", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable service"},
		{name: "whitespace service", service: " \t\n", command: "start", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable service"},

		// Invalid: command
		{name: "empty command", service: "network", command: "", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},
		{name: "single space command", service: "network", command: " ", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},
		{name: "whitespace command", service: "network", command: " \t\n", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},
		{name: "service is checked before the command", service: "", command: "", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable service"},

		// Invalid: query
		{
			name: "route of one part and a lost remote", service: "network", command: "start", route: []string{"ssh"},
			prepareEmpty: true, wantErrs: []error{ErrWrongQuery}, wantSub: "some parts are missing",
		},
		{
			name: "empty route and a lost remote", service: "network", command: "start", routeEmpty: true,
			prepareEmpty: true, wantErrs: []error{ErrWrongQuery}, wantSub: "some parts are missing",
		},

		// Invalid: execution
		{
			name: "execution refuses the input", service: "network", command: "start",
			runErr:   fmt.Errorf("%w, unusable command", execution.ErrInvalidInput),
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:start"},
			wantErrs: []error{execution.ErrInvalidInput}, wantRunCalls: 1,
		},
		{
			name: "connection is impossible", service: "network", command: "start",
			runErr:   fmt.Errorf("%w: ssh: Connection refused", execution.ErrConnectionImpossible),
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:start"},
			wantErrs: []error{execution.ErrConnectionImpossible}, wantSub: "Connection refused", wantRunCalls: 1,
		},
		{
			name: "script fails", service: "network", command: "start",
			runErr:   errors.New("exit status 1"),
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:start"},
			wantErrs: []error{ErrExecutionFailure}, wantSub: "exit status 1", wantRunCalls: 1,
		},
		{
			name: "text of uci is not mapped", service: "network", command: "start",
			runErr:   errors.New("uci: Entry not found"),
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:start"},
			wantErrs: []error{ErrExecutionFailure}, wantRunCalls: 1,
		},
		{
			name: "error without a message", service: "network", command: "start",
			runErr:   errors.New(""),
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:start"},
			wantErrs: []error{ErrExecutionFailure}, wantRunCalls: 1,
		},
		{
			name: "output is dropped when the script fails", service: "network", command: "start",
			runOut: "partial", runErr: errors.New("exit status 1"),
			wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:start"},
			wantErrs: []error{ErrExecutionFailure}, wantOut: "", wantRunCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &mockConnector{route: tt.route, prepareEmpty: tt.prepareEmpty}

			if c.route == nil && !tt.routeEmpty {
				c.route = []string{"ssh", "host"}
			}
			if tt.routeEmpty {
				c.route = []string{}
			}

			e := &mockExecutor{out: tt.runOut, err: tt.runErr}
			u := &Utility{binary: "/etc/init.d", connection: c, execution: e}

			ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

			got, err := safely(func() (string, error) { return "", u.QueryContext(ctx, tt.service, tt.command) })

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

				require.Equal(t, tt.wantExec, append([]string{first.command}, first.arguments...))
				require.Same(t, ctx, first.ctx)
			}
		})
	}
}

func Test_Utility_QueryContext_Binary_Unit(t *testing.T) {
	tests := []struct {
		name   string
		binary string

		wantExec []string
	}{
		// Valid
		{name: "usual directory", binary: "/etc/init.d", wantExec: []string{"ssh", "host", "P:/etc/init.d/network", "P:start"}},
		{name: "another directory", binary: "/tmp/rc.d", wantExec: []string{"ssh", "host", "P:/tmp/rc.d/network", "P:start"}},
		{name: "relative directory", binary: "init.d", wantExec: []string{"ssh", "host", "P:init.d/network", "P:start"}},

		// The binary is only set by New; the method passes it on as it is
		{name: "empty is passed on", binary: "", wantExec: []string{"ssh", "host", "P:/network", "P:start"}},
		{name: "space is passed on", binary: " ", wantExec: []string{"ssh", "host", "P: /network", "P:start"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &mockConnector{route: []string{"ssh", "host"}}
			e := &mockExecutor{}
			u := &Utility{binary: tt.binary, connection: c, execution: e}

			require.NoError(t, u.QueryContext(context.Background(), "network", "start"))

			require.Len(t, e.calls, 1)
			require.Equal(t, tt.wantExec, append([]string{e.calls[0].command}, e.calls[0].arguments...))
		})
	}
}

func Test_Utility_QueryContext_Connection_Unit(t *testing.T) {
	t.Run("connection is not used when the query is refused", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}}
		e := &mockExecutor{}
		u := &Utility{binary: "/etc/init.d", connection: c, execution: e}

		for _, query := range []struct{ service, command string }{
			{service: "network", command: ""},
			{service: "", command: "start"},
			{service: "", command: ""},
			{service: " \t\n", command: " \t\n"},
		} {
			err := u.QueryContext(context.Background(), query.service, query.command)

			require.ErrorIs(t, err, ErrInvalidInput, "%+v", query)
		}

		require.Zero(t, c.routeCalls)
		require.Empty(t, c.prepareCalls)
		require.Empty(t, e.calls)
	})

	t.Run("route and remote are asked for once", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}}
		u := &Utility{binary: "/etc/init.d", connection: c, execution: &mockExecutor{}}

		require.NoError(t, u.QueryContext(context.Background(), "network", "start"))

		require.Equal(t, 1, c.routeCalls)
		require.Equal(t, [][]string{{"/etc/init.d/network", "start"}}, c.prepareCalls)
	})

	t.Run("calls do not share state", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}}
		e := &mockExecutor{err: errors.New("exit status 1")}
		u := &Utility{binary: "/etc/init.d", connection: c, execution: e}

		err := u.QueryContext(context.Background(), "network", "start")
		require.ErrorIs(t, err, ErrExecutionFailure)

		e.err = nil

		require.NoError(t, u.QueryContext(context.Background(), "firewall", "stop"))
		require.Equal(t, []string{"host", "P:/etc/init.d/firewall", "P:stop"}, e.calls[1].arguments)
	})

	t.Run("route of the connection is not changed", func(t *testing.T) {
		route := make([]string, 2, 8)
		route[0], route[1] = "ssh", "host"

		c := &mockConnector{route: route}
		u := &Utility{binary: "/etc/init.d", connection: c, execution: &mockExecutor{}}

		require.NoError(t, u.QueryContext(context.Background(), "network", "start"))

		require.Equal(t, []string{"ssh", "host"}, route)
		require.Equal(t, make([]string, 6), route[2:8], "the spare room of the route must stay untouched")
	})
}

// The real connections quote the query in their own way, so what reaches the
// executor is checked with each of them.
func Test_Utility_QueryContext_Real_Unit(t *testing.T) {
	ssh := connection.NewConnectionSSH("root", "192.168.1.1", 22, "/root/.ssh/id")
	route := ssh.Route()

	t.Run("ssh quotes every part of the remote", func(t *testing.T) {
		e := &mockExecutor{}
		u := &Utility{binary: "/etc/init.d", connection: ssh, execution: e}

		err := u.QueryContext(context.Background(), "my-service_v2.d", "restart")

		require.NoError(t, err)
		require.Len(t, e.calls, 1)
		require.Equal(t, "ssh", e.calls[0].command)
		require.Equal(t, append(append([]string(nil), route[1:]...), "'/etc/init.d/my-service_v2.d'", "'restart'"), e.calls[0].arguments)
	})

	t.Run("default connection runs the script itself", func(t *testing.T) {
		e := &mockExecutor{}
		u := &Utility{binary: "/etc/init.d", connection: connection.NewConnectionDefault(), execution: e}

		err := u.QueryContext(context.Background(), "network", "start")

		require.NoError(t, err)
		require.Len(t, e.calls, 1)
		require.Equal(t, "/etc/init.d/network", e.calls[0].command)
		require.Equal(t, []string{"start"}, e.calls[0].arguments)
	})

	t.Run("ssh connection that is not complete is not refused here", func(t *testing.T) {
		c := connection.NewConnectionSSH("", "192.168.1.1", 0, "")
		wantRoute := c.Route()

		e := &mockExecutor{}
		u := &Utility{binary: "/etc/init.d", connection: c, execution: e}

		err := u.QueryContext(context.Background(), "network", "start")

		require.NoError(t, err)
		require.Len(t, e.calls, 1)
		require.Equal(t, wantRoute[0], e.calls[0].command)
		require.Equal(t,
			append(append([]string(nil), wantRoute[1:]...), "'/etc/init.d/network'", "'start'"),
			e.calls[0].arguments,
		)
	})

	t.Run("an unsafe service is passed on", func(t *testing.T) {
		e := &mockExecutor{}
		u := &Utility{binary: "/etc/init.d", connection: ssh, execution: e}

		err := u.QueryContext(context.Background(), "a'; reboot #", "start")

		require.NoError(t, err)
		require.Len(t, e.calls, 1)
	})
}
