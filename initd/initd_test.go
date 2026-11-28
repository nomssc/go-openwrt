package initd

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	_ Connector = (*ConnectionDefault)(nil)
	_ Connector = (*ConnectionSSH)(nil)
)

type ctxKey struct{}

type fakeInvoker struct {
	calls     int
	ctx       context.Context
	command   string
	arguments []string
	code      int
	err       error
}

func (f *fakeInvoker) ProcessContext(ctx context.Context, command string, arguments ...string) (int, error) {
	f.calls++
	f.ctx = ctx
	f.command = command
	f.arguments = append([]string(nil), arguments...)

	return f.code, f.err
}

type fakeConnector struct {
	route        []string
	remote       []string
	routeCalls   int
	prepareCalls int
	prepareInput []string
	closed       bool
	closeErr     error
}

func (f *fakeConnector) Close() error {
	f.closed = true

	return f.closeErr
}

func (f *fakeConnector) Route() []string {
	f.routeCalls++

	return f.route
}

func (f *fakeConnector) PrepareRemote(arguments []string) []string {
	f.prepareCalls++
	f.prepareInput = append([]string(nil), arguments...)

	return f.remote
}

// actions are the five init.d commands. They differ only in the command name.
var actions = []struct {
	name   string
	action string
	call   func(*InitD, context.Context) error
}{
	{name: "start", action: "start", call: (*InitD).StartContext},
	{name: "stop", action: "stop", call: (*InitD).StopContext},
	{name: "restart", action: "restart", call: (*InitD).RestartContext},
	{name: "enable", action: "enable", call: (*InitD).EnableContext},
	{name: "disable", action: "disable", call: (*InitD).DisableContext},
}

func Test_Open_Unit(t *testing.T) {
	// Arrange
	conn := &fakeConnector{}

	// Act
	got := Open("passwall", conn)

	// Assert
	require.NotNil(t, got)
	require.Equal(t, "passwall", got.target)
	require.Equal(t, "/etc/init.d", got.binary)
	require.Same(t, conn, got.connection)
	require.NotNil(t, got.invocation)
}

func Test_InitD_Actions_Unit(t *testing.T) {
	for _, tt := range actions {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			conn := &fakeConnector{
				route:  []string{"ssh", "-o", "BatchMode=yes"},
				remote: []string{"'/etc/init.d/passwall'", "'" + tt.action + "'"},
			}
			inv := &fakeInvoker{}
			d := Open("passwall", conn)
			d.invocation = inv
			ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

			// Act
			err := tt.call(d, ctx)

			// Assert
			require.NoError(t, err)
			require.Equal(t, 1, conn.routeCalls)
			require.Equal(t, 1, conn.prepareCalls)
			require.Equal(t, []string{"/etc/init.d/passwall", tt.action}, conn.prepareInput)
			require.Equal(t, 1, inv.calls)
			require.Same(t, ctx, inv.ctx)
			require.Equal(t, "ssh", inv.command)
			require.Equal(t, []string{
				"-o", "BatchMode=yes",
				"'/etc/init.d/passwall'",
				"'" + tt.action + "'",
			}, inv.arguments)
		})
	}
}

func Test_InitD_InvalidTarget_Unit(t *testing.T) {
	for _, tt := range actions {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			conn := &fakeConnector{}
			inv := &fakeInvoker{}
			d := Open("pass-wall", conn)
			d.invocation = inv

			// Act
			err := tt.call(d, context.Background())

			// Assert
			require.ErrorIs(t, err, ErrInvalidArgument)
			require.ErrorIs(t, err, ErrMalformedPath)
			require.EqualError(t, err, "init.d: invalid argument, malformed path")
			require.Zero(t, conn.routeCalls)
			require.Zero(t, conn.prepareCalls)
			require.Zero(t, inv.calls)
		})
	}
}

func Test_InitD_BrokenCommand_Unit(t *testing.T) {
	tests := []struct {
		name   string
		route  []string
		remote []string
	}{
		{name: "no credentials and no remote arguments", route: nil, remote: nil},
		{name: "only the binary", route: []string{"ssh"}, remote: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			conn := &fakeConnector{route: tt.route, remote: tt.remote}
			inv := &fakeInvoker{}
			d := Open("passwall", conn)
			d.invocation = inv

			// Act
			err := d.StartContext(context.Background())

			// Assert
			require.Equal(t, ErrBrokenCommand, err)
			require.Zero(t, inv.calls)
		})
	}
}

func Test_InitD_ProcessError_Unit(t *testing.T) {
	errBoom := errors.New("boom")

	tests := []struct {
		name    string
		code    int
		exact   error
		message string
	}{
		{name: "not installed", code: 127, exact: ErrNotInstalled},
		{name: "connection unavailable", code: 255, exact: ErrConnectionUnavailable},
		{name: "other failure", code: 1, message: "init.d: boom"},
		{name: "failure without an exit code", code: 0, message: "init.d: boom"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			conn := &fakeConnector{
				route:  []string{"ssh"},
				remote: []string{"'/etc/init.d/passwall'", "'start'"},
			}
			inv := &fakeInvoker{code: tt.code, err: errBoom}
			d := Open("passwall", conn)
			d.invocation = inv

			// Act
			err := d.StartContext(context.Background())

			// Assert
			require.Error(t, err)
			if tt.exact != nil {
				require.Equal(t, tt.exact, err)
				require.NotErrorIs(t, err, errBoom)
			} else {
				require.ErrorIs(t, err, errBoom)
				require.EqualError(t, err, tt.message)
			}
		})
	}
}

func Test_InitD_Close_Unit(t *testing.T) {
	t.Run("closes the connection", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{}
		d := Open("passwall", conn)

		// Act
		err := d.Close()

		// Assert
		require.NoError(t, err)
		require.True(t, conn.closed)
	})

	t.Run("returns the connection error", func(t *testing.T) {
		// Arrange
		errClose := errors.New("close failed")
		conn := &fakeConnector{closeErr: errClose}
		d := Open("passwall", conn)

		// Act
		err := d.Close()

		// Assert
		require.ErrorIs(t, err, errClose)
		require.True(t, conn.closed)
	})

	t.Run("uninitialized does not touch the connection", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{}
		d := &InitD{connection: conn}

		// Act
		err := d.Close()

		// Assert
		require.Equal(t, ErrNotInitialized, err)
		require.False(t, conn.closed)
	})
}

func Test_InitD_Uninitialized_Unit(t *testing.T) {
	// Arrange
	d := &InitD{}

	for _, tt := range actions {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			err := tt.call(d, context.Background())

			// Assert
			require.Equal(t, ErrNotInitialized, err)
		})
	}
}
