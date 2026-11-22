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
			require.Equal(t, "uci", got.binary)
			require.NotNil(t, got.execution)
		})
	}
}

type processCase struct {
	name string

	query Query

	route       []string // The mock answers with ssh and host when it is not set.
	noRoute     bool
	delimiter   string // The mock answers with D when it is not set.
	noDelimiter bool

	clearEmpty   bool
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

		unknownCheck = errors.New("uci: Something odd")
	)

	return []processCase{
		// Valid: keys
		{
			name: "config", query: Query{Command: "show", Keys: []string{"network"}},
			wantArguments: []string{"host", "P:uci", "P:show", "P:network"}, wantRunCalls: 1,
		},
		{
			name: "config and section", query: Query{Command: "get", Keys: []string{"network", "lan"}},
			wantArguments: []string{"host", "P:uci", "P:get", "P:network.lan"}, wantRunCalls: 1,
		},
		{
			name: "config, section and option", query: Query{Command: "delete", Keys: []string{"network", "lan", "proto"}},
			wantArguments: []string{"host", "P:uci", "P:delete", "P:network.lan.proto"}, wantRunCalls: 1,
		},
		{
			name: "anonymous section", query: Query{Command: "get", Keys: []string{"firewall", "@rule[0]", "name"}},
			wantArguments: []string{"host", "P:uci", "P:get", "P:firewall.@rule[0].name"}, wantRunCalls: 1,
		},
		{
			name: "command is not checked against a list", query: Query{Command: "reboot", Keys: []string{"network"}},
			wantArguments: []string{"host", "P:uci", "P:reboot", "P:network"}, wantRunCalls: 1,
		},

		// Valid: value
		{
			name: "type with a config", query: Query{Command: "add", Keys: []string{"network"}, Value: "interface"},
			wantArguments: []string{"host", "P:uci", "P:add", "P:network", "P:C(interface)"}, wantRunCalls: 1,
		},
		{
			name: "type with a section", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan"}, Value: "interface"},
			wantArguments: []string{"host", "P:uci", "P:set", "P:network.lan=C(interface)"}, wantRunCalls: 1,
		},
		{
			name: "value with an option", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "proto"}, Value: "static"},
			wantArguments: []string{"host", "P:uci", "P:set", "P:network.lan.proto=C(static)"}, wantRunCalls: 1,
		},
		{
			name: "any text is a value of an option", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "name"}, Value: "it's a  value; $(reboot)"},
			wantArguments: []string{"host", "P:uci", "P:set", "P:network.lan.name=C(it's a  value; $(reboot))"}, wantRunCalls: 1,
		},
		{
			name: "value of an option with a newline", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "name"}, Value: "a\nb"},
			wantArguments: []string{"host", "P:uci", "P:set", "P:network.lan.name=C(a\nb)"}, wantRunCalls: 1,
		},
		{
			name: "non-ascii value of an option", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "name"}, Value: "żółw"},
			wantArguments: []string{"host", "P:uci", "P:set", "P:network.lan.name=C(żółw)"}, wantRunCalls: 1,
		},
		{
			name: "value of an option with spaces around", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "name"}, Value: "  a  "},
			wantArguments: []string{"host", "P:uci", "P:set", "P:network.lan.name=C(  a  )"}, wantRunCalls: 1,
		},

		// Valid: value as a separate argument
		{
			name: "any text after three keys", query: Query{Command: "set", Keys: []string{"network", "lan", "name"}, Value: "it's a  value; $(reboot)"},
			wantArguments: []string{"host", "P:uci", "P:set", "P:network.lan.name", "P:C(it's a  value; $(reboot))"}, wantRunCalls: 1,
		},
		{
			name: "delimiter and a value after the keys", query: Query{Command: "get", Keys: []string{"network", "lan", "dns"}, Value: "x", UseDelimeter: true},
			wantArguments: []string{"host", "P:uci", "P:-d", "P:D", "P:get", "P:network.lan.dns", "P:C(x)"}, wantRunCalls: 1,
		},
		{
			name: "equality without a value changes nothing", query: Query{Command: "show", Keys: []string{"network", "lan"}, UseEquality: true},
			wantArguments: []string{"host", "P:uci", "P:show", "P:network.lan"}, wantRunCalls: 1,
		},

		// Valid: delimiter
		{
			name: "delimiter", query: Query{Command: "get", Keys: []string{"network", "lan", "dns"}, UseDelimeter: true},
			wantArguments: []string{"host", "P:uci", "P:-d", "P:D", "P:get", "P:network.lan.dns"}, wantRunCalls: 1,
		},
		{
			name: "delimiter is left out when it is not asked for", query: Query{Command: "get", Keys: []string{"network", "lan", "dns"}},
			wantArguments: []string{"host", "P:uci", "P:get", "P:network.lan.dns"}, wantRunCalls: 1,
		},
		{
			name: "delimiter is not asked for from the connection when it is not used", query: Query{Command: "get", Keys: []string{"network"}}, noDelimiter: true,
			wantArguments: []string{"host", "P:uci", "P:get", "P:network"}, wantRunCalls: 1,
		},
		{
			name: "delimiter and a value", query: Query{Command: "get", Keys: []string{"network", "lan", "dns"}, Value: "x", UseDelimeter: true, UseEquality: true},
			wantArguments: []string{"host", "P:uci", "P:-d", "P:D", "P:get", "P:network.lan.dns=C(x)"}, wantRunCalls: 1,
		},

		// Valid: route
		{
			name: "route of one part", query: Query{Command: "show", Keys: []string{"network"}}, route: []string{"ssh"},
			wantArguments: []string{"P:uci", "P:show", "P:network"}, wantRunCalls: 1,
		},

		{
			name: "empty route runs the binary itself", query: Query{Command: "show", Keys: []string{"network"}}, route: []string{},
			wantCommand: "P:uci", wantArguments: []string{"P:show", "P:network"}, wantRunCalls: 1,
		},

		// Valid: output
		{
			name: "output is returned as it is", query: Query{Command: "get", Keys: []string{"network", "lan"}}, runOut: "  interface\n\n",
			wantArguments: []string{"host", "P:uci", "P:get", "P:network.lan"}, wantOut: "  interface\n\n", wantRunCalls: 1,
		},
		{
			name: "no output", query: Query{Command: "commit", Keys: []string{"network"}}, runOut: "",
			wantArguments: []string{"host", "P:uci", "P:commit", "P:network"}, wantOut: "", wantRunCalls: 1,
		},

		// Invalid: command
		{name: "empty command", query: Query{Command: "", Keys: []string{"network"}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},
		{name: "single space command", query: Query{Command: " ", Keys: []string{"network"}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},
		{name: "whitespace command", query: Query{Command: " \t\n", Keys: []string{"network"}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable command"},

		// Invalid: keys
		{name: "nil keys", query: Query{Command: "show", Keys: nil}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable keys"},
		{name: "empty keys", query: Query{Command: "show", Keys: []string{}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable keys"},
		{name: "four keys", query: Query{Command: "show", Keys: []string{"a", "b", "c", "d"}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable keys"},
		{name: "empty config", query: Query{Command: "show", Keys: []string{""}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable keys"},
		{name: "empty section", query: Query{Command: "show", Keys: []string{"network", ""}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable keys"},
		{name: "empty option", query: Query{Command: "show", Keys: []string{"network", "lan", ""}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable keys"},
		{name: "dash in a key", query: Query{Command: "show", Keys: []string{"net-work"}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable keys"},
		{name: "space in a key", query: Query{Command: "show", Keys: []string{"network", "la n"}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable keys"},
		{name: "quote in a key", query: Query{Command: "show", Keys: []string{"network'; reboot #"}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable keys"},
		{name: "dot in a key", query: Query{Command: "show", Keys: []string{"network.lan"}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable keys"},
		{name: "broken anonymous section", query: Query{Command: "show", Keys: []string{"firewall", "@rule[x]"}}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable keys"},

		// Invalid: value that has to be a type
		{name: "type with a space, one key", query: Query{Command: "add", Keys: []string{"network"}, Value: "a b"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable ctype"},
		{name: "type with a space, two keys", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan"}, Value: "a b"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable ctype"},
		{name: "type with spaces around", query: Query{Command: "add", Keys: []string{"network"}, Value: " interface "}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable ctype"},
		{name: "type with a dash", query: Query{Command: "add", Keys: []string{"network"}, Value: "a-b"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable ctype"},
		{name: "type with a quote", query: Query{Command: "add", Keys: []string{"network"}, Value: "a'b"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable ctype"},
		{name: "type with a command", query: Query{Command: "add", Keys: []string{"network"}, Value: "x; reboot"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable ctype"},
		{name: "non-ascii type", query: Query{Command: "add", Keys: []string{"network"}, Value: "żółw"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable ctype"},
		{name: "type with a newline", query: Query{Command: "add", Keys: []string{"network"}, Value: "a\nb"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable ctype"},

		{name: "equality does not skip the check of a type", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan"}, Value: "a b"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable ctype"},

		// Invalid: query
		{name: "blank value with equality", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "name"}, Value: " "}, wantErrs: []error{ErrWrongQuery}},
		{name: "no route", query: Query{Command: "show", Keys: []string{"network"}}, noRoute: true, wantErrs: []error{ErrWrongQuery}, wantSub: "some parts are missing"},
		{name: "empty route and a lost remote", query: Query{Command: "show", Keys: []string{"network"}}, route: []string{}, prepareEmpty: true, wantErrs: []error{ErrWrongQuery}},
		{name: "no delimiter to use", query: Query{Command: "get", Keys: []string{"network", "lan"}, UseDelimeter: true}, noDelimiter: true, wantErrs: []error{ErrWrongQuery}},
		{name: "blank value, one key", query: Query{Command: "add", Keys: []string{"network"}, Value: "  "}, wantErrs: []error{ErrWrongQuery}},
		{name: "blank value, three keys", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "name"}, Value: " \t\n"}, wantErrs: []error{ErrWrongQuery}},
		{name: "value that cannot be cleared", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "name"}, Value: "x"}, clearEmpty: true, wantErrs: []error{ErrWrongQuery}},
		{name: "remote that is lost", query: Query{Command: "show", Keys: []string{"network"}}, route: []string{"ssh"}, prepareEmpty: true, wantErrs: []error{ErrWrongQuery}},

		// Invalid: execution, errors of the execution
		{
			name: "execution refuses the input", query: Query{Command: "show", Keys: []string{"network"}},
			runErr:        fmt.Errorf("%w, unusable command", execution.ErrInvalidInput),
			wantArguments: []string{"host", "P:uci", "P:show", "P:network"}, wantErrs: []error{execution.ErrInvalidInput}, wantRunCalls: 1,
		},
		{
			name: "connection is impossible", query: Query{Command: "show", Keys: []string{"network"}},
			runErr:        fmt.Errorf("%w: ssh: Connection refused", execution.ErrConnectionImpossible),
			wantArguments: []string{"host", "P:uci", "P:show", "P:network"}, wantErrs: []error{execution.ErrConnectionImpossible}, wantSub: "Connection refused", wantRunCalls: 1,
		},
		{
			name: "connection is impossible wins over the text of uci", query: Query{Command: "show", Keys: []string{"network"}},
			runErr:        fmt.Errorf("%w: uci: Entry not found", execution.ErrConnectionImpossible),
			wantArguments: []string{"host", "P:uci", "P:show", "P:network"}, wantErrs: []error{execution.ErrConnectionImpossible}, wantRunCalls: 1,
		},

		// Invalid: execution, errors of uci
		{
			name: "entry not found", query: Query{Command: "get", Keys: []string{"network", "lan"}},
			runErr:        errors.New("uci: Entry not found"),
			wantArguments: []string{"host", "P:uci", "P:get", "P:network.lan"}, wantErrs: []error{ErrNotExistingRecord}, wantRunCalls: 1,
		},
		{
			name: "entry not found with more text", query: Query{Command: "get", Keys: []string{"network", "lan"}},
			runErr:        errors.New("some prefix uci: Entry not found some suffix"),
			wantArguments: []string{"host", "P:uci", "P:get", "P:network.lan"}, wantErrs: []error{ErrNotExistingRecord}, wantRunCalls: 1,
		},
		{
			name: "i/o error", query: Query{Command: "commit", Keys: []string{"network"}},
			runErr:        errors.New("uci: I/O error"),
			wantArguments: []string{"host", "P:uci", "P:commit", "P:network"}, wantErrs: []error{ErrRejectedOperation}, wantRunCalls: 1,
		},
		{
			name: "parse error", query: Query{Command: "show", Keys: []string{"network"}},
			runErr:        errors.New("uci: Parse error (invalid command) at line 3"),
			wantArguments: []string{"host", "P:uci", "P:show", "P:network"}, wantErrs: []error{ErrMalformedFile}, wantRunCalls: 1,
		},
		{
			name: "duplicate entry", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan"}, Value: "interface"},
			runErr:        errors.New("uci: Duplicate entry"),
			wantArguments: []string{"host", "P:uci", "P:set", "P:network.lan=C(interface)"}, wantErrs: []error{ErrDuplicateRecord}, wantRunCalls: 1,
		},
		{
			name: "output is dropped when uci fails", query: Query{Command: "get", Keys: []string{"network", "lan"}},
			runOut: "partial", runErr: errors.New("uci: Entry not found"),
			wantArguments: []string{"host", "P:uci", "P:get", "P:network.lan"}, wantErrs: []error{ErrNotExistingRecord}, wantRunCalls: 1,
		},

		// Invalid: execution, anything else
		{
			name: "unknown error", query: Query{Command: "show", Keys: []string{"network"}},
			runErr:        errUnknown,
			wantArguments: []string{"host", "P:uci", "P:show", "P:network"}, wantErrs: []error{ErrExecutionFailure, errUnknown}, wantSub: "something else", wantRunCalls: 1,
		},
		{
			name: "unknown error of uci", query: Query{Command: "show", Keys: []string{"network"}},
			runErr:        unknownCheck,
			wantArguments: []string{"host", "P:uci", "P:show", "P:network"}, wantErrs: []error{ErrExecutionFailure, unknownCheck}, wantRunCalls: 1,
		},
		{
			name: "text of uci in a different case", query: Query{Command: "show", Keys: []string{"network"}},
			runErr:        errors.New("uci: entry not found"),
			wantArguments: []string{"host", "P:uci", "P:show", "P:network"}, wantErrs: []error{ErrExecutionFailure}, wantRunCalls: 1,
		},
		{
			name: "text of uci without the prefix", query: Query{Command: "show", Keys: []string{"network"}},
			runErr:        errors.New("Entry not found"),
			wantArguments: []string{"host", "P:uci", "P:show", "P:network"}, wantErrs: []error{ErrExecutionFailure}, wantRunCalls: 1,
		},
		{
			name: "error without a message", query: Query{Command: "show", Keys: []string{"network"}},
			runErr:        errors.New(""),
			wantArguments: []string{"host", "P:uci", "P:show", "P:network"}, wantErrs: []error{ErrExecutionFailure}, wantRunCalls: 1,
		},
		{
			name: "output is dropped when the execution fails", query: Query{Command: "get", Keys: []string{"network", "lan"}},
			runOut: "partial", runErr: errUnknown,
			wantArguments: []string{"host", "P:uci", "P:get", "P:network.lan"}, wantErrs: []error{ErrExecutionFailure, errUnknown}, wantRunCalls: 1,
		},
	}
}

func Test_Utility_ProcessContext_Unit(t *testing.T) {
	for _, tt := range processCases() {
		t.Run(tt.name, func(t *testing.T) {
			c := &mockConnector{route: tt.route, delimiter: tt.delimiter, clearEmpty: tt.clearEmpty, prepareEmpty: tt.prepareEmpty}
			if c.route == nil && !tt.noRoute {
				c.route = []string{"ssh", "host"}
			}
			if c.delimiter == "" && !tt.noDelimiter {
				c.delimiter = "D"
			}

			e := &mockExecutor{out: tt.runOut, err: tt.runErr}
			u := &Utility{binary: "uci", connection: c, execution: e}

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
		{name: "name", binary: "uci", wantArguments: []string{"host", "P:uci", "P:show", "P:network"}},
		{name: "path", binary: "/sbin/uci", wantArguments: []string{"host", "P:/sbin/uci", "P:show", "P:network"}},

		// Invalid
		{name: "empty", binary: "", wantErrs: []error{ErrInvalidInput}},
		{name: "single space", binary: " ", wantErrs: []error{ErrInvalidInput}},
		{name: "whitespace", binary: " \t\n", wantErrs: []error{ErrInvalidInput}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &mockConnector{route: []string{"ssh", "host"}, delimiter: "D"}
			e := &mockExecutor{}
			u := &Utility{binary: tt.binary, connection: c, execution: e}

			_, err := safely(func() (string, error) {
				return u.ProcessContext(context.Background(), Query{Command: "show", Keys: []string{"network"}})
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

		_, err := u.ProcessContext(context.Background(), Query{Command: "", Keys: nil})

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable binary")
	})

	t.Run("command is checked before the keys", func(t *testing.T) {
		u := &Utility{binary: "uci", connection: &mockConnector{}, execution: &mockExecutor{}}

		_, err := u.ProcessContext(context.Background(), Query{Command: "", Keys: nil})

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable command")
	})

	t.Run("keys are checked before the value", func(t *testing.T) {
		u := &Utility{binary: "uci", connection: &mockConnector{}, execution: &mockExecutor{}}

		_, err := u.ProcessContext(context.Background(), Query{Command: "add", Keys: nil, Value: "a b"})

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable keys")
	})
}

func Test_Utility_ProcessContext_Connection_Unit(t *testing.T) {
	t.Run("connection is not used when the query is refused", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}, delimiter: "D"}
		e := &mockExecutor{}
		u := &Utility{binary: "uci", connection: c, execution: e}

		_, err := u.ProcessContext(context.Background(), Query{Command: "", Keys: []string{"network"}, UseDelimeter: true, Value: "x"})

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Zero(t, c.routeCalls)
		require.Zero(t, c.delimitCalls)
		require.Empty(t, c.clearCalls)
		require.Empty(t, c.prepareCalls)
		require.Empty(t, e.calls)
	})

	t.Run("value is cleared once and the rest is not", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}, delimiter: "D"}
		u := &Utility{binary: "uci", connection: c, execution: &mockExecutor{}}

		_, err := u.ProcessContext(context.Background(), Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "name"}, Value: "it's"})

		require.NoError(t, err)
		require.Equal(t, []string{"it's"}, c.clearCalls)
		require.Equal(t, [][]string{{"uci", "set", "network.lan.name=C(it's)"}}, c.prepareCalls)
	})

	t.Run("nothing is cleared without a value", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}, delimiter: "D"}
		u := &Utility{binary: "uci", connection: c, execution: &mockExecutor{}}

		_, err := u.ProcessContext(context.Background(), Query{Command: "show", Keys: []string{"network"}})

		require.NoError(t, err)
		require.Empty(t, c.clearCalls)
		require.Equal(t, 1, c.routeCalls)
		require.Zero(t, c.delimitCalls)
	})

	t.Run("delimiter is asked for once", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}, delimiter: "D"}
		u := &Utility{binary: "uci", connection: c, execution: &mockExecutor{}}

		_, err := u.ProcessContext(context.Background(), Query{Command: "get", Keys: []string{"network", "lan"}, UseDelimeter: true})

		require.NoError(t, err)
		require.Equal(t, 1, c.delimitCalls)
	})

	t.Run("query is not changed", func(t *testing.T) {
		keys := []string{"network", "lan", "name"}
		q := Query{Command: "set", UseEquality: true, Keys: keys, Value: "x", UseDelimeter: true}

		u := &Utility{binary: "uci", connection: &mockConnector{route: []string{"ssh", "host"}, delimiter: "D"}, execution: &mockExecutor{}}

		_, err := u.ProcessContext(context.Background(), q)

		require.NoError(t, err)
		require.Equal(t, Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "name"}, Value: "x", UseDelimeter: true}, q)
		require.Equal(t, []string{"network", "lan", "name"}, keys)
	})

	t.Run("calls do not share state", func(t *testing.T) {
		c := &mockConnector{route: []string{"ssh", "host"}, delimiter: "D"}
		e := &mockExecutor{err: errors.New("uci: Entry not found")}
		u := &Utility{binary: "uci", connection: c, execution: e}

		_, err := u.ProcessContext(context.Background(), Query{Command: "get", Keys: []string{"network", "lan"}})
		require.ErrorIs(t, err, ErrNotExistingRecord)

		e.err = nil
		e.out = "ok"

		got, err := u.ProcessContext(context.Background(), Query{Command: "get", Keys: []string{"network", "lan"}})

		require.NoError(t, err)
		require.Equal(t, "ok", got)
	})
}

// The real connections quote the query in their own way, so what reaches the
// executor is checked with each of them.
func Test_Utility_ProcessContext_Real_Unit(t *testing.T) {
	ssh := connection.NewConnectionSSH("root", "192.168.1.1", 22, "/root/.ssh/id")
	route := ssh.Route()

	tests := []struct {
		name  string
		query Query

		wantCommand   string
		wantArguments []string
	}{
		{
			name: "ssh: show", query: Query{Command: "show", Keys: []string{"network"}},
			wantCommand: "ssh", wantArguments: append(append([]string(nil), route[1:]...), "'uci'", "'show'", "'network'"),
		},
		{
			name: "ssh: set an option", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "proto"}, Value: "static"},
			wantCommand: "ssh", wantArguments: append(append([]string(nil), route[1:]...), "'uci'", "'set'", "'network.lan.proto=static'"),
		},
		{
			name: "ssh: set an option with a quote", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "name"}, Value: "it's"},
			wantCommand: "ssh", wantArguments: append(append([]string(nil), route[1:]...), "'uci'", "'set'", `'network.lan.name=it'\''s'`),
		},
		{
			name: "ssh: set an option with a quote and a command", query: Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "name"}, Value: "a'; reboot #"},
			wantCommand: "ssh", wantArguments: append(append([]string(nil), route[1:]...), "'uci'", "'set'", `'network.lan.name=a'\''; reboot #'`),
		},
		{
			name: "ssh: add a type", query: Query{Command: "add", Keys: []string{"network"}, Value: "interface"},
			wantCommand: "ssh", wantArguments: append(append([]string(nil), route[1:]...), "'uci'", "'add'", "'network'", "'interface'"),
		},
		{
			name: "ssh: value after the keys with a quote", query: Query{Command: "add_list", Keys: []string{"network", "lan", "dns"}, Value: "it's"},
			wantCommand: "ssh", wantArguments: append(append([]string(nil), route[1:]...), "'uci'", "'add_list'", "'network.lan.dns'", `'it'\''s'`),
		},
		{
			name: "ssh: get with a delimiter", query: Query{Command: "get", Keys: []string{"network", "lan", "dns"}, UseDelimeter: true},
			wantCommand: "ssh", wantArguments: append(append([]string(nil), route[1:]...), "'uci'", "'-d'", `''\'' '\'''`, "'get'", "'network.lan.dns'"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &mockExecutor{}
			u := &Utility{binary: "uci", connection: ssh, execution: e}

			_, err := u.ProcessContext(context.Background(), tt.query)

			require.NoError(t, err)
			require.Len(t, e.calls, 1)
			require.Equal(t, tt.wantCommand, e.calls[0].command)
			require.Equal(t, tt.wantArguments, e.calls[0].arguments)
		})
	}

	t.Run("default connection runs the binary itself", func(t *testing.T) {
		e := &mockExecutor{}
		u := &Utility{binary: "uci", connection: connection.NewConnectionDefault(), execution: e}

		_, err := u.ProcessContext(context.Background(), Query{Command: "show", Keys: []string{"network"}})

		require.NoError(t, err)
		require.Len(t, e.calls, 1)
		require.Equal(t, "uci", e.calls[0].command)
		require.Equal(t, []string{"show", "network"}, e.calls[0].arguments)
	})

	t.Run("default connection quotes a value as it is meant to", func(t *testing.T) {
		tests := []struct {
			name          string
			query         Query
			wantArguments []string
		}{
			{
				name:          "with equality",
				query:         Query{Command: "set", UseEquality: true, Keys: []string{"network", "lan", "name"}, Value: "it's"},
				wantArguments: []string{"set", `network.lan.name='it'\''s'`},
			},
			{
				name:          "without equality",
				query:         Query{Command: "add", Keys: []string{"network"}, Value: "interface"},
				wantArguments: []string{"add", "network", "'interface'"},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				e := &mockExecutor{}
				u := &Utility{binary: "uci", connection: connection.NewConnectionDefault(), execution: e}

				_, err := u.ProcessContext(context.Background(), tt.query)

				require.NoError(t, err)
				require.Len(t, e.calls, 1)
				require.Equal(t, "uci", e.calls[0].command)
				require.Equal(t, tt.wantArguments, e.calls[0].arguments)
			})
		}
	})

	t.Run("ssh connection that is not complete", func(t *testing.T) {
		e := &mockExecutor{}
		u := &Utility{binary: "uci", connection: connection.NewConnectionSSH("", "192.168.1.1", 22, "/root/.ssh/id"), execution: e}

		_, err := u.ProcessContext(context.Background(), Query{Command: "show", Keys: []string{"network"}})

		require.ErrorIs(t, err, ErrWrongQuery)
		require.Empty(t, e.calls)
	})
}
