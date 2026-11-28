package uci

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type ctxKey struct{}

type fakeInvoker struct {
	calls     int
	ctx       context.Context
	command   string
	arguments []string
	out       string
	code      int
	err       error
}

func (f *fakeInvoker) ProcessContext(ctx context.Context, command string, arguments ...string) (string, int, error) {
	f.calls++
	f.ctx = ctx
	f.command = command
	f.arguments = append([]string(nil), arguments...)

	return f.out, f.code, f.err
}

type fakeConnector struct {
	route      []string
	prepareNil bool

	routeCalls   int
	prepareCalls int
	prepareInput []string

	clearCalls int
	clearInput string

	delimitCalls int
	delimitValue string

	closed   bool
	closeErr error
}

func (f *fakeConnector) Route() []string {
	f.routeCalls++

	return f.route
}

func (f *fakeConnector) PrepareRemote(arguments []string) []string {
	f.prepareCalls++
	f.prepareInput = append([]string(nil), arguments...)

	if f.prepareNil {
		return nil
	}

	remote := make([]string, len(arguments))
	for i, argument := range arguments {
		remote[i] = "P:" + argument
	}

	return remote
}

func (f *fakeConnector) ClearSymbols(value string) string {
	f.clearCalls++
	f.clearInput = value

	return "C:" + value
}

func (f *fakeConnector) Delimit() string {
	f.delimitCalls++

	return f.delimitValue
}

func (f *fakeConnector) Close() error {
	f.closed = true

	return f.closeErr
}

var manageActions = []struct {
	name    string
	command string
	call    func(*UCI, context.Context, ...string) error
}{
	{name: "commit", command: "commit", call: (*UCI).CommitContext},
	{name: "revert", command: "revert", call: (*UCI).RevertContext},
}

var valueActions = []struct {
	name    string
	command string
	call    func(*UCI, context.Context, string, ...string) error
}{
	{name: "set", command: "set", call: (*UCI).SetContext},
	{name: "add_list", command: "add_list", call: (*UCI).AddListContext},
	{name: "del_list", command: "del_list", call: (*UCI).DeleteListContext},
}

var allCalls = []struct {
	name string
	call func(*UCI, context.Context) error
}{
	{name: "CommitContext", call: func(u *UCI, ctx context.Context) error {
		return u.CommitContext(ctx, "lan")
	}},
	{name: "RevertContext", call: func(u *UCI, ctx context.Context) error {
		return u.RevertContext(ctx, "lan")
	}},
	{name: "AddContext", call: func(u *UCI, ctx context.Context) error {
		_, err := u.AddContext(ctx, "interface")
		return err
	}},
	{name: "DeleteContext", call: func(u *UCI, ctx context.Context) error {
		return u.DeleteContext(ctx, "lan")
	}},
	{name: "SetContext", call: func(u *UCI, ctx context.Context) error {
		return u.SetContext(ctx, "value", "lan", "proto")
	}},
	{name: "AddListContext", call: func(u *UCI, ctx context.Context) error {
		return u.AddListContext(ctx, "value", "lan", "proto")
	}},
	{name: "DeleteListContext", call: func(u *UCI, ctx context.Context) error {
		return u.DeleteListContext(ctx, "value", "lan", "proto")
	}},
	{name: "ShowContext", call: func(u *UCI, ctx context.Context) error {
		_, err := u.ShowContext(ctx, "lan")
		return err
	}},
	{name: "GetContext", call: func(u *UCI, ctx context.Context) error {
		_, err := u.GetContext(ctx, "lan")
		return err
	}},
}

func Test_Open_Unit(t *testing.T) {
	// Arrange
	conn := &fakeConnector{}

	// Act
	got := Open("network", conn)

	// Assert
	require.NotNil(t, got)
	require.Equal(t, "network", got.target)
	require.Equal(t, "uci", got.binary)
	require.Same(t, conn, got.connection)
	require.NotNil(t, got.invocation)
}

func Test_UCI_Manage_Unit(t *testing.T) {
	tests := []struct {
		name     string
		target   string
		path     []string
		wantPath string
	}{
		{name: "target only", target: "network", path: nil, wantPath: "network"},
		{name: "section", target: "network", path: []string{"lan"}, wantPath: "network.lan"},
		{name: "section and option", target: "network", path: []string{"lan", "proto"}, wantPath: "network.lan.proto"},
		{name: "anonymous section", target: "firewall", path: []string{"@rule[0]"}, wantPath: "firewall.@rule[0]"},
	}

	for _, action := range manageActions {
		for _, tt := range tests {
			t.Run(action.name+"/"+tt.name, func(t *testing.T) {
				// Arrange
				conn := &fakeConnector{route: []string{"ssh", "-o", "X"}}
				inv := &fakeInvoker{}
				u := Open(tt.target, conn)
				u.invocation = inv
				ctx := context.WithValue(context.Background(), ctxKey{}, tt.name)

				// Act
				err := action.call(u, ctx, tt.path...)

				// Assert
				require.NoError(t, err)
				require.Equal(t, 1, conn.routeCalls)
				require.Equal(t, 1, conn.prepareCalls)
				require.Equal(t, []string{"uci", action.command, tt.wantPath}, conn.prepareInput)
				require.Equal(t, 1, inv.calls)
				require.Same(t, ctx, inv.ctx)
				require.Equal(t, "ssh", inv.command)
				require.Equal(t, []string{
					"-o", "X",
					"P:uci", "P:" + action.command, "P:" + tt.wantPath,
				}, inv.arguments)
			})
		}

		t.Run(action.name+"/invalid path", func(t *testing.T) {
			// Arrange
			conn := &fakeConnector{}
			inv := &fakeInvoker{}
			u := Open("network", conn)
			u.invocation = inv

			// Act
			err := action.call(u, context.Background(), "lan", "proto", "extra")

			// Assert
			require.ErrorIs(t, err, ErrInvalidArgument)
			require.ErrorIs(t, err, ErrMalformedPath)
			require.EqualError(t, err, "uci: invalid argument, malformed path")
			require.Zero(t, conn.routeCalls)
			require.Zero(t, inv.calls)
		})
	}
}

func Test_UCI_AddContext_Unit(t *testing.T) {
	t.Run("returns the new section name", func(t *testing.T) {
		tests := []struct {
			name string
			raw  string
			want string
		}{
			{name: "plain", raw: "cfg123", want: "cfg123"},
			{name: "with a newline", raw: "cfg123\n", want: "cfg123"},
			{name: "with padding", raw: "  cfg123  \n", want: "cfg123"},
			{name: "quoted", raw: "'cfg123'", want: "cfg123"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				// Arrange
				conn := &fakeConnector{route: []string{"ssh"}}
				inv := &fakeInvoker{out: tt.raw}
				u := Open("network", conn)
				u.invocation = inv

				// Act
				got, err := u.AddContext(context.Background(), "interface")

				// Assert
				require.NoError(t, err)
				require.Equal(t, tt.want, got)
				require.Equal(t, []string{"uci", "add", "network", "interface"}, conn.prepareInput)
				require.Equal(t, "ssh", inv.command)
				require.Equal(t, []string{"P:uci", "P:add", "P:network", "P:interface"}, inv.arguments)
			})
		}
	})

	t.Run("rejects an unusable result", func(t *testing.T) {
		for _, raw := range []string{"", "   ", "''"} {
			// Arrange
			conn := &fakeConnector{route: []string{"ssh"}}
			inv := &fakeInvoker{out: raw}
			u := Open("network", conn)
			u.invocation = inv

			// Act
			got, err := u.AddContext(context.Background(), "interface")

			// Assert
			require.Equal(t, "", got)
			require.ErrorIs(t, err, ErrCantConvert)
		}
	})

	t.Run("rejects an invalid type", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{}
		inv := &fakeInvoker{}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		got, err := u.AddContext(context.Background(), "inter-face")

		// Assert
		require.Equal(t, "", got)
		require.ErrorIs(t, err, ErrInvalidArgument)
		require.ErrorIs(t, err, ErrMalformedType)
		require.EqualError(t, err, "uci: invalid argument, malformed type")
		require.Zero(t, conn.routeCalls)
		require.Zero(t, inv.calls)
	})
}

func Test_UCI_DeleteContext_Unit(t *testing.T) {
	tests := []struct {
		name string
		path []string
		want string
	}{
		{name: "section", path: []string{"lan"}, want: "network.lan"},
		{name: "section and option", path: []string{"lan", "proto"}, want: "network.lan.proto"},
		{name: "anonymous section", path: []string{"@rule[0]"}, want: "network.@rule[0]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			conn := &fakeConnector{route: []string{"ssh"}}
			inv := &fakeInvoker{}
			u := Open("network", conn)
			u.invocation = inv

			// Act
			err := u.DeleteContext(context.Background(), tt.path...)

			// Assert
			require.NoError(t, err)
			require.Equal(t, []string{"uci", "delete", tt.want}, conn.prepareInput)
			require.Equal(t, []string{"P:uci", "P:delete", "P:" + tt.want}, inv.arguments)
		})
	}

	t.Run("requires a section", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{}
		inv := &fakeInvoker{}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		err := u.DeleteContext(context.Background())

		// Assert
		require.ErrorIs(t, err, ErrInvalidArgument)
		require.ErrorIs(t, err, ErrMalformedPath)
		require.Zero(t, inv.calls)
	})

	t.Run("rejects too long path", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{}
		inv := &fakeInvoker{}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		err := u.DeleteContext(context.Background(), "lan", "proto", "extra")

		// Assert
		require.ErrorIs(t, err, ErrInvalidArgument)
		require.ErrorIs(t, err, ErrMalformedPath)
		require.Zero(t, inv.calls)
	})
}

func Test_UCI_ValueActions_Unit(t *testing.T) {
	for _, action := range valueActions {
		t.Run(action.name+"/valid", func(t *testing.T) {
			// Arrange
			conn := &fakeConnector{route: []string{"ssh"}}
			inv := &fakeInvoker{}
			u := Open("network", conn)
			u.invocation = inv

			// Act
			err := action.call(u, context.Background(), "static", "lan", "proto")

			// Assert
			require.NoError(t, err)
			require.Equal(t, 1, conn.clearCalls)
			require.Equal(t, "static", conn.clearInput)
			require.Equal(t, []string{"uci", action.command, "network.lan.proto=C:static"}, conn.prepareInput)
			require.Equal(t, []string{"P:uci", "P:" + action.command, "P:network.lan.proto=C:static"}, inv.arguments)
		})

		t.Run(action.name+"/blank value", func(t *testing.T) {
			for _, value := range []string{"", " ", "\t\n"} {
				// Arrange
				conn := &fakeConnector{}
				inv := &fakeInvoker{}
				u := Open("network", conn)
				u.invocation = inv

				// Act
				err := action.call(u, context.Background(), value, "lan", "proto")

				// Assert
				require.ErrorIs(t, err, ErrInvalidArgument)
				require.ErrorIs(t, err, ErrMalformedValue)
				require.EqualError(t, err, "uci: invalid argument, malformed value")
				require.Zero(t, conn.routeCalls)
				require.Zero(t, conn.clearCalls)
				require.Zero(t, inv.calls)
			}
		})

		t.Run(action.name+"/invalid path", func(t *testing.T) {
			paths := [][]string{nil, {"lan"}, {"lan", "proto", "extra"}}

			for _, path := range paths {
				// Arrange
				conn := &fakeConnector{}
				inv := &fakeInvoker{}
				u := Open("network", conn)
				u.invocation = inv

				// Act
				err := action.call(u, context.Background(), "static", path...)

				// Assert
				require.ErrorIs(t, err, ErrInvalidArgument)
				require.ErrorIs(t, err, ErrMalformedPath)
				require.Zero(t, inv.calls)
			}
		})
	}
}

func Test_UCI_ShowContext_Unit(t *testing.T) {
	t.Run("whole config", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{route: []string{"ssh"}}
		inv := &fakeInvoker{out: lines(
			"network.lan=interface",
			"network.lan.proto='static'",
		)}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		got, err := u.ShowContext(context.Background())

		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{"uci", "show", "network"}, conn.prepareInput)
		require.Equal(t, []string{"P:uci", "P:show", "P:network"}, inv.arguments)

		_, ok := got.Section("lan")
		require.True(t, ok)
	})

	t.Run("parses the config", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{route: []string{"ssh"}}
		inv := &fakeInvoker{out: lines(
			"network.lan=interface",
			"network.lan.proto='static'",
			"network.lan.dns='8.8.8.8' '1.1.1.1'",
		)}
		u := Open("network", conn)
		u.invocation = inv
		ctx := context.WithValue(context.Background(), ctxKey{}, "show")

		// Act
		got, err := u.ShowContext(ctx, "lan")

		// Assert
		require.NoError(t, err)
		require.Equal(t, 1, conn.prepareCalls)
		require.Equal(t, []string{"uci", "show", "network.lan"}, conn.prepareInput)
		require.Zero(t, conn.delimitCalls)
		require.Same(t, ctx, inv.ctx)
		require.Equal(t, []string{"P:uci", "P:show", "P:network.lan"}, inv.arguments)

		section, ok := got.Section("lan")
		require.True(t, ok)
		require.Equal(t, "interface", section.Type())

		proto, ok := section.Option("proto")
		require.True(t, ok)
		require.Equal(t, "static", proto.Value())

		dns, ok := section.Option("dns")
		require.True(t, ok)
		require.Equal(t, []string{"8.8.8.8", "1.1.1.1"}, dns.List())

		interfaces, ok := got.FilterByType("interface")
		require.True(t, ok)
		require.Equal(t, []Section{section}, interfaces)
	})

	t.Run("rejects an unusable result", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{route: []string{"ssh"}}
		inv := &fakeInvoker{out: "not a config"}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		got, err := u.ShowContext(context.Background(), "lan")

		// Assert
		require.Equal(t, Config{}, got)
		require.ErrorIs(t, err, ErrCantConvert)
	})

	t.Run("rejects an option path", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{}
		inv := &fakeInvoker{}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		_, err := u.ShowContext(context.Background(), "lan", "proto")

		// Assert
		require.ErrorIs(t, err, ErrInvalidArgument)
		require.ErrorIs(t, err, ErrMalformedPath)
		require.Zero(t, conn.routeCalls)
		require.Zero(t, inv.calls)
	})

	t.Run("rejects too long path", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{}
		inv := &fakeInvoker{}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		_, err := u.ShowContext(context.Background(), "lan", "proto", "extra")

		// Assert
		require.ErrorIs(t, err, ErrInvalidArgument)
		require.ErrorIs(t, err, ErrMalformedPath)
		require.Zero(t, inv.calls)
	})
}

func Test_UCI_GetContext_Unit(t *testing.T) {
	t.Run("section returns its type", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{route: []string{"ssh"}, delimitValue: "D"}
		inv := &fakeInvoker{out: "interface\n"}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		got, err := u.GetContext(context.Background(), "lan")

		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{"interface"}, got)
		require.Equal(t, 1, conn.delimitCalls)
		require.Equal(t, []string{"uci", "-d", "D", "get", "network.lan"}, conn.prepareInput)
		require.Equal(t, []string{"P:uci", "P:-d", "P:D", "P:get", "P:network.lan"}, inv.arguments)
	})

	t.Run("option returns its list", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{route: []string{"ssh"}, delimitValue: "D"}
		inv := &fakeInvoker{out: "'8.8.8.8'\n'1.1.1.1'\n"}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		got, err := u.GetContext(context.Background(), "lan", "dns")

		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{"8.8.8.8", "1.1.1.1"}, got)
		require.Equal(t, []string{"uci", "-d", "D", "get", "network.lan.dns"}, conn.prepareInput)
	})

	t.Run("rejects an unusable result", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{route: []string{"ssh"}, delimitValue: "D"}
		inv := &fakeInvoker{out: "  "}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		got, err := u.GetContext(context.Background(), "lan")

		// Assert
		require.Nil(t, got)
		require.ErrorIs(t, err, ErrCantConvert)
	})

	t.Run("rejects an unusable option list", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{route: []string{"ssh"}, delimitValue: "D"}
		inv := &fakeInvoker{out: "''"}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		got, err := u.GetContext(context.Background(), "lan", "dns")

		// Assert
		require.Nil(t, got)
		require.ErrorIs(t, err, ErrCantConvert)
	})

	t.Run("requires a section", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{}
		inv := &fakeInvoker{}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		_, err := u.GetContext(context.Background())

		// Assert
		require.ErrorIs(t, err, ErrInvalidArgument)
		require.ErrorIs(t, err, ErrMalformedPath)
		require.Zero(t, inv.calls)
	})

	t.Run("rejects too long path", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{}
		inv := &fakeInvoker{}
		u := Open("network", conn)
		u.invocation = inv

		// Act
		_, err := u.GetContext(context.Background(), "lan", "proto", "extra")

		// Assert
		require.ErrorIs(t, err, ErrInvalidArgument)
		require.ErrorIs(t, err, ErrMalformedPath)
		require.Zero(t, inv.calls)
	})
}

func Test_UCI_ProcessError_Unit(t *testing.T) {
	tests := []struct {
		name    string
		code    int
		message string
		want    error
		wantMsg string
	}{
		{name: "out of memory", message: "uci: Out of memory while reading", want: ErrOutOfMemory},
		{name: "bad syntax", message: "uci: Invalid argument", want: ErrBadSyntax},
		{name: "permission denied", message: "uci: I/O error", want: ErrPermissionDenied},
		{name: "damaged file", message: "uci: Parse error at line 1", want: ErrDamagedFile},
		{name: "not found", message: "uci: Entry not found", want: ErrNotFound},
		{name: "not installed", code: 127, message: "exit status 127", want: ErrNotInstalled},
		{name: "connection unavailable", code: 255, message: "connection closed", want: ErrConnectionUnavailable},
		{name: "other failure", code: 1, message: "boom", wantMsg: "uci: boom"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			conn := &fakeConnector{route: []string{"ssh"}}
			inv := &fakeInvoker{code: tt.code, err: errors.New(tt.message)}
			u := Open("network", conn)
			u.invocation = inv

			// Act
			err := u.CommitContext(context.Background(), "lan")

			// Assert
			require.Error(t, err)
			if tt.want != nil {
				require.Equal(t, tt.want, err)
			} else {
				require.EqualError(t, err, tt.wantMsg)
			}
		})
	}
}

func Test_UCI_BrokenCommand_Unit(t *testing.T) {
	routes := []struct {
		name  string
		route []string
	}{
		{name: "no credentials and no remote arguments", route: nil},
		{name: "only the binary", route: []string{"ssh"}},
	}

	for _, action := range allCalls {
		for _, tt := range routes {
			t.Run(action.name+"/"+tt.name, func(t *testing.T) {
				// Arrange
				conn := &fakeConnector{route: tt.route, prepareNil: true}
				inv := &fakeInvoker{}
				u := Open("network", conn)
				u.invocation = inv

				// Act
				err := action.call(u, context.Background())

				// Assert
				require.Equal(t, ErrBrokenCommand, err)
				require.Zero(t, inv.calls)
			})
		}
	}
}

func Test_UCI_InvalidTarget_Unit(t *testing.T) {
	for _, tt := range allCalls {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			conn := &fakeConnector{}
			inv := &fakeInvoker{}
			u := Open("net-work", conn)
			u.invocation = inv

			// Act
			err := tt.call(u, context.Background())

			// Assert
			require.ErrorIs(t, err, ErrInvalidArgument)
			require.ErrorIs(t, err, ErrMalformedPath)
			require.EqualError(t, err, "uci: invalid argument, malformed path")
			require.Zero(t, conn.routeCalls)
			require.Zero(t, inv.calls)
		})
	}
}

func Test_UCI_Uninitialized_Unit(t *testing.T) {
	// Arrange
	u := &UCI{}

	for _, tt := range allCalls {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			err := tt.call(u, context.Background())

			// Assert
			require.Equal(t, ErrNotInitialized, err)
		})
	}
}

func Test_UCI_Close_Unit(t *testing.T) {
	t.Run("closes the connection", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{}
		u := Open("network", conn)

		// Act
		err := u.Close()

		// Assert
		require.NoError(t, err)
		require.True(t, conn.closed)
	})

	t.Run("returns the connection error", func(t *testing.T) {
		// Arrange
		errClose := errors.New("close failed")
		conn := &fakeConnector{closeErr: errClose}
		u := Open("network", conn)

		// Act
		err := u.Close()

		// Assert
		require.ErrorIs(t, err, errClose)
		require.True(t, conn.closed)
	})

	t.Run("uninitialized does not touch the connection", func(t *testing.T) {
		// Arrange
		conn := &fakeConnector{}
		u := &UCI{connection: conn}

		// Act
		err := u.Close()

		// Assert
		require.Equal(t, ErrNotInitialized, err)
		require.False(t, conn.closed)
	})
}
