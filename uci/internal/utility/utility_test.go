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

// MockConnector marks everything it touches, so that a test can see which part
// of the query went through which method: PrepareRemote puts "P:" in front of
// each argument and ClearSymbols wraps a value in "C(" and ")". As the real
// connections do, ClearSymbols returns an empty string for a blank value.
type mockConnector struct {
	route     []string
	delimiter string

	clearEmpty   bool
	prepareEmpty bool

	routeCalls   int
	delimitCalls int
	clearCalls   []string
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

func (m *mockConnector) ClearSymbols(value string) string {
	m.clearCalls = append(m.clearCalls, value)

	if m.clearEmpty || strings.TrimSpace(value) == "" {
		return ""
	}

	return "C(" + value + ")"
}

func (m *mockConnector) Delimit() string {
	m.delimitCalls++

	return m.delimiter
}

// Sentinels are all the errors that the package can answer with. A case names
// the ones it expects, and every other one must be absent.
var sentinels = []error{
	ErrInvalidInput,
	ErrWrongQuery,
	ErrRejectedOperation,
	ErrMalformedFile,
	ErrDuplicateRecord,
	ErrNotExistingRecord,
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
func safely[T any](f func() (T, error)) (out T, err error) {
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

		// New only stores what it is given: the methods refuse what is not usable
		{name: "nil connection is not checked", connection: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *Utility

			require.NotPanics(t, func() { got = New(tt.connection) })

			require.NotNil(t, got)
			require.Equal(t, tt.connection, got.connection)
			require.Equal(t, "uci", got.binary)
			require.NotNil(t, got.execution)
		})
	}
}

// execCase holds what a method has to hand to the executor, or the error that
// it has to answer with instead. Every assertion is about the whole command,
// because the split between the command and its arguments matters too.
type execCase struct {
	name string

	command string
	path    []string
	value   string
	delimit bool

	route       []string // The mock answers with ssh and host when it is nil.
	routeEmpty  bool     // The mock answers with no credentials at all.
	delimiter   string   // The mock answers with D when it is not set.
	noDelimiter bool

	clearEmpty   bool
	prepareEmpty bool

	runOut string
	runErr error

	wantExec     []string // The command followed by its arguments.
	wantOut      string
	wantErrs     []error
	wantSub      string
	wantRunCalls int
}

// requireExec runs one case and checks both the answer and what reached the
// executor.
func requireExec(t *testing.T, tt execCase, call func(*Utility, context.Context) (string, error)) {
	t.Helper()

	c := &mockConnector{
		route:        tt.route,
		delimiter:    tt.delimiter,
		clearEmpty:   tt.clearEmpty,
		prepareEmpty: tt.prepareEmpty,
	}

	if c.route == nil && !tt.routeEmpty {
		c.route = []string{"ssh", "host"}
	}
	if tt.routeEmpty {
		c.route = []string{}
	}
	if c.delimiter == "" && !tt.noDelimiter {
		c.delimiter = "D"
	}

	e := &mockExecutor{out: tt.runOut, err: tt.runErr}
	u := &Utility{binary: "uci", connection: c, execution: e}

	ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

	got, err := safely(func() (string, error) { return call(u, ctx) })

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
}

func Test_Utility_ManageContext_Unit(t *testing.T) {
	tests := []execCase{
		// Valid
		{
			name: "config", command: "commit", path: []string{"network"},
			wantExec: []string{"ssh", "host", "P:uci", "P:commit", "P:network"}, wantRunCalls: 1,
		},
		{
			name: "config and section", command: "commit", path: []string{"network", "lan"},
			wantExec: []string{"ssh", "host", "P:uci", "P:commit", "P:network.lan"}, wantRunCalls: 1,
		},
		{
			name: "config, section and option", command: "commit", path: []string{"network", "lan", "proto"},
			wantExec: []string{"ssh", "host", "P:uci", "P:commit", "P:network.lan.proto"}, wantRunCalls: 1,
		},
		{
			name: "anonymous section", command: "revert", path: []string{"firewall", "@rule[0]", "name"},
			wantExec: []string{"ssh", "host", "P:uci", "P:revert", "P:firewall.@rule[0].name"}, wantRunCalls: 1,
		},
		{
			name: "command is not checked against a list", command: "reboot", path: []string{"network"},
			wantExec: []string{"ssh", "host", "P:uci", "P:reboot", "P:network"}, wantRunCalls: 1,
		},
		{
			name: "route of one part", command: "commit", path: []string{"network"}, route: []string{"ssh"},
			wantExec: []string{"ssh", "P:uci", "P:commit", "P:network"}, wantRunCalls: 1,
		},
		{
			name: "empty route runs the binary itself", command: "commit", path: []string{"network"}, routeEmpty: true,
			wantExec: []string{"P:uci", "P:commit", "P:network"}, wantRunCalls: 1,
		},
		{
			name: "output is ignored", command: "commit", path: []string{"network"}, runOut: "  something\n",
			wantExec: []string{"ssh", "host", "P:uci", "P:commit", "P:network"}, wantOut: "", wantRunCalls: 1,
		},

		// Invalid: command
		{name: "empty command", command: "", path: []string{"network"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},
		{name: "single space command", command: " ", path: []string{"network"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},
		{name: "whitespace command", command: " \t\n", path: []string{"network"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},

		// Invalid: path
		{name: "nil path", command: "commit", path: nil, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty path", command: "commit", path: []string{}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "four parts", command: "commit", path: []string{"network", "lan", "proto", "extra"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty config", command: "commit", path: []string{""}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty section", command: "commit", path: []string{"network", ""}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty option", command: "commit", path: []string{"network", "lan", ""}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "dash in the config", command: "commit", path: []string{"net-work"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "space in the section", command: "commit", path: []string{"network", "la n"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "dash in the section", command: "commit", path: []string{"network", "la-n"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "quote in a key", command: "commit", path: []string{"network'; reboot #"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "dot in a key", command: "commit", path: []string{"network.lan"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "broken anonymous section", command: "commit", path: []string{"firewall", "@rule[x]"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "command is checked before the path", command: "", path: nil, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},

		// Invalid: query
		{
			name: "route of one part and a lost remote", command: "commit", path: []string{"network"}, route: []string{"ssh"},
			prepareEmpty: true, wantErrs: []error{ErrWrongQuery}, wantSub: "some parts are missing",
		},
		{
			name: "empty route and a lost remote", command: "commit", path: []string{"network"}, routeEmpty: true,
			prepareEmpty: true, wantErrs: []error{ErrWrongQuery}, wantSub: "some parts are missing",
		},

		// Invalid: execution
		{
			name: "execution refuses the input", command: "commit", path: []string{"network"},
			runErr:   fmt.Errorf("%w, unusable command", execution.ErrInvalidInput),
			wantExec: []string{"ssh", "host", "P:uci", "P:commit", "P:network"},
			wantErrs: []error{execution.ErrInvalidInput}, wantRunCalls: 1,
		},
		{
			name: "connection is impossible", command: "commit", path: []string{"network"},
			runErr:   fmt.Errorf("%w: ssh: Connection refused", execution.ErrConnectionImpossible),
			wantExec: []string{"ssh", "host", "P:uci", "P:commit", "P:network"},
			wantErrs: []error{execution.ErrConnectionImpossible}, wantSub: "Connection refused", wantRunCalls: 1,
		},
		{
			name: "entry not found", command: "commit", path: []string{"network"},
			runErr:   errors.New("uci: Entry not found"),
			wantExec: []string{"ssh", "host", "P:uci", "P:commit", "P:network"},
			wantErrs: []error{ErrNotExistingRecord}, wantRunCalls: 1,
		},
		{
			name: "i/o error", command: "commit", path: []string{"network"},
			runErr:   errors.New("uci: I/O error"),
			wantExec: []string{"ssh", "host", "P:uci", "P:commit", "P:network"},
			wantErrs: []error{ErrRejectedOperation}, wantRunCalls: 1,
		},
		{
			name: "unknown error", command: "commit", path: []string{"network"},
			runErr:   errors.New("something else"),
			wantExec: []string{"ssh", "host", "P:uci", "P:commit", "P:network"},
			wantErrs: []error{ErrExecutionFailure}, wantSub: "something else", wantRunCalls: 1,
		},
		{
			name: "output is dropped when the execution fails", command: "commit", path: []string{"network"},
			runOut: "partial", runErr: errors.New("uci: Entry not found"),
			wantExec: []string{"ssh", "host", "P:uci", "P:commit", "P:network"},
			wantErrs: []error{ErrNotExistingRecord}, wantOut: "", wantRunCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireExec(t, tt, func(u *Utility, ctx context.Context) (string, error) {
				return "", u.ManageContext(ctx, tt.command, tt.path)
			})
		})
	}

	t.Run("path of the caller is not changed", func(t *testing.T) {
		path := make([]string, 2, 4)
		path[0], path[1] = "network", "lan"

		c := &mockConnector{route: []string{"ssh", "host"}}
		u := &Utility{binary: "uci", connection: c, execution: &mockExecutor{}}

		require.NoError(t, u.ManageContext(context.Background(), "commit", path))

		require.Equal(t, []string{"network", "lan", "", ""}, path[:4])
		require.Equal(t, [][]string{{"uci", "commit", "network.lan"}}, c.prepareCalls)
	})
}

// createCase is separate, because CreateContext takes the type of the new
// section as a string and not as a path.
type createCase struct {
	name string

	path string
	tt   string

	route        []string
	routeEmpty   bool
	prepareEmpty bool

	runOut string
	runErr error

	wantExec     []string
	wantOut      string
	wantErrs     []error
	wantSub      string
	wantRunCalls int
}

func Test_Utility_CreateContext_Unit(t *testing.T) {
	tests := []createCase{
		// Valid
		{
			name: "usual values", path: "network", tt: "interface", runOut: "cfg01e63b\n",
			wantExec: []string{"ssh", "host", "P:uci", "P:add", "P:network", "P:interface"}, wantOut: "cfg01e63b\n", wantRunCalls: 1,
		},
		{
			name: "another config", path: "firewall", tt: "rule", runOut: "cfg0292bd\n",
			wantExec: []string{"ssh", "host", "P:uci", "P:add", "P:firewall", "P:rule"}, wantOut: "cfg0292bd\n", wantRunCalls: 1,
		},
		{
			name: "anonymous section", path: "@rule[0]", tt: "rule", runOut: "cfg0292bd\n",
			wantExec: []string{"ssh", "host", "P:uci", "P:add", "P:@rule[0]", "P:rule"}, wantOut: "cfg0292bd\n", wantRunCalls: 1,
		},
		{
			name: "digits in the type", path: "network", tt: "wan_6", runOut: "cfg01e63b\n",
			wantExec: []string{"ssh", "host", "P:uci", "P:add", "P:network", "P:wan_6"}, wantOut: "cfg01e63b\n", wantRunCalls: 1,
		},
		{
			name: "route of one part", path: "network", tt: "interface", route: []string{"ssh"},
			wantExec: []string{"ssh", "P:uci", "P:add", "P:network", "P:interface"}, wantRunCalls: 1,
		},
		{
			name: "empty route runs the binary itself", path: "network", tt: "interface", routeEmpty: true,
			wantExec: []string{"P:uci", "P:add", "P:network", "P:interface"}, wantRunCalls: 1,
		},
		{
			name: "output is returned as it is", path: "network", tt: "interface", runOut: "  cfg01e63b\n\n",
			wantExec: []string{"ssh", "host", "P:uci", "P:add", "P:network", "P:interface"}, wantOut: "  cfg01e63b\n\n", wantRunCalls: 1,
		},
		{
			name: "no output is not refused here", path: "network", tt: "interface", runOut: "",
			wantExec: []string{"ssh", "host", "P:uci", "P:add", "P:network", "P:interface"}, wantOut: "", wantRunCalls: 1,
		},

		// Invalid: path
		{name: "empty path", path: "", tt: "interface", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "whitespace path", path: " \t\n", tt: "interface", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "dotted path", path: "network.lan", tt: "interface", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "dash in the path", path: "net-work", tt: "interface", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "space in the path", path: "net work", tt: "interface", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "quoted path", path: "'network'", tt: "interface", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "newline in the path", path: "net\nwork", tt: "interface", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "broken anonymous section", path: "@rule[x]", tt: "rule", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},

		// Invalid: type
		{name: "empty type", path: "network", tt: "", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable type"},
		{name: "whitespace type", path: "network", tt: " \t\n", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable type"},
		{name: "type with spaces around", path: "network", tt: " interface ", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable type"},
		{name: "type with a space", path: "network", tt: "inter face", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable type"},
		{name: "type with a dash", path: "network", tt: "inter-face", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable type"},
		{name: "type with a quote", path: "network", tt: "a'b", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable type"},
		{name: "type with a command", path: "network", tt: "x; reboot", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable type"},
		{name: "non-ascii type", path: "network", tt: "żółw", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable type"},
		{name: "newline in the type", path: "network", tt: "a\nb", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable type"},
		{name: "path is checked before the type", path: "", tt: "", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},

		// Invalid: query
		{
			name: "route of one part and a lost remote", path: "network", tt: "interface", route: []string{"ssh"},
			prepareEmpty: true, wantErrs: []error{ErrWrongQuery}, wantSub: "some parts are missing",
		},

		// Invalid: execution
		{
			name: "entry not found", path: "network", tt: "interface", runOut: "partial", runErr: errors.New("uci: Entry not found"),
			wantExec: []string{"ssh", "host", "P:uci", "P:add", "P:network", "P:interface"},
			wantErrs: []error{ErrNotExistingRecord}, wantRunCalls: 1,
		},
		{
			name: "duplicate entry", path: "network", tt: "interface", runErr: errors.New("uci: Duplicate entry"),
			wantExec: []string{"ssh", "host", "P:uci", "P:add", "P:network", "P:interface"},
			wantErrs: []error{ErrDuplicateRecord}, wantRunCalls: 1,
		},
		{
			name: "unknown error", path: "network", tt: "interface", runErr: errors.New("something else"),
			wantExec: []string{"ssh", "host", "P:uci", "P:add", "P:network", "P:interface"},
			wantErrs: []error{ErrExecutionFailure}, wantSub: "something else", wantRunCalls: 1,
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
			u := &Utility{binary: "uci", connection: c, execution: e}

			ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

			got, err := safely(func() (string, error) { return u.CreateContext(ctx, tt.path, tt.tt) })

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

func Test_Utility_DeleteContext_Unit(t *testing.T) {
	tests := []execCase{
		// Valid
		{
			name: "config", path: []string{"network"},
			wantExec: []string{"ssh", "host", "P:uci", "P:delete", "P:network"}, wantRunCalls: 1,
		},
		{
			name: "section", path: []string{"network", "lan"},
			wantExec: []string{"ssh", "host", "P:uci", "P:delete", "P:network.lan"}, wantRunCalls: 1,
		},
		{
			name: "option", path: []string{"network", "lan", "proto"},
			wantExec: []string{"ssh", "host", "P:uci", "P:delete", "P:network.lan.proto"}, wantRunCalls: 1,
		},
		{
			name: "anonymous section", path: []string{"firewall", "@rule[-1]"},
			wantExec: []string{"ssh", "host", "P:uci", "P:delete", "P:firewall.@rule[-1]"}, wantRunCalls: 1,
		},
		{
			name: "route of one part", path: []string{"network", "lan"}, route: []string{"ssh"},
			wantExec: []string{"ssh", "P:uci", "P:delete", "P:network.lan"}, wantRunCalls: 1,
		},
		{
			name: "empty route runs the binary itself", path: []string{"network", "lan"}, routeEmpty: true,
			wantExec: []string{"P:uci", "P:delete", "P:network.lan"}, wantRunCalls: 1,
		},

		// Invalid: path
		{name: "nil path", path: nil, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty path", path: []string{}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "four parts", path: []string{"network", "lan", "proto", "extra"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty config", path: []string{""}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty section", path: []string{"network", ""}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty option", path: []string{"network", "lan", ""}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "dash in the config", path: []string{"net-work"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "space in the section", path: []string{"network", "la n"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "quote in a key", path: []string{"network'; reboot #"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "dot in a key", path: []string{"network.lan"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "broken anonymous section", path: []string{"firewall", "@rule[x]"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},

		// Invalid: query
		{
			name: "route of one part and a lost remote", path: []string{"network", "lan"}, route: []string{"ssh"},
			prepareEmpty: true, wantErrs: []error{ErrWrongQuery}, wantSub: "some parts are missing",
		},

		// Invalid: execution
		{
			name: "i/o error", path: []string{"network", "lan"}, runErr: errors.New("uci: I/O error"),
			wantExec: []string{"ssh", "host", "P:uci", "P:delete", "P:network.lan"},
			wantErrs: []error{ErrRejectedOperation}, wantRunCalls: 1,
		},
		{
			name: "unknown error", path: []string{"network", "lan"}, runErr: errors.New("something else"),
			wantExec: []string{"ssh", "host", "P:uci", "P:delete", "P:network.lan"},
			wantErrs: []error{ErrExecutionFailure}, wantSub: "something else", wantRunCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireExec(t, tt, func(u *Utility, ctx context.Context) (string, error) {
				return "", u.DeleteContext(ctx, tt.path)
			})
		})
	}

	t.Run("path of the caller is not changed", func(t *testing.T) {
		path := make([]string, 1, 3)
		path[0] = "network"

		c := &mockConnector{route: []string{"ssh", "host"}}
		u := &Utility{binary: "uci", connection: c, execution: &mockExecutor{}}

		require.NoError(t, u.DeleteContext(context.Background(), path))

		require.Equal(t, []string{"network", "", ""}, path[:3])
		require.Equal(t, [][]string{{"uci", "delete", "network"}}, c.prepareCalls)
	})
}

func Test_Utility_ChangeContext_Unit(t *testing.T) {
	tests := []execCase{
		// Valid
		{
			name: "option", command: "set", path: []string{"network", "lan", "proto"}, value: "static",
			wantExec: []string{"ssh", "host", "P:uci", "P:set", "P:network.lan.proto=C(static)"}, wantRunCalls: 1,
		},
		{
			name: "type of a section", command: "set", path: []string{"network", "lan"}, value: "interface",
			wantExec: []string{"ssh", "host", "P:uci", "P:set", "P:network.lan=C(interface)"}, wantRunCalls: 1,
		},
		{
			name: "add a list item", command: "add_list", path: []string{"network", "lan", "dns"}, value: "8.8.8.8",
			wantExec: []string{"ssh", "host", "P:uci", "P:add_list", "P:network.lan.dns=C(8.8.8.8)"}, wantRunCalls: 1,
		},
		{
			name: "delete a list item", command: "del_list", path: []string{"firewall", "@zone[0]", "network"}, value: "wan",
			wantExec: []string{"ssh", "host", "P:uci", "P:del_list", "P:firewall.@zone[0].network=C(wan)"}, wantRunCalls: 1,
		},
		{
			name: "any text is a value", command: "set", path: []string{"network", "lan", "name"}, value: "it's a  value; $(reboot)",
			wantExec: []string{"ssh", "host", "P:uci", "P:set", "P:network.lan.name=C(it's a  value; $(reboot))"}, wantRunCalls: 1,
		},
		{
			name: "value with a newline", command: "set", path: []string{"network", "lan", "name"}, value: "a\nb",
			wantExec: []string{"ssh", "host", "P:uci", "P:set", "P:network.lan.name=C(a\nb)"}, wantRunCalls: 1,
		},
		{
			name: "non-ascii value", command: "set", path: []string{"network", "lan", "name"}, value: "żółw",
			wantExec: []string{"ssh", "host", "P:uci", "P:set", "P:network.lan.name=C(żółw)"}, wantRunCalls: 1,
		},
		{
			name: "value with spaces around is kept", command: "set", path: []string{"network", "lan", "name"}, value: "  a  ",
			wantExec: []string{"ssh", "host", "P:uci", "P:set", "P:network.lan.name=C(  a  )"}, wantRunCalls: 1,
		},
		{
			name: "command is not checked against a list", command: "rename", path: []string{"network", "lan"}, value: "x",
			wantExec: []string{"ssh", "host", "P:uci", "P:rename", "P:network.lan=C(x)"}, wantRunCalls: 1,
		},
		{
			name: "route of one part", command: "set", path: []string{"network", "lan", "proto"}, value: "static", route: []string{"ssh"},
			wantExec: []string{"ssh", "P:uci", "P:set", "P:network.lan.proto=C(static)"}, wantRunCalls: 1,
		},
		{
			name: "empty route runs the binary itself", command: "set", path: []string{"network", "lan", "proto"}, value: "static", routeEmpty: true,
			wantExec: []string{"P:uci", "P:set", "P:network.lan.proto=C(static)"}, wantRunCalls: 1,
		},

		// Valid: the value is not checked here
		{
			name: "empty value becomes an empty value", command: "set", path: []string{"network", "lan", "name"}, value: "",
			wantExec: []string{"ssh", "host", "P:uci", "P:set", "P:network.lan.name="}, wantRunCalls: 1,
		},
		{
			name: "blank value becomes an empty value", command: "set", path: []string{"network", "lan", "name"}, value: " \t\n",
			wantExec: []string{"ssh", "host", "P:uci", "P:set", "P:network.lan.name="}, wantRunCalls: 1,
		},
		{
			name: "value that cannot be cleared becomes an empty value", command: "set", path: []string{"network", "lan", "name"}, value: "x", clearEmpty: true,
			wantExec: []string{"ssh", "host", "P:uci", "P:set", "P:network.lan.name="}, wantRunCalls: 1,
		},

		// Invalid: command
		{name: "empty command", command: "", path: []string{"network", "lan", "proto"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},
		{name: "whitespace command", command: " \t\n", path: []string{"network", "lan", "proto"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},

		// Invalid: path
		{name: "nil path", command: "set", path: nil, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty path", command: "set", path: []string{}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "four parts", command: "set", path: []string{"network", "lan", "proto", "extra"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty config", command: "set", path: []string{""}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty section", command: "set", path: []string{"network", ""}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty option", command: "set", path: []string{"network", "lan", ""}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "dash in the config", command: "set", path: []string{"net-work"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "space in the section", command: "set", path: []string{"network", "la n"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "quote in a key", command: "set", path: []string{"network'; reboot #"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "dot in a key", command: "set", path: []string{"network.lan"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "broken anonymous section", command: "set", path: []string{"firewall", "@rule[x]"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "command is checked before the path", command: "", path: nil, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},

		// Invalid: query
		{
			name: "route of one part and a lost remote", command: "set", path: []string{"network", "lan", "proto"}, value: "x", route: []string{"ssh"},
			prepareEmpty: true, wantErrs: []error{ErrWrongQuery}, wantSub: "some parts are missing",
		},

		// Invalid: execution
		{
			name: "parse error", command: "set", path: []string{"network", "lan", "proto"}, value: "x",
			runErr:   errors.New("uci: Parse error (invalid command) at line 3"),
			wantExec: []string{"ssh", "host", "P:uci", "P:set", "P:network.lan.proto=C(x)"},
			wantErrs: []error{ErrMalformedFile}, wantRunCalls: 1,
		},
		{
			name: "connection is impossible", command: "set", path: []string{"network", "lan", "proto"}, value: "x",
			runErr:   fmt.Errorf("%w: ssh: Connection refused", execution.ErrConnectionImpossible),
			wantExec: []string{"ssh", "host", "P:uci", "P:set", "P:network.lan.proto=C(x)"},
			wantErrs: []error{execution.ErrConnectionImpossible}, wantSub: "Connection refused", wantRunCalls: 1,
		},
		{
			name: "unknown error", command: "set", path: []string{"network", "lan", "proto"}, value: "x",
			runErr:   errors.New("something else"),
			wantExec: []string{"ssh", "host", "P:uci", "P:set", "P:network.lan.proto=C(x)"},
			wantErrs: []error{ErrExecutionFailure}, wantSub: "something else", wantRunCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireExec(t, tt, func(u *Utility, ctx context.Context) (string, error) {
				return "", u.ChangeContext(ctx, tt.command, tt.path, tt.value)
			})
		})
	}

	t.Run("path of the caller is not changed", func(t *testing.T) {
		path := make([]string, 2, 4)
		path[0], path[1] = "network", "lan"

		c := &mockConnector{route: []string{"ssh", "host"}}
		u := &Utility{binary: "uci", connection: c, execution: &mockExecutor{}}

		require.NoError(t, u.ChangeContext(context.Background(), "set", path, "x"))

		require.Equal(t, []string{"network", "lan", "", ""}, path[:4])
		require.Equal(t, [][]string{{"uci", "set", "network.lan=C(x)"}}, c.prepareCalls)
	})
}

func Test_Utility_ViewContext_Unit(t *testing.T) {
	tests := []execCase{
		// Valid
		{
			name: "whole config", command: "show", path: []string{"network"},
			wantExec: []string{"ssh", "host", "P:uci", "P:show", "P:network"}, wantRunCalls: 1,
		},
		{
			name: "one option", command: "show", path: []string{"network", "lan", "proto"},
			wantExec: []string{"ssh", "host", "P:uci", "P:show", "P:network.lan.proto"}, wantRunCalls: 1,
		},
		{
			name: "anonymous section", command: "show", path: []string{"firewall", "@rule[0]"},
			wantExec: []string{"ssh", "host", "P:uci", "P:show", "P:firewall.@rule[0]"}, wantRunCalls: 1,
		},
		{
			name: "delimiter", command: "show", path: []string{"network", "lan", "dns"}, delimit: true,
			wantExec: []string{"ssh", "host", "P:uci", "P:-d", "P:D", "P:show", "P:network.lan.dns"}, wantRunCalls: 1,
		},
		{
			name: "delimiter is left out when it is not asked for", command: "show", path: []string{"network", "lan", "dns"},
			wantExec: []string{"ssh", "host", "P:uci", "P:show", "P:network.lan.dns"}, wantRunCalls: 1,
		},
		{
			name: "delimiter that is not there is left out", command: "show", path: []string{"network", "lan", "dns"}, delimit: true, noDelimiter: true,
			wantExec: []string{"ssh", "host", "P:uci", "P:show", "P:network.lan.dns"}, wantRunCalls: 1,
		},
		{
			name: "command is not checked against a list", command: "cat", path: []string{"network"},
			wantExec: []string{"ssh", "host", "P:uci", "P:cat", "P:network"}, wantRunCalls: 1,
		},
		{
			name: "route of one part", command: "show", path: []string{"network"}, route: []string{"ssh"},
			wantExec: []string{"ssh", "P:uci", "P:show", "P:network"}, wantRunCalls: 1,
		},
		{
			name: "empty route runs the binary itself", command: "show", path: []string{"network"}, routeEmpty: true,
			wantExec: []string{"P:uci", "P:show", "P:network"}, wantRunCalls: 1,
		},
		{
			name: "output is returned as it is", command: "show", path: []string{"network"}, runOut: "  network.lan=interface\n\n",
			wantExec: []string{"ssh", "host", "P:uci", "P:show", "P:network"},
			wantOut:  "  network.lan=interface\n\n", wantRunCalls: 1,
		},
		{
			name: "no output is not refused here", command: "show", path: []string{"network"}, runOut: "",
			wantExec: []string{"ssh", "host", "P:uci", "P:show", "P:network"}, wantOut: "", wantRunCalls: 1,
		},

		// Invalid: command
		{name: "empty command", command: "", path: []string{"network"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},
		{name: "whitespace command", command: " \t\n", path: []string{"network"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},

		// Invalid: path
		{name: "nil path", command: "show", path: nil, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty path", command: "show", path: []string{}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "four parts", command: "show", path: []string{"network", "lan", "proto", "extra"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty config", command: "show", path: []string{""}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty section", command: "show", path: []string{"network", ""}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty option", command: "show", path: []string{"network", "lan", ""}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "dash in the config", command: "show", path: []string{"net-work"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "space in the section", command: "show", path: []string{"network", "la n"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "quote in a key", command: "show", path: []string{"network'; reboot #"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "dot in a key", command: "show", path: []string{"network.lan"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "broken anonymous section", command: "show", path: []string{"firewall", "@rule[x]"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "command is checked before the path", command: "", path: nil, delimit: true, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},

		// Invalid: query
		{
			name: "route of one part and a lost remote", command: "show", path: []string{"network"}, route: []string{"ssh"},
			prepareEmpty: true, wantErrs: []error{ErrWrongQuery}, wantSub: "some parts are missing",
		},

		// Invalid: execution
		{
			name: "entry not found", command: "show", path: []string{"network", "lan"}, runErr: errors.New("uci: Entry not found"),
			wantExec: []string{"ssh", "host", "P:uci", "P:show", "P:network.lan"},
			wantErrs: []error{ErrNotExistingRecord}, wantRunCalls: 1,
		},
		{
			name: "output is dropped when uci fails", command: "show", path: []string{"network", "lan"}, runOut: "partial", runErr: errors.New("uci: Entry not found"),
			wantExec: []string{"ssh", "host", "P:uci", "P:show", "P:network.lan"},
			wantErrs: []error{ErrNotExistingRecord}, wantOut: "", wantRunCalls: 1,
		},
		{
			name: "unknown error", command: "show", path: []string{"network"}, runErr: errors.New("something else"),
			wantExec: []string{"ssh", "host", "P:uci", "P:show", "P:network"},
			wantErrs: []error{ErrExecutionFailure}, wantSub: "something else", wantRunCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireExec(t, tt, func(u *Utility, ctx context.Context) (string, error) {
				return u.ViewContext(ctx, tt.command, tt.path, tt.delimit)
			})
		})
	}

	t.Run("path of the caller is not changed", func(t *testing.T) {
		path := make([]string, 1, 2)
		path[0] = "network"

		c := &mockConnector{route: []string{"ssh", "host"}, delimiter: "D"}
		u := &Utility{binary: "uci", connection: c, execution: &mockExecutor{}}

		_, err := u.ViewContext(context.Background(), "show", path, true)

		require.NoError(t, err)
		require.Equal(t, []string{"network", ""}, path[:2])
		require.Equal(t, [][]string{{"uci", "-d", "D", "show", "network"}}, c.prepareCalls)
	})
}

func Test_Utility_HandleError_Unit(t *testing.T) {
	errUnknown := errors.New("something else")

	tests := []struct {
		name string

		in error

		want    []error
		wantSub string
		wantNil bool
	}{
		// Valid
		{name: "no error", in: nil, wantNil: true},

		// Errors of the execution are passed through
		{
			name: "execution refuses the input", in: fmt.Errorf("%w, unusable command", execution.ErrInvalidInput),
			want: []error{execution.ErrInvalidInput}, wantSub: "unusable command",
		},
		{
			name: "connection is impossible", in: fmt.Errorf("%w: ssh: Connection refused", execution.ErrConnectionImpossible),
			want: []error{execution.ErrConnectionImpossible}, wantSub: "Connection refused",
		},
		{
			name: "connection is impossible wins over the text of uci",
			in:   fmt.Errorf("%w: uci: Entry not found", execution.ErrConnectionImpossible),
			want: []error{execution.ErrConnectionImpossible},
		},

		// Text of uci
		{name: "entry not found", in: errors.New("uci: Entry not found"), want: []error{ErrNotExistingRecord}},
		{name: "entry not found with more text", in: errors.New("prefix uci: Entry not found suffix"), want: []error{ErrNotExistingRecord}},
		{name: "i/o error", in: errors.New("uci: I/O error"), want: []error{ErrRejectedOperation}},
		{name: "parse error", in: errors.New("uci: Parse error (invalid command) at line 3"), want: []error{ErrMalformedFile}},
		{name: "duplicate entry", in: errors.New("uci: Duplicate entry"), want: []error{ErrDuplicateRecord}},

		// Anything else
		{name: "unknown error", in: errUnknown, want: []error{ErrExecutionFailure, errUnknown}, wantSub: "something else"},
		{name: "text of uci in a different case", in: errors.New("uci: entry not found"), want: []error{ErrExecutionFailure}},
		{name: "text of uci without the prefix", in: errors.New("Entry not found"), want: []error{ErrExecutionFailure}},
		{name: "error without a message", in: errors.New(""), want: []error{ErrExecutionFailure}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := handleError(tt.in)

			if tt.wantNil {
				require.NoError(t, got)

				return
			}

			require.Error(t, got)
			requireOnly(t, got, tt.want...)

			for _, want := range tt.want {
				require.ErrorIs(t, got, want)
			}

			if tt.wantSub != "" {
				require.Contains(t, got.Error(), tt.wantSub)
			}
		})
	}
}

// The mock hides whether the connection is used for the right thing, so the
// methods are checked against the mock's call log here.
func Test_Utility_Connection_Unit(t *testing.T) {
	t.Run("connection is not used when the input is refused", func(t *testing.T) {
		calls := map[string]func(*Utility) error{
			"manage": func(u *Utility) error { return u.ManageContext(context.Background(), "", nil) },
			"create": func(u *Utility) error {
				_, err := u.CreateContext(context.Background(), "", "")

				return err
			},
			"delete": func(u *Utility) error { return u.DeleteContext(context.Background(), nil) },
			"change": func(u *Utility) error { return u.ChangeContext(context.Background(), "", nil, "") },
			"view": func(u *Utility) error {
				_, err := u.ViewContext(context.Background(), "", nil, true)

				return err
			},
		}

		for name, call := range calls {
			t.Run(name, func(t *testing.T) {
				c := &mockConnector{route: []string{"ssh", "host"}, delimiter: "D"}
				e := &mockExecutor{}
				u := &Utility{binary: "uci", connection: c, execution: e}

				require.ErrorIs(t, call(u), ErrInvalidInput)

				require.Zero(t, c.routeCalls)
				require.Zero(t, c.delimitCalls)
				require.Empty(t, c.clearCalls)
				require.Empty(t, c.prepareCalls)
				require.Empty(t, e.calls)
			})
		}
	})

	t.Run("route is asked for once and the remote is prepared once", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}}
		u := &Utility{binary: "uci", connection: c, execution: &mockExecutor{}}

		require.NoError(t, u.ManageContext(context.Background(), "commit", []string{"network", "lan"}))

		require.Equal(t, 1, c.routeCalls)
		require.Equal(t, [][]string{{"uci", "commit", "network.lan"}}, c.prepareCalls)
		require.Zero(t, c.delimitCalls)
		require.Empty(t, c.clearCalls)
	})

	t.Run("value is cleared once and the rest is not", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}}
		u := &Utility{binary: "uci", connection: c, execution: &mockExecutor{}}

		require.NoError(t, u.ChangeContext(context.Background(), "set", []string{"network", "lan", "name"}, "it's"))

		require.Equal(t, 1, c.routeCalls)
		require.Equal(t, []string{"it's"}, c.clearCalls)
		require.Equal(t, [][]string{{"uci", "set", "network.lan.name=C(it's)"}}, c.prepareCalls)
	})

	t.Run("nothing is cleared without a value", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}, delimiter: "D"}
		u := &Utility{binary: "uci", connection: c, execution: &mockExecutor{}}

		require.NoError(t, u.ManageContext(context.Background(), "commit", []string{"network"}))
		require.NoError(t, u.DeleteContext(context.Background(), []string{"network"}))

		_, err := u.CreateContext(context.Background(), "network", "interface")
		require.NoError(t, err)

		_, err = u.ViewContext(context.Background(), "show", []string{"network"}, false)
		require.NoError(t, err)

		require.Empty(t, c.clearCalls)
		require.Equal(t, 4, c.routeCalls)
		require.Zero(t, c.delimitCalls)
	})

	t.Run("delimiter is asked for only when it is used", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}, delimiter: "D"}
		u := &Utility{binary: "uci", connection: c, execution: &mockExecutor{}}

		_, err := u.ViewContext(context.Background(), "show", []string{"network", "lan"}, false)
		require.NoError(t, err)
		require.Zero(t, c.delimitCalls)

		_, err = u.ViewContext(context.Background(), "show", []string{"network", "lan"}, true)
		require.NoError(t, err)
		require.Equal(t, 1, c.delimitCalls)
	})

	t.Run("calls do not share state", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}}
		e := &mockExecutor{err: errors.New("uci: Entry not found")}
		u := &Utility{binary: "uci", connection: c, execution: e}

		_, err := u.ViewContext(context.Background(), "show", []string{"network", "lan"}, false)
		require.ErrorIs(t, err, ErrNotExistingRecord)

		e.err = nil
		e.out = "ok"

		got, err := u.ViewContext(context.Background(), "show", []string{"network", "lan"}, false)

		require.NoError(t, err)
		require.Equal(t, "ok", got)
	})
}

func Test_Utility_Real_Unit(t *testing.T) {
	ssh := connection.NewConnectionSSH("root", "192.168.1.1", 22, "/root/.ssh/id")
	route := ssh.Route()

	tests := []struct {
		name string

		call func(*Utility) (string, error)

		wantExec []string
	}{
		{
			name: "ssh: commit a config",
			call: func(u *Utility) (string, error) {
				return "", u.ManageContext(context.Background(), "commit", []string{"network"})
			},
			wantExec: append(append([]string(nil), route...), "'uci'", "'commit'", "'network'"),
		},
		{
			name: "ssh: delete an option",
			call: func(u *Utility) (string, error) {
				return "", u.DeleteContext(context.Background(), []string{"network", "lan", "proto"})
			},
			wantExec: append(append([]string(nil), route...), "'uci'", "'delete'", "'network.lan.proto'"),
		},
		{
			name: "ssh: add a section",
			call: func(u *Utility) (string, error) {
				return u.CreateContext(context.Background(), "network", "interface")
			},
			wantExec: append(append([]string(nil), route...), "'uci'", "'add'", "'network'", "'interface'"),
		},
		{
			name: "ssh: set an option",
			call: func(u *Utility) (string, error) {
				return "", u.ChangeContext(context.Background(), "set", []string{"network", "lan", "proto"}, "static")
			},
			wantExec: append(append([]string(nil), route...), "'uci'", "'set'", "'network.lan.proto=static'"),
		},
		{
			name: "ssh: set an option with a quote",
			call: func(u *Utility) (string, error) {
				return "", u.ChangeContext(context.Background(), "set", []string{"network", "lan", "name"}, "it's")
			},
			wantExec: append(append([]string(nil), route...), "'uci'", "'set'", `'network.lan.name=it'\''s'`),
		},
		{
			name: "ssh: set an option with a quote and a command",
			call: func(u *Utility) (string, error) {
				return "", u.ChangeContext(context.Background(), "set", []string{"network", "lan", "name"}, "a'; reboot #")
			},
			wantExec: append(append([]string(nil), route...), "'uci'", "'set'", `'network.lan.name=a'\''; reboot #'`),
		},
		{
			name: "ssh: add a list item with a quote",
			call: func(u *Utility) (string, error) {
				return "", u.ChangeContext(context.Background(), "add_list", []string{"network", "lan", "dns"}, "it's")
			},
			wantExec: append(append([]string(nil), route...), "'uci'", "'add_list'", `'network.lan.dns=it'\''s'`),
		},
		{
			name: "ssh: show a config",
			call: func(u *Utility) (string, error) {
				return u.ViewContext(context.Background(), "show", []string{"network"}, false)
			},
			wantExec: append(append([]string(nil), route...), "'uci'", "'show'", "'network'"),
		},
		{
			name: "ssh: show with a delimiter",
			call: func(u *Utility) (string, error) {
				return u.ViewContext(context.Background(), "show", []string{"network", "lan", "dns"}, true)
			},
			wantExec: append(append([]string(nil), route...), "'uci'", "'-d'", `''\'' '\'''`, "'show'", "'network.lan.dns'"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &mockExecutor{}
			u := &Utility{binary: "uci", connection: ssh, execution: e}

			_, err := tt.call(u)

			require.NoError(t, err)
			require.Len(t, e.calls, 1)
			require.Equal(t, tt.wantExec, append([]string{e.calls[0].command}, e.calls[0].arguments...))
		})
	}

	t.Run("default connection runs the binary itself", func(t *testing.T) {
		tests := []struct {
			name string

			call func(*Utility) (string, error)

			wantExec []string
		}{
			{
				name: "commit",
				call: func(u *Utility) (string, error) {
					return "", u.ManageContext(context.Background(), "commit", []string{"network"})
				},
				wantExec: []string{"uci", "commit", "network"},
			},
			{
				name: "add",
				call: func(u *Utility) (string, error) {
					return u.CreateContext(context.Background(), "network", "interface")
				},
				wantExec: []string{"uci", "add", "network", "interface"},
			},
			{
				name: "set with a quote",
				call: func(u *Utility) (string, error) {
					return "", u.ChangeContext(context.Background(), "set", []string{"network", "lan", "name"}, "it's")
				},
				wantExec: []string{"uci", "set", `network.lan.name='it'\''s'`},
			},
			{
				name: "show",
				call: func(u *Utility) (string, error) {
					return u.ViewContext(context.Background(), "show", []string{"network"}, false)
				},
				wantExec: []string{"uci", "show", "network"},
			},
			{
				name: "show with a delimiter",
				call: func(u *Utility) (string, error) {
					return u.ViewContext(context.Background(), "show", []string{"network", "lan"}, true)
				},
				wantExec: []string{"uci", "-d", "' '", "show", "network.lan"},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				e := &mockExecutor{}
				u := &Utility{binary: "uci", connection: connection.NewConnectionDefault(), execution: e}

				_, err := tt.call(u)

				require.NoError(t, err)
				require.Len(t, e.calls, 1)
				require.Equal(t, tt.wantExec, append([]string{e.calls[0].command}, e.calls[0].arguments...))
			})
		}
	})
}

func Test_Utility_Binary_Unit(t *testing.T) {
	tests := []struct {
		name   string
		binary string

		wantExec []string
	}{
		// Valid
		{name: "name", binary: "uci", wantExec: []string{"ssh", "host", "P:uci", "P:commit", "P:network"}},
		{name: "path", binary: "/sbin/uci", wantExec: []string{"ssh", "host", "P:/sbin/uci", "P:commit", "P:network"}},

		// The binary is only set by New; the methods pass it on as it is
		{name: "empty is passed on", binary: "", wantExec: []string{"ssh", "host", "P:", "P:commit", "P:network"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &mockConnector{route: []string{"ssh", "host"}}
			e := &mockExecutor{}
			u := &Utility{binary: tt.binary, connection: c, execution: e}

			require.NoError(t, u.ManageContext(context.Background(), "commit", []string{"network"}))

			require.Len(t, e.calls, 1)
			require.Equal(t, tt.wantExec, append([]string{e.calls[0].command}, e.calls[0].arguments...))
		})
	}
}
