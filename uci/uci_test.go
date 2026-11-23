package uci

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nomssc/go-openwrt/tools/execution"
	"github.com/nomssc/go-openwrt/uci/internal/utility"
)

type ctxKey struct{}

func copyPath(path []string) []string {
	return append([]string(nil), path...)
}

type manageCall struct {
	ctx     context.Context
	command string
	path    []string
}

type createCall struct {
	ctx  context.Context
	path string
	tt   string
}

type deleteCall struct {
	ctx  context.Context
	path []string
}

type changeCall struct {
	ctx     context.Context
	command string
	path    []string
	value   string
}

type viewCall struct {
	ctx     context.Context
	command string
	path    []string
	delimit bool
}

// MockProcessor records every call and answers with the configured result.
type mockProcessor struct {
	out string
	err error

	manageCalls []manageCall
	createCalls []createCall
	deleteCalls []deleteCall
	changeCalls []changeCall
	viewCalls   []viewCall
}

func (m *mockProcessor) ManageContext(ctx context.Context, command string, path []string) error {
	m.manageCalls = append(m.manageCalls, manageCall{ctx: ctx, command: command, path: copyPath(path)})

	return m.err
}

func (m *mockProcessor) CreateContext(ctx context.Context, path string, tt string) (string, error) {
	m.createCalls = append(m.createCalls, createCall{ctx: ctx, path: path, tt: tt})

	return m.out, m.err
}

func (m *mockProcessor) DeleteContext(ctx context.Context, path []string) error {
	m.deleteCalls = append(m.deleteCalls, deleteCall{ctx: ctx, path: copyPath(path)})

	return m.err
}

func (m *mockProcessor) ChangeContext(ctx context.Context, command string, path []string, value string) error {
	m.changeCalls = append(m.changeCalls, changeCall{ctx: ctx, command: command, path: copyPath(path), value: value})

	return m.err
}

func (m *mockProcessor) ViewContext(ctx context.Context, command string, path []string, delimit bool) (string, error) {
	m.viewCalls = append(m.viewCalls, viewCall{ctx: ctx, command: command, path: copyPath(path), delimit: delimit})

	return m.out, m.err
}

// Sentinels are all the errors that the package answers with itself. A case
// names the ones it expects, and every other one must be absent.
var sentinels = []error{ErrInvalidInput, ErrProcessingFailure, ErrEmptyResult}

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

// BlankTargets are refused by every method before anything else happens.
var blankTargets = []string{"", " ", "   ", "\t", "\n", " \t\n"}

func Test_New_Unit(t *testing.T) {
	c := NewConnectionSSH("root", "192.168.1.1", 22, "/root/.ssh/id")

	tests := []struct {
		name   string
		target string
		conn   Connector
	}{
		// Valid
		{name: "default connection", target: "network", conn: NewConnectionDefault()},
		{name: "ssh connection", target: "network", conn: c},
		{name: "another config", target: "firewall", conn: c},

		// New only stores what it is given: the methods refuse an unusable target
		{name: "empty target is not checked", target: "", conn: c},
		{name: "whitespace target is not checked", target: " ", conn: c},
		{name: "unsafe target is not checked", target: "a'; reboot #", conn: c},
		{name: "nil connection is not checked", target: "network", conn: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *UCI

			require.NotPanics(t, func() { got = New(tt.target, tt.conn) })

			require.NotNil(t, got)
			require.Equal(t, tt.target, got.target)
			require.Equal(t, utility.New(tt.conn), got.utility)
		})
	}
}

func Test_UCI_CloseContext_Unit(t *testing.T) {
	c := NewConnectionSSH("root", "192.168.1.1", 22, "/root/.ssh/id")

	u := New("network", c)

	require.NoError(t, u.CloseContext(context.Background()))
}

var errProcessor = errors.New("processor failed")

// PathCase holds what a method has to hand to the processor, or the error that
// it has to answer with instead.
type pathCase struct {
	name string

	target string
	path   []string

	wantPath []string
	wantErrs []error
	wantSub  string
}

// PathCases is shared by Commit and Revert, because they differ only in the
// command that is sent.
func pathCases() []pathCase {
	return []pathCase{
		// Valid
		{name: "no path", target: "network", path: nil, wantPath: []string{"network"}},
		{name: "empty path", target: "network", path: []string{}, wantPath: []string{"network"}},
		{name: "section", target: "network", path: []string{"lan"}, wantPath: []string{"network", "lan"}},
		{name: "section and option", target: "network", path: []string{"lan", "proto"}, wantPath: []string{"network", "lan", "proto"}},
		{name: "another target", target: "firewall", path: []string{"@rule[0]"}, wantPath: []string{"firewall", "@rule[0]"}},
		{name: "path is not checked here", target: "network", path: []string{"", "a b"}, wantPath: []string{"network", "", "a b"}},

		// Invalid: path
		{name: "three parts", target: "network", path: []string{"a", "b", "c"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "four parts", target: "network", path: []string{"a", "b", "c", "d"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
	}
}

func requireManage(t *testing.T, command string, tt pathCase, call func(*UCI, context.Context, ...string) error) {
	t.Helper()

	m := &mockProcessor{out: "ignored output"}
	u := &UCI{utility: m, target: tt.target}

	ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

	err := noPanic(t, func() error { return call(u, ctx, tt.path...) })

	if len(tt.wantErrs) == 0 {
		require.NoError(t, err)
		require.Len(t, m.manageCalls, 1)
		require.Equal(t, command, m.manageCalls[0].command)
		require.Equal(t, tt.wantPath, m.manageCalls[0].path)
		require.Same(t, ctx, m.manageCalls[0].ctx)

		return
	}

	require.Error(t, err)
	requireOnly(t, err, tt.wantErrs...)

	if tt.wantSub != "" {
		require.Contains(t, err.Error(), tt.wantSub)
	}

	require.Empty(t, m.manageCalls)
}

func requireManageTargetsAndFailures(t *testing.T, command string, call func(*UCI, context.Context, ...string) error) {
	t.Helper()

	t.Run("blank target", func(t *testing.T) {
		for _, target := range blankTargets {
			m := &mockProcessor{}
			u := &UCI{utility: m, target: target}

			err := call(u, context.Background(), "lan")

			require.ErrorIs(t, err, ErrInvalidInput, "target %q", target)
			require.Contains(t, err.Error(), "unusable target")
			requireOnly(t, err, ErrInvalidInput)
			require.Empty(t, m.manageCalls)
		}
	})

	t.Run("target is checked before the path", func(t *testing.T) {
		m := &mockProcessor{}
		u := &UCI{utility: m, target: ""}

		err := call(u, context.Background(), "a", "b", "c")

		require.ErrorIs(t, err, ErrInvalidInput)
		require.Contains(t, err.Error(), "unusable target")
	})

	t.Run("processor fails", func(t *testing.T) {
		m := &mockProcessor{err: errProcessor}
		u := &UCI{utility: m, target: "network"}

		err := call(u, context.Background(), "lan")

		require.Error(t, err)
		requireOnly(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, errProcessor)
		require.Len(t, m.manageCalls, 1)
		require.Equal(t, command, m.manageCalls[0].command)
	})

	t.Run("errors of the utility are kept", func(t *testing.T) {
		for _, want := range []error{utility.ErrNotExistingRecord, utility.ErrRejectedOperation, utility.ErrMalformedFile, execution.ErrConnectionImpossible} {
			u := &UCI{utility: &mockProcessor{err: want}, target: "network"}

			err := call(u, context.Background(), "lan")

			requireOnly(t, err, ErrProcessingFailure)
			require.ErrorIs(t, err, want)
		}
	})

	t.Run("path of the caller is not changed", func(t *testing.T) {
		path := make([]string, 1, 2)
		path[0] = "lan"

		m := &mockProcessor{}
		u := &UCI{utility: m, target: "network"}

		require.NoError(t, call(u, context.Background(), path...))
		require.Equal(t, []string{"lan"}, path)
		require.Equal(t, []string{"network", "lan"}, m.manageCalls[0].path)
		require.Equal(t, []string{"lan", ""}, path[:2], "the spare room of the caller must stay untouched")
	})
}

func Test_UCI_CommitContext_Unit(t *testing.T) {
	for _, tt := range pathCases() {
		t.Run(tt.name, func(t *testing.T) {
			requireManage(t, "commit", tt, (*UCI).CommitContext)
		})
	}

	requireManageTargetsAndFailures(t, "commit", (*UCI).CommitContext)
}

func Test_UCI_RevertContext_Unit(t *testing.T) {
	for _, tt := range pathCases() {
		t.Run(tt.name, func(t *testing.T) {
			requireManage(t, "revert", tt, (*UCI).RevertContext)
		})
	}

	requireManageTargetsAndFailures(t, "revert", (*UCI).RevertContext)
}

func Test_UCI_AddContext_Unit(t *testing.T) {
	tests := []struct {
		name string

		target string
		tt     string
		out    string

		want     string
		wantErrs []error
		wantSub  string
		noCall   bool
	}{
		// Valid
		{name: "section name", target: "network", tt: "interface", out: "cfg01e63b\n", want: "cfg01e63b"},
		{name: "section name without a new line", target: "network", tt: "interface", out: "cfg01e63b", want: "cfg01e63b"},
		{name: "section name with spaces around", target: "network", tt: "interface", out: "  cfg01e63b  \n\n", want: "cfg01e63b"},
		{name: "quoted section name", target: "network", tt: "interface", out: "'cfg01e63b'\n", want: "cfg01e63b"},
		{name: "another type", target: "firewall", tt: "rule", out: "cfg0292bd\n", want: "cfg0292bd"},
		{name: "type is not checked here", target: "network", tt: "a b", out: "cfg01e63b", want: "cfg01e63b"},

		// Invalid: target
		{name: "empty target", target: "", tt: "interface", out: "cfg01e63b", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target", noCall: true},
		{name: "whitespace target", target: " \t\n", tt: "interface", out: "cfg01e63b", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target", noCall: true},

		// Invalid: type
		{name: "empty type", target: "network", tt: "", out: "cfg01e63b", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable type", noCall: true},
		{name: "whitespace type", target: "network", tt: " \t\n", out: "cfg01e63b", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable type", noCall: true},
		{name: "target is checked before the type", target: "", tt: "", out: "cfg01e63b", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target", noCall: true},

		// Invalid: result
		{name: "no output", target: "network", tt: "interface", out: "", wantErrs: []error{ErrEmptyResult}, wantSub: "no name received"},
		{name: "whitespace output", target: "network", tt: "interface", out: " \n\t\n", wantErrs: []error{ErrEmptyResult}, wantSub: "no name received"},
		{name: "empty quotes", target: "network", tt: "interface", out: "''\n", wantErrs: []error{ErrEmptyResult}, wantSub: "no name received"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockProcessor{out: tt.out}
			u := &UCI{utility: m, target: tt.target}

			ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

			got := ""
			err := noPanic(t, func() error {
				var err error

				got, err = u.AddContext(ctx, tt.tt)

				return err
			})

			if len(tt.wantErrs) == 0 {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
				require.Len(t, m.createCalls, 1)
				require.Equal(t, tt.target, m.createCalls[0].path)
				require.Equal(t, tt.tt, m.createCalls[0].tt)
				require.Same(t, ctx, m.createCalls[0].ctx)

				return
			}

			require.Error(t, err)
			require.Equal(t, "", got)
			requireOnly(t, err, tt.wantErrs...)
			require.Contains(t, err.Error(), tt.wantSub)

			if tt.noCall {
				require.Empty(t, m.createCalls)
			} else {
				require.Len(t, m.createCalls, 1)
			}
		})
	}

	t.Run("processor fails", func(t *testing.T) {
		m := &mockProcessor{out: "cfg01e63b", err: errProcessor}
		u := &UCI{utility: m, target: "network"}

		got, err := u.AddContext(context.Background(), "interface")

		require.Error(t, err)
		require.Equal(t, "", got)
		requireOnly(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, errProcessor)
	})
}

// ListCase is shared by AddList and DeleteList, because they differ only in
// the command that is sent.
type listCase struct {
	name string

	target string
	path   []string
	value  string

	wantErrs []error
	wantSub  string
}

func listCases() []listCase {
	return []listCase{
		// Valid
		{name: "usual values", target: "network", path: []string{"lan", "dns"}, value: "8.8.8.8"},
		{name: "another target", target: "firewall", path: []string{"@zone[0]", "network"}, value: "wan"},
		{name: "value with spaces", target: "network", path: []string{"lan", "dns"}, value: "a b"},
		{name: "value with spaces around is kept", target: "network", path: []string{"lan", "dns"}, value: "  a  "},
		{name: "value with quotes", target: "network", path: []string{"lan", "dns"}, value: "it's"},
		{name: "value is not checked here", target: "network", path: []string{"lan", "dns"}, value: "a'; reboot #"},

		// Invalid: target
		{name: "empty target", target: "", path: []string{"lan", "dns"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target"},
		{name: "whitespace target", target: " ", path: []string{"lan", "dns"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target"},

		// Invalid: path
		{name: "nil path", target: "network", path: nil, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty path", target: "network", path: []string{}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "one part", target: "network", path: []string{"lan"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "three parts", target: "network", path: []string{"lan", "dns", "x"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},

		// Invalid: value
		{name: "empty value", target: "network", path: []string{"lan", "dns"}, value: "", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable value"},
		{name: "whitespace value", target: "network", path: []string{"lan", "dns"}, value: " \t\n", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable value"},

		// Invalid: order of the checks
		{name: "target is checked before the value", target: "", path: nil, value: "", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target"},
		{name: "value is checked before the path", target: "network", path: nil, value: "", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable value"},
	}
}

func requireList(t *testing.T, command string, call func(*UCI, context.Context, string, ...string) error) {
	t.Helper()

	for _, tt := range listCases() {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockProcessor{out: "ignored output"}
			u := &UCI{utility: m, target: tt.target}

			ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

			err := noPanic(t, func() error { return call(u, ctx, tt.value, tt.path...) })

			if len(tt.wantErrs) == 0 {
				wantPath := append([]string{tt.target}, tt.path...)

				require.NoError(t, err)
				require.Len(t, m.changeCalls, 1)
				require.Equal(t, command, m.changeCalls[0].command)
				require.Equal(t, wantPath, m.changeCalls[0].path)
				require.Equal(t, tt.value, m.changeCalls[0].value)
				require.Same(t, ctx, m.changeCalls[0].ctx)

				return
			}

			require.Error(t, err)
			requireOnly(t, err, tt.wantErrs...)
			require.Contains(t, err.Error(), tt.wantSub)
			require.Empty(t, m.changeCalls)
		})
	}

	t.Run("processor fails", func(t *testing.T) {
		m := &mockProcessor{err: errProcessor}
		u := &UCI{utility: m, target: "network"}

		err := call(u, context.Background(), "x", "lan", "dns")

		require.Error(t, err)
		requireOnly(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, errProcessor)
		require.Len(t, m.changeCalls, 1)
	})

	t.Run("path of the caller is not changed", func(t *testing.T) {
		path := make([]string, 2, 3)
		path[0], path[1] = "lan", "dns"

		m := &mockProcessor{}
		u := &UCI{utility: m, target: "network"}

		require.NoError(t, call(u, context.Background(), "x", path...))
		require.Equal(t, []string{"lan", "dns", ""}, path[:3])
		require.Equal(t, []string{"network", "lan", "dns"}, m.changeCalls[0].path)
	})
}

func Test_UCI_AddListContext_Unit(t *testing.T) {
	requireList(t, "add_list", (*UCI).AddListContext)
}

func Test_UCI_DeleteListContext_Unit(t *testing.T) {
	requireList(t, "del_list", (*UCI).DeleteListContext)
}

func Test_UCI_ShowContext_Unit(t *testing.T) {
	var (
		lan = sec("lan", "interface", opt("proto", "static"), opt("ipaddr", "192.168.1.1"))
		wan = sec("wan", "interface", opt("proto", "dhcp"))
		fw  = sec("cfg1", "zone", opt("name", "lan"))

		both = testLines(
			"network.lan=interface",
			"network.lan.proto='static'",
			"network.lan.ipaddr='192.168.1.1'",
			"network.wan=interface",
			"network.wan.proto='dhcp'",
		)
	)

	tests := []struct {
		name string

		target string
		path   []string
		out    string

		want      []Section
		wantTypes map[string][]string
		wantPath  []string
		wantErrs  []error
		wantSub   string
		noCall    bool
	}{
		// Valid
		{
			name: "whole config", target: "network", out: both,
			want: []Section{lan, wan}, wantTypes: map[string][]string{"interface": {"lan", "wan"}},
			wantPath: []string{"network"},
		},
		{
			name: "empty path", target: "network", path: []string{}, out: both,
			want: []Section{lan, wan}, wantTypes: map[string][]string{"interface": {"lan", "wan"}},
			wantPath: []string{"network"},
		},
		{
			name: "one section", target: "network", path: []string{"lan"}, out: testLines("network.lan=interface", "network.lan.proto='static'", "network.lan.ipaddr='192.168.1.1'"),
			want: []Section{lan}, wantTypes: map[string][]string{"interface": {"lan"}},
			wantPath: []string{"network", "lan"},
		},
		{
			name: "one option", target: "network", path: []string{"lan", "proto"}, out: testLines("network.lan=interface", "network.lan.proto='static'"),
			want: []Section{sec("lan", "interface", opt("proto", "static"))}, wantTypes: map[string][]string{"interface": {"lan"}},
			wantPath: []string{"network", "lan", "proto"},
		},
		{
			name: "another target", target: "firewall", out: testLines("firewall.cfg1=zone", "firewall.cfg1.name='lan'"),
			want: []Section{fw}, wantTypes: map[string][]string{"zone": {"cfg1"}},
			wantPath: []string{"firewall"},
		},
		{
			name: "output with spaces around", target: "network", out: "\n\n" + both + "\n\n",
			want: []Section{lan, wan}, wantTypes: map[string][]string{"interface": {"lan", "wan"}},
			wantPath: []string{"network"},
		},

		// Invalid: target and path
		{name: "empty target", target: "", out: both, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target", noCall: true},
		{name: "whitespace target", target: " \t\n", out: both, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target", noCall: true},
		{name: "three parts", target: "network", path: []string{"a", "b", "c"}, out: both, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path", noCall: true},
		{name: "target is checked before the path", target: "", path: []string{"a", "b", "c"}, out: both, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target", noCall: true},

		// Invalid: result
		{
			name: "no output", target: "network", out: "",
			wantPath: []string{"network"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no entries",
		},
		{
			name: "whitespace output", target: "network", out: " \n\t\n",
			wantPath: []string{"network"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no entries",
		},
		{
			name: "output that is not a config", target: "network", out: "something else",
			wantPath: []string{"network"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no entries",
		},
		{
			name: "output of another config", target: "network", out: both + "\nfirewall.cfg1=zone\nfirewall.cfg1.name='lan'",
			wantPath: []string{"network"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no entries",
		},
		{
			name: "sections without options", target: "network", out: testLines("network.lan=interface", "network.wan=interface"),
			wantPath: []string{"network"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no entries",
		},
		{
			name: "option with a value that is not closed", target: "network", out: testLines("network.lan=interface", "network.lan.proto='static"),
			wantPath: []string{"network"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no entries",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockProcessor{out: tt.out}
			u := &UCI{utility: m, target: tt.target}

			ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

			var got Poly

			err := noPanic(t, func() error {
				var err error

				got, err = u.ShowContext(ctx, tt.path...)

				return err
			})

			if tt.noCall {
				require.Empty(t, m.viewCalls)
			} else {
				require.Len(t, m.viewCalls, 1)
				require.Equal(t, "show", m.viewCalls[0].command)
				require.Equal(t, tt.wantPath, m.viewCalls[0].path)
				require.False(t, m.viewCalls[0].delimit)
				require.Same(t, ctx, m.viewCalls[0].ctx)
			}

			if len(tt.wantErrs) == 0 {
				require.NoError(t, err)

				sections, ok := got.Section()
				require.True(t, ok)
				require.Equal(t, tt.want, sections)

				for ttpe, names := range tt.wantTypes {
					filtered, ok := got.FilterByType(ttpe)
					require.True(t, ok, ttpe)

					var gotNames []string

					for _, s := range filtered {
						gotNames = append(gotNames, s.Name())
					}

					require.Equal(t, names, gotNames, ttpe)
				}

				return
			}

			require.Error(t, err)
			require.Equal(t, Poly{}, got)
			requireOnly(t, err, tt.wantErrs...)
			require.Contains(t, err.Error(), tt.wantSub)
		})
	}

	t.Run("processor fails", func(t *testing.T) {
		m := &mockProcessor{out: both, err: errProcessor}
		u := &UCI{utility: m, target: "network"}

		got, err := u.ShowContext(context.Background())

		require.Error(t, err)
		require.Equal(t, Poly{}, got)
		requireOnly(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, errProcessor)
	})

	t.Run("path of the caller is not changed", func(t *testing.T) {
		path := make([]string, 1, 2)
		path[0] = "lan"

		m := &mockProcessor{out: both}
		u := &UCI{utility: m, target: "network"}

		_, err := u.ShowContext(context.Background(), path...)

		require.NoError(t, err)
		require.Equal(t, []string{"lan", ""}, path[:2])
		require.Equal(t, []string{"network", "lan"}, m.viewCalls[0].path)
	})
}

func Test_UCI_GetContext_Unit(t *testing.T) {
	tests := []struct {
		name string

		target string
		path   []string
		out    string

		want     []string
		wantPath []string
		wantErrs []error
		wantSub  string
		noCall   bool
	}{
		// Valid: type
		{name: "type", target: "network", path: []string{"lan"}, out: "interface\n", want: []string{"interface"}, wantPath: []string{"network", "lan"}},
		{name: "type without a new line", target: "network", path: []string{"lan"}, out: "interface", want: []string{"interface"}, wantPath: []string{"network", "lan"}},
		{name: "type with spaces around", target: "network", path: []string{"lan"}, out: "  interface \n\n", want: []string{"interface"}, wantPath: []string{"network", "lan"}},
		{name: "type with an underscore", target: "network", path: []string{"lan"}, out: "wifi_iface\n", want: []string{"wifi_iface"}, wantPath: []string{"network", "lan"}},

		// Valid: values
		{name: "value", target: "network", path: []string{"lan", "proto"}, out: "static\n", want: []string{"static"}, wantPath: []string{"network", "lan", "proto"}},
		{name: "value that is a number", target: "network", path: []string{"lan", "mtu"}, out: "1500\n", want: []string{"1500"}, wantPath: []string{"network", "lan", "mtu"}},
		{name: "value with dots", target: "network", path: []string{"lan", "ipaddr"}, out: "192.168.1.1\n", want: []string{"192.168.1.1"}, wantPath: []string{"network", "lan", "ipaddr"}},
		{name: "value with spaces inside", target: "network", path: []string{"lan", "name"}, out: "my lan\n", want: []string{"my lan"}, wantPath: []string{"network", "lan", "name"}},
		{name: "list", target: "network", path: []string{"lan", "dns"}, out: "8.8.8.8' '8.8.4.4\n", want: []string{"8.8.8.8", "8.8.4.4"}, wantPath: []string{"network", "lan", "dns"}},
		{name: "list of three", target: "network", path: []string{"lan", "dns"}, out: "a' 'b' 'c\n", want: []string{"a", "b", "c"}, wantPath: []string{"network", "lan", "dns"}},
		{name: "list with quotes around", target: "network", path: []string{"lan", "dns"}, out: "'a' 'b'\n", want: []string{"a", "b"}, wantPath: []string{"network", "lan", "dns"}},
		{name: "value with an escaped quote", target: "network", path: []string{"lan", "name"}, out: `it'\''s` + "\n", want: []string{"it's"}, wantPath: []string{"network", "lan", "name"}},
		{name: "another target", target: "firewall", path: []string{"@zone[0]", "name"}, out: "lan\n", want: []string{"lan"}, wantPath: []string{"firewall", "@zone[0]", "name"}},

		// Invalid: target and path
		{name: "empty target", target: "", path: []string{"lan"}, out: "interface", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target", noCall: true},
		{name: "whitespace target", target: " ", path: []string{"lan"}, out: "interface", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target", noCall: true},
		{name: "nil path", target: "network", path: nil, out: "interface", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path", noCall: true},
		{name: "empty path", target: "network", path: []string{}, out: "interface", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path", noCall: true},
		{name: "three parts", target: "network", path: []string{"a", "b", "c"}, out: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path", noCall: true},
		{name: "target is checked before the path", target: "", path: nil, out: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target", noCall: true},

		// Invalid: type
		{name: "no type", target: "network", path: []string{"lan"}, out: "", wantPath: []string{"network", "lan"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no type"},
		{name: "whitespace type", target: "network", path: []string{"lan"}, out: " \n\t\n", wantPath: []string{"network", "lan"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no type"},
		{name: "two lines for a type", target: "network", path: []string{"lan"}, out: "interface\nother\n", wantPath: []string{"network", "lan"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no type"},
		{name: "type with a space", target: "network", path: []string{"lan"}, out: "inter face\n", wantPath: []string{"network", "lan"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no type"},
		{name: "type with a dash", target: "network", path: []string{"lan"}, out: "inter-face\n", wantPath: []string{"network", "lan"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no type"},
		{name: "quoted type", target: "network", path: []string{"lan"}, out: "'interface'\n", wantPath: []string{"network", "lan"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no type"},

		// Invalid: values
		{name: "no value", target: "network", path: []string{"lan", "proto"}, out: "", wantPath: []string{"network", "lan", "proto"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no value"},
		{name: "whitespace value", target: "network", path: []string{"lan", "proto"}, out: " \n\t\n", wantPath: []string{"network", "lan", "proto"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no value"},
		{name: "empty quotes", target: "network", path: []string{"lan", "proto"}, out: "''\n", wantPath: []string{"network", "lan", "proto"}, wantErrs: []error{ErrEmptyResult}, wantSub: "no value"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockProcessor{out: tt.out}
			u := &UCI{utility: m, target: tt.target}

			ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

			var got []string

			err := noPanic(t, func() error {
				var err error

				got, err = u.GetContext(ctx, tt.path...)

				return err
			})

			if tt.noCall {
				require.Empty(t, m.viewCalls)
			} else {
				require.Len(t, m.viewCalls, 1)
				require.Equal(t, "show", m.viewCalls[0].command)
				require.Equal(t, tt.wantPath, m.viewCalls[0].path)
				require.False(t, m.viewCalls[0].delimit)
				require.Same(t, ctx, m.viewCalls[0].ctx)
			}

			if len(tt.wantErrs) == 0 {
				require.NoError(t, err)
				require.Equal(t, tt.want, got)

				return
			}

			require.Error(t, err)
			require.Nil(t, got)
			requireOnly(t, err, tt.wantErrs...)
			require.Contains(t, err.Error(), tt.wantSub)
		})
	}

	t.Run("processor fails", func(t *testing.T) {
		m := &mockProcessor{out: "interface", err: errProcessor}
		u := &UCI{utility: m, target: "network"}

		got, err := u.GetContext(context.Background(), "lan")

		require.Error(t, err)
		require.Nil(t, got)
		requireOnly(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, errProcessor)
	})

	t.Run("path of the caller is not changed", func(t *testing.T) {
		path := make([]string, 1, 2)
		path[0] = "lan"

		m := &mockProcessor{out: "interface"}
		u := &UCI{utility: m, target: "network"}

		_, err := u.GetContext(context.Background(), path...)

		require.NoError(t, err)
		require.Equal(t, []string{"lan", ""}, path[:2])
		require.Equal(t, []string{"network", "lan"}, m.viewCalls[0].path)
	})
}

func Test_UCI_SetContext_Unit(t *testing.T) {
	tests := []struct {
		name string

		target string
		path   []string
		value  string

		wantPath []string
		wantErrs []error
		wantSub  string
	}{
		// Valid
		{name: "type of a section", target: "network", path: []string{"lan"}, value: "interface", wantPath: []string{"network", "lan"}},
		{name: "option", target: "network", path: []string{"lan", "proto"}, value: "static", wantPath: []string{"network", "lan", "proto"}},
		{name: "another target", target: "firewall", path: []string{"@rule[0]", "name"}, value: "Allow", wantPath: []string{"firewall", "@rule[0]", "name"}},
		{name: "value with spaces", target: "network", path: []string{"lan", "name"}, value: "my lan", wantPath: []string{"network", "lan", "name"}},
		{name: "value with spaces around is kept", target: "network", path: []string{"lan", "name"}, value: "  a  ", wantPath: []string{"network", "lan", "name"}},
		{name: "value with quotes", target: "network", path: []string{"lan", "name"}, value: "it's", wantPath: []string{"network", "lan", "name"}},
		{name: "value is not checked here", target: "network", path: []string{"lan", "name"}, value: "a'; reboot #", wantPath: []string{"network", "lan", "name"}},

		// Invalid: target and path
		{name: "empty target", target: "", path: []string{"lan"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target"},
		{name: "whitespace target", target: " \t\n", path: []string{"lan"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target"},
		{name: "nil path", target: "network", path: nil, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "empty path", target: "network", path: []string{}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "three parts", target: "network", path: []string{"a", "b", "c"}, value: "x", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},

		// Invalid: value
		{name: "empty value", target: "network", path: []string{"lan"}, value: "", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable value"},
		{name: "whitespace value", target: "network", path: []string{"lan"}, value: " \t\n", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable value"},

		// Invalid: order of the checks
		{name: "target is checked before the value", target: "", path: nil, value: "", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target"},
		{name: "value is checked before the path", target: "network", path: nil, value: "", wantErrs: []error{ErrInvalidInput}, wantSub: "unusable value"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockProcessor{out: "ignored output"}
			u := &UCI{utility: m, target: tt.target}

			ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

			err := noPanic(t, func() error { return u.SetContext(ctx, tt.value, tt.path...) })

			if len(tt.wantErrs) == 0 {
				require.NoError(t, err)
				require.Len(t, m.changeCalls, 1)
				require.Equal(t, "set", m.changeCalls[0].command)
				require.Equal(t, tt.wantPath, m.changeCalls[0].path)
				require.Equal(t, tt.value, m.changeCalls[0].value)
				require.Same(t, ctx, m.changeCalls[0].ctx)

				return
			}

			require.Error(t, err)
			requireOnly(t, err, tt.wantErrs...)
			require.Contains(t, err.Error(), tt.wantSub)
			require.Empty(t, m.changeCalls)
		})
	}

	t.Run("processor fails", func(t *testing.T) {
		m := &mockProcessor{err: errProcessor}
		u := &UCI{utility: m, target: "network"}

		err := u.SetContext(context.Background(), "static", "lan", "proto")

		require.Error(t, err)
		requireOnly(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, errProcessor)
		require.Len(t, m.changeCalls, 1)
	})

	t.Run("path of the caller is not changed", func(t *testing.T) {
		path := make([]string, 1, 2)
		path[0] = "lan"

		m := &mockProcessor{}
		u := &UCI{utility: m, target: "network"}

		require.NoError(t, u.SetContext(context.Background(), "interface", path...))
		require.Equal(t, []string{"lan", ""}, path[:2])
		require.Equal(t, []string{"network", "lan"}, m.changeCalls[0].path)
	})
}

func Test_UCI_DeleteContext_Unit(t *testing.T) {
	tests := []struct {
		name string

		target string
		path   []string

		wantPath []string
		wantErrs []error
		wantSub  string
	}{
		// Valid
		{name: "no path", target: "network", path: nil, wantPath: []string{"network"}},
		{name: "empty path", target: "network", path: []string{}, wantPath: []string{"network"}},
		{name: "section", target: "network", path: []string{"lan"}, wantPath: []string{"network", "lan"}},
		{name: "option", target: "network", path: []string{"lan", "proto"}, wantPath: []string{"network", "lan", "proto"}},
		{name: "another target", target: "firewall", path: []string{"@rule[-1]"}, wantPath: []string{"firewall", "@rule[-1]"}},
		{name: "path is not checked here", target: "network", path: []string{"", "a b"}, wantPath: []string{"network", "", "a b"}},

		// Invalid: target and path
		{name: "empty target", target: "", path: []string{"lan"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target"},
		{name: "whitespace target", target: " ", path: []string{"lan"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target"},
		{name: "three parts", target: "network", path: []string{"a", "b", "c"}, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable path"},
		{name: "target is checked before the path", target: "", path: nil, wantErrs: []error{ErrInvalidInput}, wantSub: "unusable target"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockProcessor{out: "ignored output"}
			u := &UCI{utility: m, target: tt.target}

			ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

			err := noPanic(t, func() error { return u.DeleteContext(ctx, tt.path...) })

			if len(tt.wantErrs) == 0 {
				require.NoError(t, err)
				require.Len(t, m.deleteCalls, 1)
				require.Equal(t, tt.wantPath, m.deleteCalls[0].path)
				require.Same(t, ctx, m.deleteCalls[0].ctx)

				return
			}

			require.Error(t, err)
			requireOnly(t, err, tt.wantErrs...)
			require.Contains(t, err.Error(), tt.wantSub)
			require.Empty(t, m.deleteCalls)
		})
	}

	t.Run("processor fails", func(t *testing.T) {
		m := &mockProcessor{err: errProcessor}
		u := &UCI{utility: m, target: "network"}

		err := u.DeleteContext(context.Background(), "lan")

		require.Error(t, err)
		requireOnly(t, err, ErrProcessingFailure)
		require.ErrorIs(t, err, errProcessor)
		require.Len(t, m.deleteCalls, 1)
	})

	t.Run("path of the caller is not changed", func(t *testing.T) {
		path := make([]string, 1, 2)
		path[0] = "lan"

		m := &mockProcessor{}
		u := &UCI{utility: m, target: "network"}

		require.NoError(t, u.DeleteContext(context.Background(), path...))
		require.Equal(t, []string{"lan", ""}, path[:2])
		require.Equal(t, []string{"network", "lan"}, m.deleteCalls[0].path)
	})
}

// A UCI that was not made by New has no processor to use. The zero value is
// what a user gets from a variable that was only declared.
func Test_UCI_Zero_Unit(t *testing.T) {
	var u UCI

	t.Run("blank target is refused before the processor is used", func(t *testing.T) {
		require.NotPanics(t, func() {
			err := u.CommitContext(context.Background())

			require.ErrorIs(t, err, ErrInvalidInput)
		})
	})
}
