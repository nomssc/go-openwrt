package uci

import (
	"context"
	"errors"
	"fastswitch/internal/pkg/go-openwrt/internal/connection"
	"fastswitch/internal/pkg/go-openwrt/uci/internal/conversion"
	"fastswitch/internal/pkg/go-openwrt/uci/internal/models"
	"fastswitch/internal/pkg/go-openwrt/uci/internal/run"
	"testing"

	"github.com/stretchr/testify/require"
)

// sshDefaultOptions mirrors the options NewConnectionSSH is expected to set.
func sshDefaultOptions() []string {
	return []string{
		"-o", "BatchMode=yes",
		"-o", "IdentitiesOnly=yes",
		"-o", "PasswordAuthentication=no",
		"-o", "KbdInteractiveAuthentication=no",
		"-o", "StrictHostKeyChecking=accept-new",
		"-o", "ConnectTimeout=5",
		"-o", "ServerAliveInterval=5",
		"-o", "ServerAliveCountMax=2",
		"-o", "LogLevel=ERROR",
		"-T",
	}
}

// Compile-time checks that the mocks satisfy the interfaces used by UCI.
var (
	_ Runner    = (*mockRunner)(nil)
	_ Connector = (*mockConnector)(nil)
	_ Converter = (*mockConverter)(nil)
)

// ErrMock is the cause injected into mocks to make them fail.
var errMock = errors.New("mock: boom")

// CredsSSH is a typical non-empty credentials list returned by a mocked connector.
var credsSSH = []string{"ssh", "-T", "root@10.0.0.1"}

// ExecCall is a single recorded call of mockRunner.RunContext.
type execCall struct {
	command   string
	arguments []string
}

// Call is a short constructor for execCall.
func call(command string, arguments ...string) execCall {
	return execCall{command: command, arguments: arguments}
}

// MockExecResult is the canned answer of one mockRunner.RunContext call.
type mockExecResult struct {
	output string
	err    error
}

// MockRunner records every call and replays the configured results in order.
// Calls beyond the configured results succeed with an empty output.
type mockRunner struct {
	results []mockExecResult

	calls    []execCall
	contexts []context.Context
}

func (m *mockRunner) RunContext(ctx context.Context, command string, arguments ...string) (string, error) {
	m.contexts = append(m.contexts, ctx)
	m.calls = append(m.calls, execCall{command: command, arguments: append([]string(nil), arguments...)})

	i := len(m.calls) - 1
	if i < len(m.results) {
		return m.results[i].output, m.results[i].err
	}

	return "", nil
}

// MockConnector behaves like ConnectionDefault but is observable and can fail.
// Sanitize wraps the value in angle brackets so that tests can see that the
// value went through the connector.
type mockConnector struct {
	credentials    []string
	credentialsErr error
	sanitizeErr    error
	buildErr       error
	delimit        string

	credentialsCalls int
	sanitized        []string
	remotes          [][]string
	delimitCalls     int
}

func (m *mockConnector) Credentials() ([]string, error) {
	m.credentialsCalls++

	if m.credentialsErr != nil {
		return nil, m.credentialsErr
	}

	return m.credentials, nil
}

func (m *mockConnector) BuildRemote(arguments ...string) ([]string, error) {
	m.remotes = append(m.remotes, append([]string(nil), arguments...))

	if m.buildErr != nil {
		return nil, m.buildErr
	}

	return append([]string(nil), arguments...), nil
}

func (m *mockConnector) Sanitize(value string) (string, error) {
	m.sanitized = append(m.sanitized, value)

	if m.sanitizeErr != nil {
		return "", m.sanitizeErr
	}

	return "<" + value + ">", nil
}

func (m *mockConnector) Delimit() string {
	m.delimitCalls++

	return m.delimit
}

// MockConverter returns the configured results and records the raw inputs.
type mockConverter struct {
	poly      *models.Poly
	polyErr   error
	values    []string
	valuesErr error

	polyInputs   []string
	valuesInputs []string
}

func (m *mockConverter) ToPoly(raw string) (*models.Poly, error) {
	m.polyInputs = append(m.polyInputs, raw)

	return m.poly, m.polyErr
}

func (m *mockConverter) ToType(_ string) ([]string, error) {
	return nil, nil
}

func (m *mockConverter) ToValues(raw string) ([]string, error) {
	m.valuesInputs = append(m.valuesInputs, raw)

	return m.values, m.valuesErr
}

// TestContext returns a context that carries a marker, so that tests can check
// that exactly this context reaches the executor.
type ctxKey struct{}

func testContext() context.Context {
	return context.WithValue(context.Background(), ctxKey{}, "marker")
}

// NewMockedUCI builds a UCI whose collaborators are all mocks.
func newMockedUCI(target string, autocommit bool, exec *mockRunner, conn *mockConnector, conv *mockConverter) *UCI {
	return &UCI{
		run:        exec,
		connection: conn,
		conversion: conv,

		autocommit: autocommit,

		binary: "uci",
		target: target,
	}
}

// RequireErrs asserts that err is nil when want is empty, otherwise that err
// matches every error in want.
func requireErrs(t *testing.T, err error, want []error) {
	t.Helper()

	if len(want) == 0 {
		require.NoError(t, err)

		return
	}

	for _, w := range want {
		require.ErrorIs(t, err, w)
	}
}

// RequireContexts asserts that every recorded executor call received ctx.
func requireContexts(t *testing.T, ctx context.Context, exec *mockRunner) {
	t.Helper()

	for _, got := range exec.contexts {
		require.Equal(t, ctx, got)
	}
}

func Test_New_Unit(t *testing.T) {
	defaultConn := NewConnectionDefault()
	sshConn := NewConnectionSSH("root", "192.168.1.1", 22, "/k")

	tests := []struct {
		name      string
		target    string
		conn      Connector
		config    Config
		wantPanic error
	}{
		// Valid
		{name: "default connection", target: "network", conn: defaultConn},
		{name: "ssh connection", target: "network", conn: sshConn},
		{name: "target with underscore and digits", target: "my_cfg1", conn: defaultConn},
		{name: "commit automatically", target: "network", conn: defaultConn, config: Config{CommitAutomatically: true}},
		{name: "trust files", target: "network", conn: defaultConn, config: Config{TrustFiles: true}},
		{name: "commit automatically and trust files", target: "network", conn: sshConn, config: Config{CommitAutomatically: true, TrustFiles: true}},

		// Invalid: connection
		{name: "nil connection", target: "network", conn: nil, wantPanic: ErrInvalidConnection},
		{name: "unsupported connection type", target: "network", conn: &mockConnector{}, wantPanic: ErrInvalidConnection},
		{name: "invalid connection wins over invalid target", target: "", conn: &mockConnector{}, wantPanic: ErrInvalidConnection},

		// Invalid: target
		{name: "empty target", target: "", conn: defaultConn, wantPanic: ErrInvalidTarget},
		{name: "whitespace target", target: " ", conn: defaultConn, wantPanic: ErrInvalidTarget},
		{name: "target with dash", target: "net-work", conn: defaultConn, wantPanic: ErrInvalidTarget},
		{name: "target with space", target: "net work", conn: defaultConn, wantPanic: ErrInvalidTarget},
		{name: "target with dot", target: "network.lan", conn: defaultConn, wantPanic: ErrInvalidTarget},
		{name: "target with at sign", target: "@network", conn: defaultConn, wantPanic: ErrInvalidTarget},
		{name: "target with non-ascii", target: "réseau", conn: defaultConn, wantPanic: ErrInvalidTarget},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantPanic != nil {
				require.PanicsWithValue(t, tt.wantPanic, func() {
					New(tt.target, tt.conn, tt.config)
				})

				return
			}

			got := New(tt.target, tt.conn, tt.config)

			require.NotNil(t, got)
			require.Equal(t, tt.conn, got.connection)
			require.Equal(t, run.New(), got.run)
			require.Equal(t, conversion.New(tt.config.TrustFiles), got.conversion)
			require.Equal(t, tt.config.CommitAutomatically, got.autocommit)
			require.Equal(t, "uci", got.binary)
			require.Equal(t, tt.target, got.target)
		})
	}
}

func Test_UCI_CommitContext_Unit(t *testing.T) {
	tests := []struct {
		name        string
		target      string
		autocommit  bool
		conn        *mockConnector
		exec        *mockRunner
		wantRemotes [][]string
		wantCalls   []execCall
		wantErrs    []error
	}{
		// Valid
		{
			name:        "without credentials",
			target:      "network",
			conn:        &mockConnector{},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "commit", "network"}},
			wantCalls:   []execCall{call("uci", "commit", "network")},
		},
		{
			name:        "with credentials",
			target:      "network",
			conn:        &mockConnector{credentials: credsSSH},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "commit", "network"}},
			wantCalls:   []execCall{call("ssh", "-T", "root@10.0.0.1", "uci", "commit", "network")},
		},
		{
			name:        "another target",
			target:      "firewall",
			conn:        &mockConnector{},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "commit", "firewall"}},
			wantCalls:   []execCall{call("uci", "commit", "firewall")},
		},
		{
			name:        "autocommit does not commit twice",
			target:      "network",
			autocommit:  true,
			conn:        &mockConnector{},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "commit", "network"}},
			wantCalls:   []execCall{call("uci", "commit", "network")},
		},
		{
			name:        "output of the command is ignored",
			target:      "network",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{output: "ignored"}}},
			wantRemotes: [][]string{{"uci", "commit", "network"}},
			wantCalls:   []execCall{call("uci", "commit", "network")},
		},

		// Invalid
		{
			name:     "credentials fail",
			target:   "network",
			conn:     &mockConnector{credentialsErr: errMock},
			exec:     &mockRunner{},
			wantErrs: []error{ErrFailedConnecting, errMock},
		},
		{
			name:        "building the remote fails",
			target:      "network",
			conn:        &mockConnector{buildErr: errMock},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "commit", "network"}},
			wantErrs:    []error{ErrFailedConnecting, errMock},
		},
		{
			name:        "execution fails",
			target:      "network",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantRemotes: [][]string{{"uci", "commit", "network"}},
			wantCalls:   []execCall{call("uci", "commit", "network")},
			wantErrs:    []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newMockedUCI(tt.target, tt.autocommit, tt.exec, tt.conn, &mockConverter{})

			err := u.CommitContext(ctx)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.wantRemotes, tt.conn.remotes)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_RevertContext_Unit(t *testing.T) {
	tests := []struct {
		name        string
		target      string
		autocommit  bool
		conn        *mockConnector
		exec        *mockRunner
		wantRemotes [][]string
		wantCalls   []execCall
		wantErrs    []error
	}{
		// Valid
		{
			name:        "without credentials",
			target:      "network",
			conn:        &mockConnector{},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "revert", "network"}},
			wantCalls:   []execCall{call("uci", "revert", "network")},
		},
		{
			name:        "with credentials",
			target:      "network",
			conn:        &mockConnector{credentials: credsSSH},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "revert", "network"}},
			wantCalls:   []execCall{call("ssh", "-T", "root@10.0.0.1", "uci", "revert", "network")},
		},
		{
			name:        "another target",
			target:      "firewall",
			conn:        &mockConnector{},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "revert", "firewall"}},
			wantCalls:   []execCall{call("uci", "revert", "firewall")},
		},
		{
			name:        "autocommit does not commit after revert",
			target:      "network",
			autocommit:  true,
			conn:        &mockConnector{},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "revert", "network"}},
			wantCalls:   []execCall{call("uci", "revert", "network")},
		},
		{
			name:        "output of the command is ignored",
			target:      "network",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{output: "ignored"}}},
			wantRemotes: [][]string{{"uci", "revert", "network"}},
			wantCalls:   []execCall{call("uci", "revert", "network")},
		},

		// Invalid
		{
			name:     "credentials fail",
			target:   "network",
			conn:     &mockConnector{credentialsErr: errMock},
			exec:     &mockRunner{},
			wantErrs: []error{ErrFailedConnecting, errMock},
		},
		{
			name:        "building the remote fails",
			target:      "network",
			conn:        &mockConnector{buildErr: errMock},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "revert", "network"}},
			wantErrs:    []error{ErrFailedConnecting, errMock},
		},
		{
			name:        "execution fails",
			target:      "network",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantRemotes: [][]string{{"uci", "revert", "network"}},
			wantCalls:   []execCall{call("uci", "revert", "network")},
			wantErrs:    []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newMockedUCI(tt.target, tt.autocommit, tt.exec, tt.conn, &mockConverter{})

			err := u.RevertContext(ctx)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.wantRemotes, tt.conn.remotes)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_AddContext_Unit(t *testing.T) {
	tests := []struct {
		name        string
		ctype       string
		autocommit  bool
		conn        *mockConnector
		exec        *mockRunner
		conv        *mockConverter
		want        string
		wantRemotes [][]string
		wantCalls   []execCall
		wantRaw     []string
		wantErrs    []error
	}{
		// Valid
		{
			name:        "adds an anonymous section",
			ctype:       "interface",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{output: "cfg0292bd"}}},
			conv:        &mockConverter{values: []string{"cfg0292bd"}},
			want:        "cfg0292bd",
			wantRemotes: [][]string{{"uci", "add", "network", "interface"}},
			wantCalls:   []execCall{call("uci", "add", "network", "interface")},
			wantRaw:     []string{"cfg0292bd"},
		},
		{
			name:        "with credentials",
			ctype:       "interface",
			conn:        &mockConnector{credentials: credsSSH},
			exec:        &mockRunner{results: []mockExecResult{{output: "cfg1"}}},
			conv:        &mockConverter{values: []string{"cfg1"}},
			want:        "cfg1",
			wantRemotes: [][]string{{"uci", "add", "network", "interface"}},
			wantCalls:   []execCall{call("ssh", "-T", "root@10.0.0.1", "uci", "add", "network", "interface")},
			wantRaw:     []string{"cfg1"},
		},
		{
			name:        "type with underscore and digits",
			ctype:       "wifi_iface2",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{output: "cfg1"}}},
			conv:        &mockConverter{values: []string{"cfg1"}},
			want:        "cfg1",
			wantRemotes: [][]string{{"uci", "add", "network", "wifi_iface2"}},
			wantCalls:   []execCall{call("uci", "add", "network", "wifi_iface2")},
			wantRaw:     []string{"cfg1"},
		},
		{
			name:        "returns the first converted value",
			ctype:       "interface",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{output: "a b"}}},
			conv:        &mockConverter{values: []string{"a", "b"}},
			want:        "a",
			wantRemotes: [][]string{{"uci", "add", "network", "interface"}},
			wantCalls:   []execCall{call("uci", "add", "network", "interface")},
			wantRaw:     []string{"a b"},
		},
		{
			name:        "raw output reaches the converter untouched",
			ctype:       "interface",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{output: " cfg1\n"}}},
			conv:        &mockConverter{values: []string{"cfg1"}},
			want:        "cfg1",
			wantRemotes: [][]string{{"uci", "add", "network", "interface"}},
			wantCalls:   []execCall{call("uci", "add", "network", "interface")},
			wantRaw:     []string{" cfg1\n"},
		},
		{
			name:       "autocommit commits after adding",
			ctype:      "interface",
			autocommit: true,
			conn:       &mockConnector{},
			exec:       &mockRunner{results: []mockExecResult{{output: "cfg1"}, {}}},
			conv:       &mockConverter{values: []string{"cfg1"}},
			want:       "cfg1",
			wantRemotes: [][]string{
				{"uci", "add", "network", "interface"},
				{"uci", "commit", "network"},
			},
			wantCalls: []execCall{
				call("uci", "add", "network", "interface"),
				call("uci", "commit", "network"),
			},
			wantRaw: []string{"cfg1"},
		},

		// Invalid: type
		{name: "empty type", ctype: "", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidType}},
		{name: "whitespace type", ctype: " ", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidType}},
		{name: "type with dash", ctype: "wifi-iface", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidType}},
		{name: "type with space", ctype: "wifi iface", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidType}},
		{name: "type with dot", ctype: "wifi.iface", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidType}},
		{name: "type with trailing newline", ctype: "interface\n", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidType}},
		{
			name:       "forbidden type with autocommit does nothing",
			ctype:      "wifi-iface",
			autocommit: true,
			conn:       &mockConnector{},
			exec:       &mockRunner{},
			conv:       &mockConverter{},
			wantErrs:   []error{ErrForbidType},
		},

		// Invalid: collaborators
		{
			name:     "credentials fail",
			ctype:    "interface",
			conn:     &mockConnector{credentialsErr: errMock},
			exec:     &mockRunner{},
			conv:     &mockConverter{},
			wantErrs: []error{ErrFailedConnecting, errMock},
		},
		{
			name:        "building the remote fails",
			ctype:       "interface",
			conn:        &mockConnector{buildErr: errMock},
			exec:        &mockRunner{},
			conv:        &mockConverter{},
			wantRemotes: [][]string{{"uci", "add", "network", "interface"}},
			wantErrs:    []error{ErrFailedConnecting, errMock},
		},
		{
			name:        "execution fails",
			ctype:       "interface",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{err: errMock}}},
			conv:        &mockConverter{},
			wantRemotes: [][]string{{"uci", "add", "network", "interface"}},
			wantCalls:   []execCall{call("uci", "add", "network", "interface")},
			wantErrs:    []error{ErrFailedRunning, errMock},
		},
		{
			name:        "conversion fails",
			ctype:       "interface",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{output: "garbage"}}},
			conv:        &mockConverter{valuesErr: errMock},
			wantRemotes: [][]string{{"uci", "add", "network", "interface"}},
			wantCalls:   []execCall{call("uci", "add", "network", "interface")},
			wantRaw:     []string{"garbage"},
			wantErrs:    []error{ErrFailedConverting, errMock},
		},
		{
			name:        "conversion fails with autocommit and does not commit",
			ctype:       "interface",
			autocommit:  true,
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{output: "garbage"}}},
			conv:        &mockConverter{valuesErr: errMock},
			wantRemotes: [][]string{{"uci", "add", "network", "interface"}},
			wantCalls:   []execCall{call("uci", "add", "network", "interface")},
			wantRaw:     []string{"garbage"},
			wantErrs:    []error{ErrFailedConverting, errMock},
		},
		{
			name:       "commit fails after adding",
			ctype:      "interface",
			autocommit: true,
			conn:       &mockConnector{},
			exec:       &mockRunner{results: []mockExecResult{{output: "cfg1"}, {err: errMock}}},
			conv:       &mockConverter{values: []string{"cfg1"}},
			wantRemotes: [][]string{
				{"uci", "add", "network", "interface"},
				{"uci", "commit", "network"},
			},
			wantCalls: []execCall{
				call("uci", "add", "network", "interface"),
				call("uci", "commit", "network"),
			},
			wantRaw:  []string{"cfg1"},
			wantErrs: []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newMockedUCI("network", tt.autocommit, tt.exec, tt.conn, tt.conv)

			got, err := u.AddContext(ctx, tt.ctype)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.wantRemotes, tt.conn.remotes)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			require.Equal(t, tt.wantRaw, tt.conv.valuesInputs)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_AddListContext_Unit(t *testing.T) {
	tests := []struct {
		name          string
		component     string
		option        string
		value         string
		autocommit    bool
		conn          *mockConnector
		exec          *mockRunner
		wantSanitized []string
		wantRemotes   [][]string
		wantCalls     []execCall
		wantErrs      []error
	}{
		// Valid
		{
			name:          "adds a value",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			conn:          &mockConnector{},
			exec:          &mockRunner{},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes:   [][]string{{"uci", "add_list", "network.lan.dns=<8.8.8.8>"}},
			wantCalls:     []execCall{call("uci", "add_list", "network.lan.dns=<8.8.8.8>")},
		},
		{
			name:          "with credentials",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			conn:          &mockConnector{credentials: credsSSH},
			exec:          &mockRunner{},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes:   [][]string{{"uci", "add_list", "network.lan.dns=<8.8.8.8>"}},
			wantCalls:     []execCall{call("ssh", "-T", "root@10.0.0.1", "uci", "add_list", "network.lan.dns=<8.8.8.8>")},
		},
		{
			name:          "anonymous section",
			component:     "@rule[0]",
			option:        "src",
			value:         "wan",
			conn:          &mockConnector{},
			exec:          &mockRunner{},
			wantSanitized: []string{"wan"},
			wantRemotes:   [][]string{{"uci", "add_list", "network.@rule[0].src=<wan>"}},
			wantCalls:     []execCall{call("uci", "add_list", "network.@rule[0].src=<wan>")},
		},
		{
			name:          "value is not trimmed",
			component:     "lan",
			option:        "dns",
			value:         "  a b  ",
			conn:          &mockConnector{},
			exec:          &mockRunner{},
			wantSanitized: []string{"  a b  "},
			wantRemotes:   [][]string{{"uci", "add_list", "network.lan.dns=<  a b  >"}},
			wantCalls:     []execCall{call("uci", "add_list", "network.lan.dns=<  a b  >")},
		},
		{
			name:          "value with a quote reaches the connector raw",
			component:     "lan",
			option:        "dns",
			value:         "it's",
			conn:          &mockConnector{},
			exec:          &mockRunner{},
			wantSanitized: []string{"it's"},
			wantRemotes:   [][]string{{"uci", "add_list", "network.lan.dns=<it's>"}},
			wantCalls:     []execCall{call("uci", "add_list", "network.lan.dns=<it's>")},
		},
		{
			name:          "autocommit commits after adding",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			autocommit:    true,
			conn:          &mockConnector{},
			exec:          &mockRunner{results: []mockExecResult{{}, {}}},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes: [][]string{
				{"uci", "add_list", "network.lan.dns=<8.8.8.8>"},
				{"uci", "commit", "network"},
			},
			wantCalls: []execCall{
				call("uci", "add_list", "network.lan.dns=<8.8.8.8>"),
				call("uci", "commit", "network"),
			},
		},

		// Invalid: path
		{name: "empty component", component: "", option: "dns", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "component with dash", component: "la-n", option: "dns", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "component with space", component: "la n", option: "dns", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "broken anonymous component", component: "@rule[x]", option: "dns", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "empty option", component: "lan", option: "", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "option with dash", component: "lan", option: "d-ns", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "option with dot", component: "lan", option: "d.ns", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "forbidden path with autocommit does nothing", component: "la-n", option: "dns", value: "v", autocommit: true, conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},

		// Invalid: value
		{name: "empty value", component: "lan", option: "dns", value: "", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidValue}},
		{name: "whitespace value", component: "lan", option: "dns", value: " \t\n", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidValue}},
		{name: "forbidden path wins over empty value", component: "la-n", option: "dns", value: "", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},

		// Invalid: collaborators
		{
			name:      "credentials fail",
			component: "lan",
			option:    "dns",
			value:     "8.8.8.8",
			conn:      &mockConnector{credentialsErr: errMock},
			exec:      &mockRunner{},
			wantErrs:  []error{ErrFailedConnecting, errMock},
		},
		{
			name:          "sanitizing fails",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			conn:          &mockConnector{sanitizeErr: errMock},
			exec:          &mockRunner{},
			wantSanitized: []string{"8.8.8.8"},
			wantErrs:      []error{ErrFailedConnecting, errMock},
		},
		{
			name:          "building the remote fails",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			conn:          &mockConnector{buildErr: errMock},
			exec:          &mockRunner{},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes:   [][]string{{"uci", "add_list", "network.lan.dns=<8.8.8.8>"}},
			wantErrs:      []error{ErrFailedConnecting, errMock},
		},
		{
			name:          "execution fails",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			conn:          &mockConnector{},
			exec:          &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes:   [][]string{{"uci", "add_list", "network.lan.dns=<8.8.8.8>"}},
			wantCalls:     []execCall{call("uci", "add_list", "network.lan.dns=<8.8.8.8>")},
			wantErrs:      []error{ErrFailedRunning, errMock},
		},
		{
			name:          "execution fails with autocommit and does not commit",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			autocommit:    true,
			conn:          &mockConnector{},
			exec:          &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes:   [][]string{{"uci", "add_list", "network.lan.dns=<8.8.8.8>"}},
			wantCalls:     []execCall{call("uci", "add_list", "network.lan.dns=<8.8.8.8>")},
			wantErrs:      []error{ErrFailedRunning, errMock},
		},
		{
			name:          "commit fails after adding",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			autocommit:    true,
			conn:          &mockConnector{},
			exec:          &mockRunner{results: []mockExecResult{{}, {err: errMock}}},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes: [][]string{
				{"uci", "add_list", "network.lan.dns=<8.8.8.8>"},
				{"uci", "commit", "network"},
			},
			wantCalls: []execCall{
				call("uci", "add_list", "network.lan.dns=<8.8.8.8>"),
				call("uci", "commit", "network"),
			},
			wantErrs: []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newMockedUCI("network", tt.autocommit, tt.exec, tt.conn, &mockConverter{})

			err := u.AddListContext(ctx, tt.component, tt.option, tt.value)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.wantSanitized, tt.conn.sanitized)
			require.Equal(t, tt.wantRemotes, tt.conn.remotes)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_DeleteListContext_Unit(t *testing.T) {
	tests := []struct {
		name          string
		component     string
		option        string
		value         string
		autocommit    bool
		conn          *mockConnector
		exec          *mockRunner
		wantSanitized []string
		wantRemotes   [][]string
		wantCalls     []execCall
		wantErrs      []error
	}{
		// Valid
		{
			name:          "deletes a value",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			conn:          &mockConnector{},
			exec:          &mockRunner{},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes:   [][]string{{"uci", "del_list", "network.lan.dns=<8.8.8.8>"}},
			wantCalls:     []execCall{call("uci", "del_list", "network.lan.dns=<8.8.8.8>")},
		},
		{
			name:          "with credentials",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			conn:          &mockConnector{credentials: credsSSH},
			exec:          &mockRunner{},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes:   [][]string{{"uci", "del_list", "network.lan.dns=<8.8.8.8>"}},
			wantCalls:     []execCall{call("ssh", "-T", "root@10.0.0.1", "uci", "del_list", "network.lan.dns=<8.8.8.8>")},
		},
		{
			name:          "anonymous section",
			component:     "@rule[0]",
			option:        "src",
			value:         "wan",
			conn:          &mockConnector{},
			exec:          &mockRunner{},
			wantSanitized: []string{"wan"},
			wantRemotes:   [][]string{{"uci", "del_list", "network.@rule[0].src=<wan>"}},
			wantCalls:     []execCall{call("uci", "del_list", "network.@rule[0].src=<wan>")},
		},
		{
			name:          "value is not trimmed",
			component:     "lan",
			option:        "dns",
			value:         "  a b  ",
			conn:          &mockConnector{},
			exec:          &mockRunner{},
			wantSanitized: []string{"  a b  "},
			wantRemotes:   [][]string{{"uci", "del_list", "network.lan.dns=<  a b  >"}},
			wantCalls:     []execCall{call("uci", "del_list", "network.lan.dns=<  a b  >")},
		},
		{
			name:          "value with a quote reaches the connector raw",
			component:     "lan",
			option:        "dns",
			value:         "it's",
			conn:          &mockConnector{},
			exec:          &mockRunner{},
			wantSanitized: []string{"it's"},
			wantRemotes:   [][]string{{"uci", "del_list", "network.lan.dns=<it's>"}},
			wantCalls:     []execCall{call("uci", "del_list", "network.lan.dns=<it's>")},
		},
		{
			name:          "autocommit commits after deleting",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			autocommit:    true,
			conn:          &mockConnector{},
			exec:          &mockRunner{results: []mockExecResult{{}, {}}},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes: [][]string{
				{"uci", "del_list", "network.lan.dns=<8.8.8.8>"},
				{"uci", "commit", "network"},
			},
			wantCalls: []execCall{
				call("uci", "del_list", "network.lan.dns=<8.8.8.8>"),
				call("uci", "commit", "network"),
			},
		},

		// Invalid: path
		{name: "empty component", component: "", option: "dns", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "component with dash", component: "la-n", option: "dns", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "component with space", component: "la n", option: "dns", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "broken anonymous component", component: "@rule[x]", option: "dns", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "empty option", component: "lan", option: "", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "option with dash", component: "lan", option: "d-ns", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "option with dot", component: "lan", option: "d.ns", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "forbidden path with autocommit does nothing", component: "la-n", option: "dns", value: "v", autocommit: true, conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},

		// Invalid: value
		{name: "empty value", component: "lan", option: "dns", value: "", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidValue}},
		{name: "whitespace value", component: "lan", option: "dns", value: " \t\n", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidValue}},
		{name: "forbidden path wins over empty value", component: "la-n", option: "dns", value: "", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},

		// Invalid: collaborators
		{
			name:      "credentials fail",
			component: "lan",
			option:    "dns",
			value:     "8.8.8.8",
			conn:      &mockConnector{credentialsErr: errMock},
			exec:      &mockRunner{},
			wantErrs:  []error{ErrFailedConnecting, errMock},
		},
		{
			name:          "sanitizing fails",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			conn:          &mockConnector{sanitizeErr: errMock},
			exec:          &mockRunner{},
			wantSanitized: []string{"8.8.8.8"},
			wantErrs:      []error{ErrFailedConnecting, errMock},
		},
		{
			name:          "building the remote fails",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			conn:          &mockConnector{buildErr: errMock},
			exec:          &mockRunner{},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes:   [][]string{{"uci", "del_list", "network.lan.dns=<8.8.8.8>"}},
			wantErrs:      []error{ErrFailedConnecting, errMock},
		},
		{
			name:          "execution fails",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			conn:          &mockConnector{},
			exec:          &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes:   [][]string{{"uci", "del_list", "network.lan.dns=<8.8.8.8>"}},
			wantCalls:     []execCall{call("uci", "del_list", "network.lan.dns=<8.8.8.8>")},
			wantErrs:      []error{ErrFailedRunning, errMock},
		},
		{
			name:          "execution fails with autocommit and does not commit",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			autocommit:    true,
			conn:          &mockConnector{},
			exec:          &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes:   [][]string{{"uci", "del_list", "network.lan.dns=<8.8.8.8>"}},
			wantCalls:     []execCall{call("uci", "del_list", "network.lan.dns=<8.8.8.8>")},
			wantErrs:      []error{ErrFailedRunning, errMock},
		},
		{
			name:          "commit fails after deleting",
			component:     "lan",
			option:        "dns",
			value:         "8.8.8.8",
			autocommit:    true,
			conn:          &mockConnector{},
			exec:          &mockRunner{results: []mockExecResult{{}, {err: errMock}}},
			wantSanitized: []string{"8.8.8.8"},
			wantRemotes: [][]string{
				{"uci", "del_list", "network.lan.dns=<8.8.8.8>"},
				{"uci", "commit", "network"},
			},
			wantCalls: []execCall{
				call("uci", "del_list", "network.lan.dns=<8.8.8.8>"),
				call("uci", "commit", "network"),
			},
			wantErrs: []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newMockedUCI("network", tt.autocommit, tt.exec, tt.conn, &mockConverter{})

			err := u.DeleteListContext(ctx, tt.component, tt.option, tt.value)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.wantSanitized, tt.conn.sanitized)
			require.Equal(t, tt.wantRemotes, tt.conn.remotes)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_ShowContext_Unit(t *testing.T) {
	poly := models.NewPoly()

	tests := []struct {
		name        string
		conn        *mockConnector
		exec        *mockRunner
		conv        *mockConverter
		want        *models.Poly
		wantRemotes [][]string
		wantCalls   []execCall
		wantRaw     []string
		wantErrs    []error
	}{
		// Valid
		{
			name:        "shows the configuration",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{output: "network.lan=interface"}}},
			conv:        &mockConverter{poly: poly},
			want:        poly,
			wantRemotes: [][]string{{"uci", "show", "network"}},
			wantCalls:   []execCall{call("uci", "show", "network")},
			wantRaw:     []string{"network.lan=interface"},
		},
		{
			name:        "with credentials",
			conn:        &mockConnector{credentials: credsSSH},
			exec:        &mockRunner{results: []mockExecResult{{output: "out"}}},
			conv:        &mockConverter{poly: poly},
			want:        poly,
			wantRemotes: [][]string{{"uci", "show", "network"}},
			wantCalls:   []execCall{call("ssh", "-T", "root@10.0.0.1", "uci", "show", "network")},
			wantRaw:     []string{"out"},
		},
		{
			name:        "raw output reaches the converter untouched",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{output: "\n  a=b  \n"}}},
			conv:        &mockConverter{poly: poly},
			want:        poly,
			wantRemotes: [][]string{{"uci", "show", "network"}},
			wantCalls:   []execCall{call("uci", "show", "network")},
			wantRaw:     []string{"\n  a=b  \n"},
		},

		// Invalid
		{
			name:     "credentials fail",
			conn:     &mockConnector{credentialsErr: errMock},
			exec:     &mockRunner{},
			conv:     &mockConverter{},
			wantErrs: []error{ErrFailedConnecting, errMock},
		},
		{
			name:        "building the remote fails",
			conn:        &mockConnector{buildErr: errMock},
			exec:        &mockRunner{},
			conv:        &mockConverter{},
			wantRemotes: [][]string{{"uci", "show", "network"}},
			wantErrs:    []error{ErrFailedConnecting, errMock},
		},
		{
			name:        "execution fails",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{err: errMock}}},
			conv:        &mockConverter{poly: poly},
			wantRemotes: [][]string{{"uci", "show", "network"}},
			wantCalls:   []execCall{call("uci", "show", "network")},
			wantErrs:    []error{ErrFailedRunning, errMock},
		},
		{
			name:        "conversion fails",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{output: "garbage"}}},
			conv:        &mockConverter{polyErr: errMock},
			wantRemotes: [][]string{{"uci", "show", "network"}},
			wantCalls:   []execCall{call("uci", "show", "network")},
			wantRaw:     []string{"garbage"},
			wantErrs:    []error{ErrFailedConverting, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newMockedUCI("network", false, tt.exec, tt.conn, tt.conv)

			got, err := u.ShowContext(ctx)

			requireErrs(t, err, tt.wantErrs)

			if tt.want != nil {
				require.Same(t, tt.want, got)
			} else {
				require.Nil(t, got)
			}

			require.Equal(t, tt.wantRemotes, tt.conn.remotes)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			require.Equal(t, tt.wantRaw, tt.conv.polyInputs)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_GetContext_Unit(t *testing.T) {
	tests := []struct {
		name             string
		component        string
		option           string
		conn             *mockConnector
		exec             *mockRunner
		conv             *mockConverter
		want             []string
		wantRemotes      [][]string
		wantDelimitCalls int
		wantCalls        []execCall
		wantRaw          []string
		wantErrs         []error
	}{
		// Valid
		{
			name:             "gets a single value",
			component:        "lan",
			option:           "proto",
			conn:             &mockConnector{delimit: "<DELIM>"},
			exec:             &mockRunner{results: []mockExecResult{{output: "'static'"}}},
			conv:             &mockConverter{values: []string{"static"}},
			want:             []string{"static"},
			wantRemotes:      [][]string{{"uci", "-d", "<DELIM>", "get", "network.lan.proto"}},
			wantDelimitCalls: 1,
			wantCalls:        []execCall{call("uci", "-d", "<DELIM>", "get", "network.lan.proto")},
			wantRaw:          []string{"'static'"},
		},
		{
			name:             "gets several values",
			component:        "lan",
			option:           "dns",
			conn:             &mockConnector{delimit: "<DELIM>"},
			exec:             &mockRunner{results: []mockExecResult{{output: "'8.8.8.8' '8.8.4.4'"}}},
			conv:             &mockConverter{values: []string{"8.8.8.8", "8.8.4.4"}},
			want:             []string{"8.8.8.8", "8.8.4.4"},
			wantRemotes:      [][]string{{"uci", "-d", "<DELIM>", "get", "network.lan.dns"}},
			wantDelimitCalls: 1,
			wantCalls:        []execCall{call("uci", "-d", "<DELIM>", "get", "network.lan.dns")},
			wantRaw:          []string{"'8.8.8.8' '8.8.4.4'"},
		},
		{
			name:             "with credentials",
			component:        "lan",
			option:           "proto",
			conn:             &mockConnector{credentials: credsSSH, delimit: "<DELIM>"},
			exec:             &mockRunner{results: []mockExecResult{{output: "out"}}},
			conv:             &mockConverter{values: []string{"static"}},
			want:             []string{"static"},
			wantRemotes:      [][]string{{"uci", "-d", "<DELIM>", "get", "network.lan.proto"}},
			wantDelimitCalls: 1,
			wantCalls:        []execCall{call("ssh", "-T", "root@10.0.0.1", "uci", "-d", "<DELIM>", "get", "network.lan.proto")},
			wantRaw:          []string{"out"},
		},
		{
			name:             "anonymous section",
			component:        "@rule[0]",
			option:           "name",
			conn:             &mockConnector{delimit: "<DELIM>"},
			exec:             &mockRunner{results: []mockExecResult{{output: "'Allow'"}}},
			conv:             &mockConverter{values: []string{"Allow"}},
			want:             []string{"Allow"},
			wantRemotes:      [][]string{{"uci", "-d", "<DELIM>", "get", "network.@rule[0].name"}},
			wantDelimitCalls: 1,
			wantCalls:        []execCall{call("uci", "-d", "<DELIM>", "get", "network.@rule[0].name")},
			wantRaw:          []string{"'Allow'"},
		},
		{
			name:             "raw output reaches the converter untouched",
			component:        "lan",
			option:           "proto",
			conn:             &mockConnector{delimit: "<DELIM>"},
			exec:             &mockRunner{results: []mockExecResult{{output: "\n 'static' \n"}}},
			conv:             &mockConverter{values: []string{"static"}},
			want:             []string{"static"},
			wantRemotes:      [][]string{{"uci", "-d", "<DELIM>", "get", "network.lan.proto"}},
			wantDelimitCalls: 1,
			wantCalls:        []execCall{call("uci", "-d", "<DELIM>", "get", "network.lan.proto")},
			wantRaw:          []string{"\n 'static' \n"},
		},

		// Invalid: path
		{name: "empty component", component: "", option: "proto", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidPath}},
		{name: "component with dash", component: "la-n", option: "proto", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidPath}},
		{name: "component with space", component: "la n", option: "proto", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidPath}},
		{name: "broken anonymous component", component: "@rule[x]", option: "proto", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidPath}},
		{name: "empty option", component: "lan", option: "", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidPath}},
		{name: "option with dash", component: "lan", option: "pr-oto", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidPath}},
		{name: "option with dot", component: "lan", option: "pr.oto", conn: &mockConnector{}, exec: &mockRunner{}, conv: &mockConverter{}, wantErrs: []error{ErrForbidPath}},

		// Invalid: collaborators
		{
			name:      "credentials fail",
			component: "lan",
			option:    "proto",
			conn:      &mockConnector{credentialsErr: errMock},
			exec:      &mockRunner{},
			conv:      &mockConverter{},
			wantErrs:  []error{ErrFailedConnecting, errMock},
		},
		{
			name:             "building the remote fails",
			component:        "lan",
			option:           "proto",
			conn:             &mockConnector{buildErr: errMock, delimit: "<DELIM>"},
			exec:             &mockRunner{},
			conv:             &mockConverter{},
			wantRemotes:      [][]string{{"uci", "-d", "<DELIM>", "get", "network.lan.proto"}},
			wantDelimitCalls: 1,
			wantErrs:         []error{ErrFailedConnecting, errMock},
		},
		{
			name:             "execution fails",
			component:        "lan",
			option:           "proto",
			conn:             &mockConnector{delimit: "<DELIM>"},
			exec:             &mockRunner{results: []mockExecResult{{err: errMock}}},
			conv:             &mockConverter{},
			wantRemotes:      [][]string{{"uci", "-d", "<DELIM>", "get", "network.lan.proto"}},
			wantDelimitCalls: 1,
			wantCalls:        []execCall{call("uci", "-d", "<DELIM>", "get", "network.lan.proto")},
			wantErrs:         []error{ErrFailedRunning, errMock},
		},
		{
			name:             "conversion fails",
			component:        "lan",
			option:           "proto",
			conn:             &mockConnector{delimit: "<DELIM>"},
			exec:             &mockRunner{results: []mockExecResult{{output: "garbage"}}},
			conv:             &mockConverter{valuesErr: errMock},
			wantRemotes:      [][]string{{"uci", "-d", "<DELIM>", "get", "network.lan.proto"}},
			wantDelimitCalls: 1,
			wantCalls:        []execCall{call("uci", "-d", "<DELIM>", "get", "network.lan.proto")},
			wantRaw:          []string{"garbage"},
			wantErrs:         []error{ErrFailedConverting, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newMockedUCI("network", false, tt.exec, tt.conn, tt.conv)

			got, err := u.GetContext(ctx, tt.component, tt.option)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.wantRemotes, tt.conn.remotes)
			require.Equal(t, tt.wantDelimitCalls, tt.conn.delimitCalls)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			require.Equal(t, tt.wantRaw, tt.conv.valuesInputs)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_SetContext_Unit(t *testing.T) {
	tests := []struct {
		name          string
		component     string
		option        string
		value         string
		autocommit    bool
		conn          *mockConnector
		exec          *mockRunner
		wantSanitized []string
		wantRemotes   [][]string
		wantCalls     []execCall
		wantErrs      []error
	}{
		// Valid
		{
			name:          "sets a value",
			component:     "lan",
			option:        "proto",
			value:         "static",
			conn:          &mockConnector{},
			exec:          &mockRunner{},
			wantSanitized: []string{"static"},
			wantRemotes:   [][]string{{"uci", "set", "network.lan.proto=<static>"}},
			wantCalls:     []execCall{call("uci", "set", "network.lan.proto=<static>")},
		},
		{
			name:          "with credentials",
			component:     "lan",
			option:        "proto",
			value:         "static",
			conn:          &mockConnector{credentials: credsSSH},
			exec:          &mockRunner{},
			wantSanitized: []string{"static"},
			wantRemotes:   [][]string{{"uci", "set", "network.lan.proto=<static>"}},
			wantCalls:     []execCall{call("ssh", "-T", "root@10.0.0.1", "uci", "set", "network.lan.proto=<static>")},
		},
		{
			name:          "anonymous section",
			component:     "@rule[0]",
			option:        "src",
			value:         "wan",
			conn:          &mockConnector{},
			exec:          &mockRunner{},
			wantSanitized: []string{"wan"},
			wantRemotes:   [][]string{{"uci", "set", "network.@rule[0].src=<wan>"}},
			wantCalls:     []execCall{call("uci", "set", "network.@rule[0].src=<wan>")},
		},
		{
			name:          "value is not trimmed",
			component:     "lan",
			option:        "proto",
			value:         "  a b  ",
			conn:          &mockConnector{},
			exec:          &mockRunner{},
			wantSanitized: []string{"  a b  "},
			wantRemotes:   [][]string{{"uci", "set", "network.lan.proto=<  a b  >"}},
			wantCalls:     []execCall{call("uci", "set", "network.lan.proto=<  a b  >")},
		},
		{
			name:          "value with a quote reaches the connector raw",
			component:     "lan",
			option:        "proto",
			value:         "it's",
			conn:          &mockConnector{},
			exec:          &mockRunner{},
			wantSanitized: []string{"it's"},
			wantRemotes:   [][]string{{"uci", "set", "network.lan.proto=<it's>"}},
			wantCalls:     []execCall{call("uci", "set", "network.lan.proto=<it's>")},
		},
		{
			name:          "autocommit commits after setting",
			component:     "lan",
			option:        "proto",
			value:         "static",
			autocommit:    true,
			conn:          &mockConnector{},
			exec:          &mockRunner{results: []mockExecResult{{}, {}}},
			wantSanitized: []string{"static"},
			wantRemotes: [][]string{
				{"uci", "set", "network.lan.proto=<static>"},
				{"uci", "commit", "network"},
			},
			wantCalls: []execCall{
				call("uci", "set", "network.lan.proto=<static>"),
				call("uci", "commit", "network"),
			},
		},

		// Invalid: path
		{name: "empty component", component: "", option: "proto", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "component with dash", component: "la-n", option: "proto", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "component with space", component: "la n", option: "proto", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "broken anonymous component", component: "@rule[x]", option: "proto", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "empty option", component: "lan", option: "", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "option with dash", component: "lan", option: "pr-oto", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "option with dot", component: "lan", option: "pr.oto", value: "v", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "forbidden path with autocommit does nothing", component: "la-n", option: "proto", value: "v", autocommit: true, conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},

		// Invalid: value
		{name: "empty value", component: "lan", option: "proto", value: "", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidValue}},
		{name: "whitespace value", component: "lan", option: "proto", value: " \t\n", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidValue}},
		{name: "forbidden path wins over empty value", component: "la-n", option: "proto", value: "", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},

		// Invalid: collaborators
		{
			name:      "credentials fail",
			component: "lan",
			option:    "proto",
			value:     "static",
			conn:      &mockConnector{credentialsErr: errMock},
			exec:      &mockRunner{},
			wantErrs:  []error{ErrFailedConnecting, errMock},
		},
		{
			name:          "sanitizing fails",
			component:     "lan",
			option:        "proto",
			value:         "static",
			conn:          &mockConnector{sanitizeErr: errMock},
			exec:          &mockRunner{},
			wantSanitized: []string{"static"},
			wantErrs:      []error{ErrFailedConnecting, errMock},
		},
		{
			name:          "building the remote fails",
			component:     "lan",
			option:        "proto",
			value:         "static",
			conn:          &mockConnector{buildErr: errMock},
			exec:          &mockRunner{},
			wantSanitized: []string{"static"},
			wantRemotes:   [][]string{{"uci", "set", "network.lan.proto=<static>"}},
			wantErrs:      []error{ErrFailedConnecting, errMock},
		},
		{
			name:          "execution fails",
			component:     "lan",
			option:        "proto",
			value:         "static",
			conn:          &mockConnector{},
			exec:          &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantSanitized: []string{"static"},
			wantRemotes:   [][]string{{"uci", "set", "network.lan.proto=<static>"}},
			wantCalls:     []execCall{call("uci", "set", "network.lan.proto=<static>")},
			wantErrs:      []error{ErrFailedRunning, errMock},
		},
		{
			name:          "execution fails with autocommit and does not commit",
			component:     "lan",
			option:        "proto",
			value:         "static",
			autocommit:    true,
			conn:          &mockConnector{},
			exec:          &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantSanitized: []string{"static"},
			wantRemotes:   [][]string{{"uci", "set", "network.lan.proto=<static>"}},
			wantCalls:     []execCall{call("uci", "set", "network.lan.proto=<static>")},
			wantErrs:      []error{ErrFailedRunning, errMock},
		},
		{
			name:          "commit fails after setting",
			component:     "lan",
			option:        "proto",
			value:         "static",
			autocommit:    true,
			conn:          &mockConnector{},
			exec:          &mockRunner{results: []mockExecResult{{}, {err: errMock}}},
			wantSanitized: []string{"static"},
			wantRemotes: [][]string{
				{"uci", "set", "network.lan.proto=<static>"},
				{"uci", "commit", "network"},
			},
			wantCalls: []execCall{
				call("uci", "set", "network.lan.proto=<static>"),
				call("uci", "commit", "network"),
			},
			wantErrs: []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newMockedUCI("network", tt.autocommit, tt.exec, tt.conn, &mockConverter{})

			err := u.SetContext(ctx, tt.component, tt.option, tt.value)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.wantSanitized, tt.conn.sanitized)
			require.Equal(t, tt.wantRemotes, tt.conn.remotes)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_DeleteContext_Unit(t *testing.T) {
	tests := []struct {
		name        string
		component   string
		option      string
		autocommit  bool
		conn        *mockConnector
		exec        *mockRunner
		wantRemotes [][]string
		wantCalls   []execCall
		wantErrs    []error
	}{
		// Valid
		{
			name:        "deletes an option",
			component:   "lan",
			option:      "proto",
			conn:        &mockConnector{},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "delete", "network.lan.proto"}},
			wantCalls:   []execCall{call("uci", "delete", "network.lan.proto")},
		},
		{
			name:        "with credentials",
			component:   "lan",
			option:      "proto",
			conn:        &mockConnector{credentials: credsSSH},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "delete", "network.lan.proto"}},
			wantCalls:   []execCall{call("ssh", "-T", "root@10.0.0.1", "uci", "delete", "network.lan.proto")},
		},
		{
			name:        "anonymous section",
			component:   "@rule[0]",
			option:      "src",
			conn:        &mockConnector{},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "delete", "network.@rule[0].src"}},
			wantCalls:   []execCall{call("uci", "delete", "network.@rule[0].src")},
		},
		{
			name:       "autocommit commits after deleting",
			component:  "lan",
			option:     "proto",
			autocommit: true,
			conn:       &mockConnector{},
			exec:       &mockRunner{results: []mockExecResult{{}, {}}},
			wantRemotes: [][]string{
				{"uci", "delete", "network.lan.proto"},
				{"uci", "commit", "network"},
			},
			wantCalls: []execCall{
				call("uci", "delete", "network.lan.proto"),
				call("uci", "commit", "network"),
			},
		},

		// Invalid: path
		{name: "empty component", component: "", option: "proto", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "component with dash", component: "la-n", option: "proto", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "component with space", component: "la n", option: "proto", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "broken anonymous component", component: "@rule[x]", option: "proto", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "empty option", component: "lan", option: "", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "option with dash", component: "lan", option: "pr-oto", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "option with dot", component: "lan", option: "pr.oto", conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},
		{name: "forbidden path with autocommit does nothing", component: "la-n", option: "proto", autocommit: true, conn: &mockConnector{}, exec: &mockRunner{}, wantErrs: []error{ErrForbidPath}},

		// Invalid: collaborators
		{
			name:      "credentials fail",
			component: "lan",
			option:    "proto",
			conn:      &mockConnector{credentialsErr: errMock},
			exec:      &mockRunner{},
			wantErrs:  []error{ErrFailedConnecting, errMock},
		},
		{
			name:        "building the remote fails",
			component:   "lan",
			option:      "proto",
			conn:        &mockConnector{buildErr: errMock},
			exec:        &mockRunner{},
			wantRemotes: [][]string{{"uci", "delete", "network.lan.proto"}},
			wantErrs:    []error{ErrFailedConnecting, errMock},
		},
		{
			name:        "execution fails",
			component:   "lan",
			option:      "proto",
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantRemotes: [][]string{{"uci", "delete", "network.lan.proto"}},
			wantCalls:   []execCall{call("uci", "delete", "network.lan.proto")},
			wantErrs:    []error{ErrFailedRunning, errMock},
		},
		{
			name:        "execution fails with autocommit and does not commit",
			component:   "lan",
			option:      "proto",
			autocommit:  true,
			conn:        &mockConnector{},
			exec:        &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantRemotes: [][]string{{"uci", "delete", "network.lan.proto"}},
			wantCalls:   []execCall{call("uci", "delete", "network.lan.proto")},
			wantErrs:    []error{ErrFailedRunning, errMock},
		},
		{
			name:       "commit fails after deleting",
			component:  "lan",
			option:     "proto",
			autocommit: true,
			conn:       &mockConnector{},
			exec:       &mockRunner{results: []mockExecResult{{}, {err: errMock}}},
			wantRemotes: [][]string{
				{"uci", "delete", "network.lan.proto"},
				{"uci", "commit", "network"},
			},
			wantCalls: []execCall{
				call("uci", "delete", "network.lan.proto"),
				call("uci", "commit", "network"),
			},
			wantErrs: []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newMockedUCI("network", tt.autocommit, tt.exec, tt.conn, &mockConverter{})

			err := u.DeleteContext(ctx, tt.component, tt.option)

			requireErrs(t, err, tt.wantErrs)
			require.Empty(t, tt.conn.sanitized)
			require.Equal(t, tt.wantRemotes, tt.conn.remotes)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

// The functional tests wire UCI to the real connections and the real conversion.
// Only the executor is mocked, so the tests see the exact command line that
// would be run and feed realistic uci output back.

// NewFunctionalUCI builds UCI through New and swaps the executor for a mock.
func newFunctionalUCI(conn Connector, config Config, exec *mockRunner) *UCI {
	u := New("network", conn, config)
	u.run = exec

	return u
}

// NewTestSSH returns an SSH connection with valid credentials.
func newTestSSH() *ConnectionSSH {
	return NewConnectionSSH("root", "192.168.1.1", 22, "/k")
}

// NewBrokenSSH returns an SSH connection whose credentials are rejected.
func newBrokenSSH() *ConnectionSSH {
	return NewConnectionSSH("root", "192.168.1.1", 0, "/k")
}

// SSHCall is the expected executor call of newTestSSH for the given remote
// arguments, which must already be quoted the way ConnectionSSH quotes them.
func sshCall(quoted ...string) execCall {
	arguments := append(sshDefaultOptions(), "-i", "/k", "-p", "22", "root@192.168.1.1")

	return execCall{command: "ssh", arguments: append(arguments, quoted...)}
}

const functionalShowOutput = "network.loopback=interface\n" +
	"network.loopback.device='lo'\n" +
	"network.loopback.proto='static'\n" +
	"network.lan=interface\n" +
	"network.lan.proto='static'\n" +
	"network.lan.ipaddr='192.168.1.1'\n"

func Test_UCI_CommitContext_Functional(t *testing.T) {
	tests := []struct {
		name      string
		conn      Connector
		config    Config
		exec      *mockRunner
		wantCalls []execCall
		wantErrs  []error
	}{
		// Valid
		{
			name:      "default connection",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "commit", "network")},
		},
		{
			name:      "ssh connection",
			conn:      newTestSSH(),
			exec:      &mockRunner{},
			wantCalls: []execCall{sshCall(`'uci'`, `'commit'`, `'network'`)},
		},
		{
			name:      "autocommit does not commit twice",
			conn:      NewConnectionDefault(),
			config:    Config{CommitAutomatically: true},
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "commit", "network")},
		},

		// Invalid
		{
			name:     "ssh credentials are rejected",
			conn:     newBrokenSSH(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrFailedConnecting, connection.ErrSSHForbidCredentials},
		},
		{
			name:      "execution fails",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantCalls: []execCall{call("uci", "commit", "network")},
			wantErrs:  []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newFunctionalUCI(tt.conn, tt.config, tt.exec)

			err := u.CommitContext(ctx)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_RevertContext_Functional(t *testing.T) {
	tests := []struct {
		name      string
		conn      Connector
		config    Config
		exec      *mockRunner
		wantCalls []execCall
		wantErrs  []error
	}{
		// Valid
		{
			name:      "default connection",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "revert", "network")},
		},
		{
			name:      "ssh connection",
			conn:      newTestSSH(),
			exec:      &mockRunner{},
			wantCalls: []execCall{sshCall(`'uci'`, `'revert'`, `'network'`)},
		},
		{
			name:      "autocommit does not commit after revert",
			conn:      NewConnectionDefault(),
			config:    Config{CommitAutomatically: true},
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "revert", "network")},
		},

		// Invalid
		{
			name:     "ssh credentials are rejected",
			conn:     newBrokenSSH(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrFailedConnecting, connection.ErrSSHForbidCredentials},
		},
		{
			name:      "execution fails",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantCalls: []execCall{call("uci", "revert", "network")},
			wantErrs:  []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newFunctionalUCI(tt.conn, tt.config, tt.exec)

			err := u.RevertContext(ctx)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_AddContext_Functional(t *testing.T) {
	tests := []struct {
		name      string
		ctype     string
		conn      Connector
		config    Config
		exec      *mockRunner
		want      string
		wantCalls []execCall
		wantErrs  []error
	}{
		// Valid
		{
			name:      "default connection",
			ctype:     "interface",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "cfg0292bd\n"}}},
			want:      "cfg0292bd",
			wantCalls: []execCall{call("uci", "add", "network", "interface")},
		},
		{
			name:      "ssh connection",
			ctype:     "interface",
			conn:      newTestSSH(),
			exec:      &mockRunner{results: []mockExecResult{{output: "cfg0292bd\n"}}},
			want:      "cfg0292bd",
			wantCalls: []execCall{sshCall(`'uci'`, `'add'`, `'network'`, `'interface'`)},
		},
		{
			name:   "default connection with autocommit",
			ctype:  "interface",
			conn:   NewConnectionDefault(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{results: []mockExecResult{{output: "cfg0292bd\n"}, {}}},
			want:   "cfg0292bd",
			wantCalls: []execCall{
				call("uci", "add", "network", "interface"),
				call("uci", "commit", "network"),
			},
		},
		{
			name:   "ssh connection with autocommit",
			ctype:  "interface",
			conn:   newTestSSH(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{results: []mockExecResult{{output: "cfg0292bd\n"}, {}}},
			want:   "cfg0292bd",
			wantCalls: []execCall{
				sshCall(`'uci'`, `'add'`, `'network'`, `'interface'`),
				sshCall(`'uci'`, `'commit'`, `'network'`),
			},
		},

		// Invalid: type
		{
			name:     "type with dash",
			ctype:    "inter-face",
			conn:     NewConnectionDefault(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrForbidType},
		},
		{
			name:     "empty type",
			ctype:    "",
			conn:     NewConnectionDefault(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrForbidType},
		},

		// Invalid: collaborators
		{
			name:     "ssh credentials are rejected",
			ctype:    "interface",
			conn:     newBrokenSSH(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrFailedConnecting, connection.ErrSSHForbidCredentials},
		},
		{
			name:      "execution fails",
			ctype:     "interface",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantCalls: []execCall{call("uci", "add", "network", "interface")},
			wantErrs:  []error{ErrFailedRunning, errMock},
		},
		{
			name:      "output is empty",
			ctype:     "interface",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "  \n"}}},
			wantCalls: []execCall{call("uci", "add", "network", "interface")},
			wantErrs:  []error{ErrFailedConverting, conversion.ErrConversionForbidData},
		},
		{
			name:      "output is an empty quoted value",
			ctype:     "interface",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "''\n"}}},
			wantCalls: []execCall{call("uci", "add", "network", "interface")},
			wantErrs:  []error{ErrFailedConverting, conversion.ErrConversionRejectedInvalidData},
		},
		{
			name:   "commit fails after adding",
			ctype:  "interface",
			conn:   NewConnectionDefault(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{results: []mockExecResult{{output: "cfg0292bd\n"}, {err: errMock}}},
			wantCalls: []execCall{
				call("uci", "add", "network", "interface"),
				call("uci", "commit", "network"),
			},
			wantErrs: []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newFunctionalUCI(tt.conn, tt.config, tt.exec)

			got, err := u.AddContext(ctx, tt.ctype)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_AddListContext_Functional(t *testing.T) {
	tests := []struct {
		name      string
		component string
		option    string
		value     string
		conn      Connector
		config    Config
		exec      *mockRunner
		wantCalls []execCall
		wantErrs  []error
	}{
		// Valid
		{
			name:      "default connection",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "add_list", "network.lan.dns='8.8.8.8'")},
		},
		{
			name:      "default connection with a space in the value",
			component: "lan", option: "search", value: "home lan",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "add_list", "network.lan.search='home lan'")},
		},
		{
			name:      "default connection with a quote in the value",
			component: "lan", option: "dns", value: "it's",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "add_list", `network.lan.dns='it'\''s'`)},
		},
		{
			name:      "ssh connection",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:      newTestSSH(),
			exec:      &mockRunner{},
			wantCalls: []execCall{sshCall(`'uci'`, `'add_list'`, `'network.lan.dns=8.8.8.8'`)},
		},
		{
			name:      "ssh connection with a quote in the value",
			component: "lan", option: "dns", value: "it's",
			conn:      newTestSSH(),
			exec:      &mockRunner{},
			wantCalls: []execCall{sshCall(`'uci'`, `'add_list'`, `'network.lan.dns=it'\''s'`)},
		},
		{
			name:      "anonymous section",
			component: "@rule[0]", option: "src", value: "wan",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "add_list", "network.@rule[0].src='wan'")},
		},
		{
			name:      "default connection with autocommit",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:   NewConnectionDefault(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{},
			wantCalls: []execCall{
				call("uci", "add_list", "network.lan.dns='8.8.8.8'"),
				call("uci", "commit", "network"),
			},
		},
		{
			name:      "ssh connection with autocommit",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:   newTestSSH(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{},
			wantCalls: []execCall{
				sshCall(`'uci'`, `'add_list'`, `'network.lan.dns=8.8.8.8'`),
				sshCall(`'uci'`, `'commit'`, `'network'`),
			},
		},

		// Invalid
		{
			name:      "forbidden path",
			component: "la-n", option: "dns", value: "8.8.8.8",
			conn:     NewConnectionDefault(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrForbidPath},
		},
		{
			name:      "empty value",
			component: "lan", option: "dns", value: "  ",
			conn:     NewConnectionDefault(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrForbidValue},
		},
		{
			name:      "ssh credentials are rejected",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:     newBrokenSSH(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrFailedConnecting, connection.ErrSSHForbidCredentials},
		},
		{
			name:      "execution fails",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantCalls: []execCall{call("uci", "add_list", "network.lan.dns='8.8.8.8'")},
			wantErrs:  []error{ErrFailedRunning, errMock},
		},
		{
			name:      "commit fails after adding",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:   NewConnectionDefault(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{results: []mockExecResult{{}, {err: errMock}}},
			wantCalls: []execCall{
				call("uci", "add_list", "network.lan.dns='8.8.8.8'"),
				call("uci", "commit", "network"),
			},
			wantErrs: []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newFunctionalUCI(tt.conn, tt.config, tt.exec)

			err := u.AddListContext(ctx, tt.component, tt.option, tt.value)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_DeleteListContext_Functional(t *testing.T) {
	tests := []struct {
		name      string
		component string
		option    string
		value     string
		conn      Connector
		config    Config
		exec      *mockRunner
		wantCalls []execCall
		wantErrs  []error
	}{
		// Valid
		{
			name:      "default connection",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "del_list", "network.lan.dns='8.8.8.8'")},
		},
		{
			name:      "default connection with a space in the value",
			component: "lan", option: "search", value: "home lan",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "del_list", "network.lan.search='home lan'")},
		},
		{
			name:      "default connection with a quote in the value",
			component: "lan", option: "dns", value: "it's",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "del_list", `network.lan.dns='it'\''s'`)},
		},
		{
			name:      "ssh connection",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:      newTestSSH(),
			exec:      &mockRunner{},
			wantCalls: []execCall{sshCall(`'uci'`, `'del_list'`, `'network.lan.dns=8.8.8.8'`)},
		},
		{
			name:      "ssh connection with a quote in the value",
			component: "lan", option: "dns", value: "it's",
			conn:      newTestSSH(),
			exec:      &mockRunner{},
			wantCalls: []execCall{sshCall(`'uci'`, `'del_list'`, `'network.lan.dns=it'\''s'`)},
		},
		{
			name:      "anonymous section",
			component: "@rule[0]", option: "src", value: "wan",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "del_list", "network.@rule[0].src='wan'")},
		},
		{
			name:      "default connection with autocommit",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:   NewConnectionDefault(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{},
			wantCalls: []execCall{
				call("uci", "del_list", "network.lan.dns='8.8.8.8'"),
				call("uci", "commit", "network"),
			},
		},
		{
			name:      "ssh connection with autocommit",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:   newTestSSH(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{},
			wantCalls: []execCall{
				sshCall(`'uci'`, `'del_list'`, `'network.lan.dns=8.8.8.8'`),
				sshCall(`'uci'`, `'commit'`, `'network'`),
			},
		},

		// Invalid
		{
			name:      "forbidden path",
			component: "la-n", option: "dns", value: "8.8.8.8",
			conn:     NewConnectionDefault(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrForbidPath},
		},
		{
			name:      "empty value",
			component: "lan", option: "dns", value: "  ",
			conn:     NewConnectionDefault(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrForbidValue},
		},
		{
			name:      "ssh credentials are rejected",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:     newBrokenSSH(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrFailedConnecting, connection.ErrSSHForbidCredentials},
		},
		{
			name:      "execution fails",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantCalls: []execCall{call("uci", "del_list", "network.lan.dns='8.8.8.8'")},
			wantErrs:  []error{ErrFailedRunning, errMock},
		},
		{
			name:      "commit fails after deleting",
			component: "lan", option: "dns", value: "8.8.8.8",
			conn:   NewConnectionDefault(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{results: []mockExecResult{{}, {err: errMock}}},
			wantCalls: []execCall{
				call("uci", "del_list", "network.lan.dns='8.8.8.8'"),
				call("uci", "commit", "network"),
			},
			wantErrs: []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newFunctionalUCI(tt.conn, tt.config, tt.exec)

			err := u.DeleteListContext(ctx, tt.component, tt.option, tt.value)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_ShowContext_Functional(t *testing.T) {
	tests := []struct {
		name      string
		conn      Connector
		config    Config
		exec      *mockRunner
		wantM     map[string]map[string][]string
		wantKinds map[string][]string
		wantCalls []execCall
		wantErrs  []error
	}{
		// Valid
		{
			name: "default connection",
			conn: NewConnectionDefault(),
			exec: &mockRunner{results: []mockExecResult{{output: functionalShowOutput}}},
			wantM: map[string]map[string][]string{
				"loopback": {"device": {"lo"}, "proto": {"static"}},
				"lan":      {"proto": {"static"}, "ipaddr": {"192.168.1.1"}},
			},
			wantKinds: map[string][]string{"interface": {"loopback", "lan"}},
			wantCalls: []execCall{call("uci", "show", "network")},
		},
		{
			name: "ssh connection",
			conn: newTestSSH(),
			exec: &mockRunner{results: []mockExecResult{{output: functionalShowOutput}}},
			wantM: map[string]map[string][]string{
				"loopback": {"device": {"lo"}, "proto": {"static"}},
				"lan":      {"proto": {"static"}, "ipaddr": {"192.168.1.1"}},
			},
			wantKinds: map[string][]string{"interface": {"loopback", "lan"}},
			wantCalls: []execCall{sshCall(`'uci'`, `'show'`, `'network'`)},
		},
		{
			name:      "trusted files accept unusual names",
			conn:      NewConnectionDefault(),
			config:    Config{TrustFiles: true},
			exec:      &mockRunner{results: []mockExecResult{{output: "network.la-n=interface\nnetwork.la-n.proto='static'\n"}}},
			wantM:     map[string]map[string][]string{"la-n": {"proto": {"static"}}},
			wantKinds: map[string][]string{"interface": {"la-n"}},
			wantCalls: []execCall{call("uci", "show", "network")},
		},

		// Invalid
		{
			name:      "untrusted files reject unusual names",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "network.la-n=interface\nnetwork.la-n.proto='static'\n"}}},
			wantCalls: []execCall{call("uci", "show", "network")},
			wantErrs:  []error{ErrFailedConverting, conversion.ErrConversionRejectedInvalidData},
		},
		{
			name:      "output is empty",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: " \n"}}},
			wantCalls: []execCall{call("uci", "show", "network")},
			wantErrs:  []error{ErrFailedConverting, conversion.ErrConversionForbidData},
		},
		{
			name:      "output has a line without an equals sign",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "network.lan=interface\nnetwork.lan.proto\n"}}},
			wantCalls: []execCall{call("uci", "show", "network")},
			wantErrs:  []error{ErrFailedConverting, conversion.ErrConversionRejectedInvalidData},
		},
		{
			name:      "output is for another config",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "network.lan=interface\nnetwork.lan.proto='static'\nfirewall.zone=zone\nfirewall.zone.name='lan'\n"}}},
			wantCalls: []execCall{call("uci", "show", "network")},
			wantErrs:  []error{ErrFailedConverting, conversion.ErrConversionRejectedInvalidData},
		},
		{
			name:     "ssh credentials are rejected",
			conn:     newBrokenSSH(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrFailedConnecting, connection.ErrSSHForbidCredentials},
		},
		{
			name:      "execution fails",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantCalls: []execCall{call("uci", "show", "network")},
			wantErrs:  []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newFunctionalUCI(tt.conn, tt.config, tt.exec)

			got, err := u.ShowContext(ctx)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)

			if len(tt.wantErrs) > 0 {
				require.Nil(t, got)

				return
			}

			require.NotNil(t, got)
			require.Equal(t, tt.wantM, got.M())
			require.Equal(t, tt.wantKinds, got.Kinds())
		})
	}
}

func Test_UCI_GetContext_Functional(t *testing.T) {
	tests := []struct {
		name      string
		component string
		option    string
		conn      Connector
		exec      *mockRunner
		want      []string
		wantCalls []execCall
		wantErrs  []error
	}{
		// Valid
		{
			name:      "default connection with a single value",
			component: "lan", option: "proto",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "'static'\n"}}},
			want:      []string{"static"},
			wantCalls: []execCall{call("uci", "-d", "' '", "get", "network.lan.proto")},
		},
		{
			name:      "default connection with several values",
			component: "lan", option: "dns",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "'8.8.8.8' '8.8.4.4'\n"}}},
			want:      []string{"8.8.8.8", "8.8.4.4"},
			wantCalls: []execCall{call("uci", "-d", "' '", "get", "network.lan.dns")},
		},
		{
			name:      "default connection with a value spanning lines",
			component: "lan", option: "text",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "'line one\nline two'\n"}}},
			want:      []string{"line one line two"},
			wantCalls: []execCall{call("uci", "-d", "' '", "get", "network.lan.text")},
		},
		{
			name:      "default connection with an escaped quote",
			component: "lan", option: "hostname",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "'it'\\''s'\n"}}},
			want:      []string{"it's"},
			wantCalls: []execCall{call("uci", "-d", "' '", "get", "network.lan.hostname")},
		},
		{
			name:      "ssh connection with several values",
			component: "lan", option: "dns",
			conn:      newTestSSH(),
			exec:      &mockRunner{results: []mockExecResult{{output: "'8.8.8.8' '8.8.4.4'"}}},
			want:      []string{"8.8.8.8", "8.8.4.4"},
			wantCalls: []execCall{sshCall(`'uci'`, `'-d'`, `''\'' '\'''`, `'get'`, `'network.lan.dns'`)},
		},
		{
			name:      "anonymous section",
			component: "@rule[0]", option: "name",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "'Allow-DHCP'\n"}}},
			want:      []string{"Allow-DHCP"},
			wantCalls: []execCall{call("uci", "-d", "' '", "get", "network.@rule[0].name")},
		},

		// Invalid
		{
			name:      "forbidden path",
			component: "la-n", option: "proto",
			conn:     NewConnectionDefault(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrForbidPath},
		},
		{
			name:      "ssh credentials are rejected",
			component: "lan", option: "proto",
			conn:     newBrokenSSH(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrFailedConnecting, connection.ErrSSHForbidCredentials},
		},
		{
			name:      "execution fails",
			component: "lan", option: "proto",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantCalls: []execCall{call("uci", "-d", "' '", "get", "network.lan.proto")},
			wantErrs:  []error{ErrFailedRunning, errMock},
		},
		{
			name:      "output is empty",
			component: "lan", option: "proto",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "\n"}}},
			wantCalls: []execCall{call("uci", "-d", "' '", "get", "network.lan.proto")},
			wantErrs:  []error{ErrFailedConverting, conversion.ErrConversionForbidData},
		},
		{
			name:      "output is an empty quoted value",
			component: "lan", option: "proto",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{output: "''\n"}}},
			wantCalls: []execCall{call("uci", "-d", "' '", "get", "network.lan.proto")},
			wantErrs:  []error{ErrFailedConverting, conversion.ErrConversionRejectedInvalidData},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newFunctionalUCI(tt.conn, Config{}, tt.exec)

			got, err := u.GetContext(ctx, tt.component, tt.option)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_SetContext_Functional(t *testing.T) {
	tests := []struct {
		name      string
		component string
		option    string
		value     string
		conn      Connector
		config    Config
		exec      *mockRunner
		wantCalls []execCall
		wantErrs  []error
	}{
		// Valid
		{
			name:      "default connection",
			component: "lan", option: "proto", value: "static",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "set", "network.lan.proto='static'")},
		},
		{
			name:      "default connection with a space in the value",
			component: "lan", option: "hostname", value: "my router",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "set", "network.lan.hostname='my router'")},
		},
		{
			name:      "default connection with a quote in the value",
			component: "lan", option: "hostname", value: "it's",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "set", `network.lan.hostname='it'\''s'`)},
		},
		{
			name:      "ssh connection",
			component: "lan", option: "proto", value: "static",
			conn:      newTestSSH(),
			exec:      &mockRunner{},
			wantCalls: []execCall{sshCall(`'uci'`, `'set'`, `'network.lan.proto=static'`)},
		},
		{
			name:      "ssh connection with a quote in the value",
			component: "lan", option: "hostname", value: "it's",
			conn:      newTestSSH(),
			exec:      &mockRunner{},
			wantCalls: []execCall{sshCall(`'uci'`, `'set'`, `'network.lan.hostname=it'\''s'`)},
		},
		{
			name:      "anonymous section",
			component: "@rule[0]", option: "src", value: "wan",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "set", "network.@rule[0].src='wan'")},
		},
		{
			name:      "default connection with autocommit",
			component: "lan", option: "proto", value: "static",
			conn:   NewConnectionDefault(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{},
			wantCalls: []execCall{
				call("uci", "set", "network.lan.proto='static'"),
				call("uci", "commit", "network"),
			},
		},
		{
			name:      "ssh connection with autocommit",
			component: "lan", option: "proto", value: "static",
			conn:   newTestSSH(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{},
			wantCalls: []execCall{
				sshCall(`'uci'`, `'set'`, `'network.lan.proto=static'`),
				sshCall(`'uci'`, `'commit'`, `'network'`),
			},
		},

		// Invalid
		{
			name:      "forbidden path",
			component: "la-n", option: "proto", value: "static",
			conn:     NewConnectionDefault(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrForbidPath},
		},
		{
			name:      "empty value",
			component: "lan", option: "proto", value: "  ",
			conn:     NewConnectionDefault(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrForbidValue},
		},
		{
			name:      "ssh credentials are rejected",
			component: "lan", option: "proto", value: "static",
			conn:     newBrokenSSH(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrFailedConnecting, connection.ErrSSHForbidCredentials},
		},
		{
			name:      "execution fails",
			component: "lan", option: "proto", value: "static",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantCalls: []execCall{call("uci", "set", "network.lan.proto='static'")},
			wantErrs:  []error{ErrFailedRunning, errMock},
		},
		{
			name:      "commit fails after setting",
			component: "lan", option: "proto", value: "static",
			conn:   NewConnectionDefault(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{results: []mockExecResult{{}, {err: errMock}}},
			wantCalls: []execCall{
				call("uci", "set", "network.lan.proto='static'"),
				call("uci", "commit", "network"),
			},
			wantErrs: []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newFunctionalUCI(tt.conn, tt.config, tt.exec)

			err := u.SetContext(ctx, tt.component, tt.option, tt.value)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}

func Test_UCI_DeleteContext_Functional(t *testing.T) {
	tests := []struct {
		name      string
		component string
		option    string
		conn      Connector
		config    Config
		exec      *mockRunner
		wantCalls []execCall
		wantErrs  []error
	}{
		// Valid
		{
			name:      "default connection",
			component: "lan", option: "proto",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "delete", "network.lan.proto")},
		},
		{
			name:      "ssh connection",
			component: "lan", option: "proto",
			conn:      newTestSSH(),
			exec:      &mockRunner{},
			wantCalls: []execCall{sshCall(`'uci'`, `'delete'`, `'network.lan.proto'`)},
		},
		{
			name:      "anonymous section",
			component: "@rule[0]", option: "src",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{},
			wantCalls: []execCall{call("uci", "delete", "network.@rule[0].src")},
		},
		{
			name:      "default connection with autocommit",
			component: "lan", option: "proto",
			conn:   NewConnectionDefault(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{},
			wantCalls: []execCall{
				call("uci", "delete", "network.lan.proto"),
				call("uci", "commit", "network"),
			},
		},
		{
			name:      "ssh connection with autocommit",
			component: "lan", option: "proto",
			conn:   newTestSSH(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{},
			wantCalls: []execCall{
				sshCall(`'uci'`, `'delete'`, `'network.lan.proto'`),
				sshCall(`'uci'`, `'commit'`, `'network'`),
			},
		},

		// Invalid
		{
			name:      "forbidden path",
			component: "la-n", option: "proto",
			conn:     NewConnectionDefault(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrForbidPath},
		},
		{
			name:      "ssh credentials are rejected",
			component: "lan", option: "proto",
			conn:     newBrokenSSH(),
			exec:     &mockRunner{},
			wantErrs: []error{ErrFailedConnecting, connection.ErrSSHForbidCredentials},
		},
		{
			name:      "execution fails",
			component: "lan", option: "proto",
			conn:      NewConnectionDefault(),
			exec:      &mockRunner{results: []mockExecResult{{err: errMock}}},
			wantCalls: []execCall{call("uci", "delete", "network.lan.proto")},
			wantErrs:  []error{ErrFailedRunning, errMock},
		},
		{
			name:      "commit fails after deleting",
			component: "lan", option: "proto",
			conn:   NewConnectionDefault(),
			config: Config{CommitAutomatically: true},
			exec:   &mockRunner{results: []mockExecResult{{}, {err: errMock}}},
			wantCalls: []execCall{
				call("uci", "delete", "network.lan.proto"),
				call("uci", "commit", "network"),
			},
			wantErrs: []error{ErrFailedRunning, errMock},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := testContext()
			u := newFunctionalUCI(tt.conn, tt.config, tt.exec)

			err := u.DeleteContext(ctx, tt.component, tt.option)

			requireErrs(t, err, tt.wantErrs)
			require.Equal(t, tt.wantCalls, tt.exec.calls)
			requireContexts(t, ctx, tt.exec)
		})
	}
}
