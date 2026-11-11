package initd

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

type ctxKey struct{}

type runCall struct {
	ctx       context.Context
	command   string
	arguments []string
}

// MockRunner records every call and answers with the configured result.
type mockRunner struct {
	out   string
	err   error
	calls []runCall
}

func (m *mockRunner) RunContext(ctx context.Context, command string, arguments ...string) (string, error) {
	m.calls = append(m.calls, runCall{ctx: ctx, command: command, arguments: append([]string(nil), arguments...)})

	return m.out, m.err
}

// MockConnector records every call. BuildRemote echoes its arguments unless
// remote is set, in which case remote is returned as it is.
type mockConnector struct {
	credentials []string
	remote      []string
	credErr     error
	buildErr    error

	credCalls  int
	buildCalls [][]string
}

func (m *mockConnector) Credentials() ([]string, error) {
	m.credCalls++

	if m.credErr != nil {
		return nil, m.credErr
	}

	return m.credentials, nil
}

func (m *mockConnector) BuildRemote(arguments ...string) ([]string, error) {
	m.buildCalls = append(m.buildCalls, append([]string(nil), arguments...))

	if m.buildErr != nil {
		return nil, m.buildErr
	}

	if m.remote != nil {
		return m.remote, nil
	}

	return append([]string(nil), arguments...), nil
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

func Test_New_Unit(t *testing.T) {
	var (
		defaultConn = NewConnectionDefault()
		sshConn     = NewConnectionSSH("root", "192.168.1.1", 22, "/root/.ssh/id")

		typedNilDefault *ConnectionDefault
		typedNilSSH     *ConnectionSSH
	)

	valid := []struct {
		name   string
		target string
		conn   Connector
	}{
		// Valid: connections
		{name: "default connection", target: "network", conn: defaultConn},
		{name: "ssh connection", target: "network", conn: sshConn},

		// Valid: targets
		{name: "service name", target: "passwall", conn: sshConn},
		{name: "with a dash", target: "my-service", conn: sshConn},
		{name: "with an underscore", target: "my_service", conn: sshConn},
		{name: "with a dot", target: "dnsmasq.main", conn: sshConn},
		{name: "with digits", target: "S99foo2", conn: sshConn},
		{name: "starting with an underscore", target: "_internal", conn: sshConn},
		{name: "single character", target: "a", conn: sshConn},
		{name: "upper case", target: "Network", conn: sshConn},
	}

	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			var got *InitD

			require.NotPanics(t, func() { got = New(tt.target, tt.conn) })
			require.NotNil(t, got)
			require.Equal(t, tt.target, got.target)
			require.Equal(t, "/etc/init.d", got.binary)
			require.Same(t, tt.conn, got.connection)
			require.NotNil(t, got.run)
		})
	}

	invalid := []struct {
		name      string
		target    string
		conn      Connector
		wantPanic error
	}{
		// Invalid: connections
		{name: "nil connection", target: "network", conn: nil, wantPanic: ErrInvalidConnection},
		{name: "typed nil default connection", target: "network", conn: typedNilDefault, wantPanic: ErrInvalidConnection},
		{name: "typed nil ssh connection", target: "network", conn: typedNilSSH, wantPanic: ErrInvalidConnection},
		{name: "unknown connection type", target: "network", conn: &mockConnector{}, wantPanic: ErrInvalidConnection},
		{name: "connection is checked before target", target: "", conn: nil, wantPanic: ErrInvalidConnection},

		// Invalid: empty targets
		{name: "empty target", target: "", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "single space target", target: " ", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "whitespace target", target: " \t\n", conn: sshConn, wantPanic: ErrInvalidTarget},

		// Invalid: targets that would leave /etc/init.d or change the command
		{name: "path separator", target: "a/b", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "absolute path", target: "/etc/init.d/network", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "parent directory", target: "../network", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "only parent directory", target: "..", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "only current directory", target: ".", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "starts with a dot", target: ".hidden", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "starts with a dash", target: "-network", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "inner space", target: "my service", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "leading space", target: " network", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "trailing space", target: "network ", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "trailing newline", target: "network\n", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "semicolon", target: "a;b", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "single quote", target: "a'b", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "quote injection", target: "a'; reboot #", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "double quote", target: `a"b`, conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "command substitution", target: "$(reboot)", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "backticks", target: "`reboot`", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "ampersand", target: "a&b", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "pipe", target: "a|b", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "glob", target: "*", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "newline inside", target: "a\nb", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "non-ascii", target: "żółw", conn: sshConn, wantPanic: ErrInvalidTarget},
		{name: "default connection is validated too", target: "a/b", conn: defaultConn, wantPanic: ErrInvalidTarget},
	}

	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			require.PanicsWithValue(t, tt.wantPanic, func() { New(tt.target, tt.conn) })
		})
	}
}

type lifecycleCase struct {
	name string

	target      string
	credentials []string
	remote      []string
	credErr     error
	buildErr    error
	runErr      error

	wantCommand    string
	wantArguments  []string
	wantErrs       []error
	wantBuildCalls int
	wantRunCalls   int
}

// LifecycleCases is shared by all five actions, because they differ only in
// the word that is sent to the script.
func lifecycleCases(action string) []lifecycleCase {
	var (
		errCredentials = errors.New("no credentials")
		errBuild       = errors.New("cannot build")
		errRun         = errors.New("exit status 1")

		ssh = []string{"ssh", "-i", "/root/.ssh/id", "root@192.168.1.1"}
	)

	return []lifecycleCase{
		// Valid
		{
			name: "ssh credentials", target: "network", credentials: ssh,
			wantCommand:    "ssh",
			wantArguments:  []string{"-i", "/root/.ssh/id", "root@192.168.1.1", "/etc/init.d/network", action},
			wantBuildCalls: 1, wantRunCalls: 1,
		},
		{
			name: "single credential", target: "firewall", credentials: []string{"ssh"},
			wantCommand:    "ssh",
			wantArguments:  []string{"/etc/init.d/firewall", action},
			wantBuildCalls: 1, wantRunCalls: 1,
		},
		{
			name: "empty credentials run the script itself", target: "dnsmasq", credentials: []string{},
			wantCommand:    "/etc/init.d/dnsmasq",
			wantArguments:  []string{action},
			wantBuildCalls: 1, wantRunCalls: 1,
		},
		{
			name: "nil credentials run the script itself", target: "dnsmasq", credentials: nil,
			wantCommand:    "/etc/init.d/dnsmasq",
			wantArguments:  []string{action},
			wantBuildCalls: 1, wantRunCalls: 1,
		},
		{
			name: "target with a dash, a dot and an underscore", target: "my-service_v2.d", credentials: []string{"ssh", "host"},
			wantCommand:    "ssh",
			wantArguments:  []string{"host", "/etc/init.d/my-service_v2.d", action},
			wantBuildCalls: 1, wantRunCalls: 1,
		},
		{
			name: "remote built by the connection is used as it is", target: "network", credentials: []string{"ssh", "host"},
			remote:         []string{"'/etc/init.d/network' 'x'"},
			wantCommand:    "ssh",
			wantArguments:  []string{"host", "'/etc/init.d/network' 'x'"},
			wantBuildCalls: 1, wantRunCalls: 1,
		},

		// Invalid: connection
		{
			name: "credentials fail", target: "network", credentials: ssh, credErr: errCredentials,
			wantErrs:       []error{ErrFailedConnecting, errCredentials},
			wantBuildCalls: 0, wantRunCalls: 0,
		},
		{
			name: "building the remote fails", target: "network", credentials: ssh, buildErr: errBuild,
			wantErrs:       []error{ErrFailedConnecting, errBuild},
			wantBuildCalls: 1, wantRunCalls: 0,
		},
		{
			name: "connection produces no command", target: "network", credentials: []string{}, remote: []string{},
			wantErrs:       []error{ErrFailedConnecting},
			wantBuildCalls: 1, wantRunCalls: 0,
		},

		// Invalid: running
		{
			name: "running fails", target: "network", credentials: ssh, runErr: errRun,
			wantCommand:    "ssh",
			wantArguments:  []string{"-i", "/root/.ssh/id", "root@192.168.1.1", "/etc/init.d/network", action},
			wantErrs:       []error{ErrFailedRunning, errRun},
			wantBuildCalls: 1, wantRunCalls: 1,
		},
	}
}

func requireLifecycle(t *testing.T, tt lifecycleCase, action string, call func(*InitD, context.Context) error) {
	t.Helper()

	r := &mockRunner{out: "ignored output", err: tt.runErr}
	c := &mockConnector{credentials: tt.credentials, remote: tt.remote, credErr: tt.credErr, buildErr: tt.buildErr}
	i := &InitD{run: r, connection: c, binary: "/etc/init.d", target: tt.target}

	ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

	err := safely(func() error { return call(i, ctx) })

	if len(tt.wantErrs) == 0 {
		require.NoError(t, err)
	} else {
		require.Error(t, err)

		for _, want := range tt.wantErrs {
			require.ErrorIs(t, err, want)
		}

		// Only the failing stage is reported.
		if !errors.Is(tt.wantErrs[0], ErrFailedRunning) {
			require.NotErrorIs(t, err, ErrFailedRunning)
		}

		if !errors.Is(tt.wantErrs[0], ErrFailedConnecting) {
			require.NotErrorIs(t, err, ErrFailedConnecting)
		}
	}

	require.Equal(t, 1, c.credCalls)
	require.Len(t, c.buildCalls, tt.wantBuildCalls)

	if tt.wantBuildCalls == 1 {
		require.Equal(t, []string{"/etc/init.d/" + tt.target, action}, c.buildCalls[0])
	}

	require.Len(t, r.calls, tt.wantRunCalls)

	if tt.wantRunCalls == 1 {
		require.Equal(t, tt.wantCommand, r.calls[0].command)
		require.Equal(t, tt.wantArguments, r.calls[0].arguments)
		require.Same(t, ctx, r.calls[0].ctx)
	}
}

func Test_InitD_StartContext_Unit(t *testing.T) {
	for _, tt := range lifecycleCases("start") {
		t.Run(tt.name, func(t *testing.T) {
			requireLifecycle(t, tt, "start", (*InitD).StartContext)
		})
	}
}

func Test_InitD_StopContext_Unit(t *testing.T) {
	for _, tt := range lifecycleCases("stop") {
		t.Run(tt.name, func(t *testing.T) {
			requireLifecycle(t, tt, "stop", (*InitD).StopContext)
		})
	}
}

func Test_InitD_RestartContext_Unit(t *testing.T) {
	for _, tt := range lifecycleCases("restart") {
		t.Run(tt.name, func(t *testing.T) {
			requireLifecycle(t, tt, "restart", (*InitD).RestartContext)
		})
	}
}

func Test_InitD_EnableContext_Unit(t *testing.T) {
	for _, tt := range lifecycleCases("enable") {
		t.Run(tt.name, func(t *testing.T) {
			requireLifecycle(t, tt, "enable", (*InitD).EnableContext)
		})
	}
}

func Test_InitD_DisableContext_Unit(t *testing.T) {
	for _, tt := range lifecycleCases("disable") {
		t.Run(tt.name, func(t *testing.T) {
			requireLifecycle(t, tt, "disable", (*InitD).DisableContext)
		})
	}
}
