package uci

import (
	"context"
	"errors"
	"testing"

	"github.com/nomssc/go-openwrt/tools/rpc"
	"github.com/stretchr/testify/require"
)

func testContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	return ctx
}

type call struct {
	command   string
	arguments []string
}

type fakeCaller struct {
	calls  []call
	stdout string
	err    error

	closed bool
}

func (f *fakeCaller) Query(command string, arguments []string) (string, error) {
	return f.QueryContext(context.Background(), command, arguments)
}

func (f *fakeCaller) QueryContext(_ context.Context, command string, arguments []string) (string, error) {
	f.calls = append(f.calls, call{command: command, arguments: arguments})

	return f.stdout, f.err
}

func (f *fakeCaller) Close() error {
	f.closed = true

	return f.err
}

func requireCall(t *testing.T, f *fakeCaller, command string, arguments ...string) {
	t.Helper()

	require.Len(t, f.calls, 1)
	require.Equal(t, command, f.calls[0].command)
	require.Equal(t, arguments, f.calls[0].arguments)
}

func Test_UCI_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		target   string
		run      func(t *testing.T, u *UCI) error
		wantArgs []string
		wantErr  error
	}{
		// valid calls
		{
			name:     "commit whole configuration",
			run:      func(t *testing.T, u *UCI) error { return u.CommitContext(testContext(t)) },
			wantArgs: []string{"commit", "network"},
		},
		{
			name:     "commit section",
			run:      func(t *testing.T, u *UCI) error { return u.CommitContext(testContext(t), "lan") },
			wantArgs: []string{"commit", "network.lan"},
		},
		{
			name:     "revert whole configuration",
			run:      func(t *testing.T, u *UCI) error { return u.RevertContext(testContext(t)) },
			wantArgs: []string{"revert", "network"},
		},
		{
			name:     "revert section",
			run:      func(t *testing.T, u *UCI) error { return u.RevertContext(testContext(t), "lan") },
			wantArgs: []string{"revert", "network.lan"},
		},
		{
			name:     "delete section",
			run:      func(t *testing.T, u *UCI) error { return u.DeleteContext(testContext(t), "lan") },
			wantArgs: []string{"delete", "network.lan"},
		},
		{
			name: "set option",
			run: func(t *testing.T, u *UCI) error {
				return u.SetContext(testContext(t), "static", "lan", "proto")
			},
			wantArgs: []string{"set", "network.lan.proto=static"},
		},
		{
			name: "add list value",
			run: func(t *testing.T, u *UCI) error {
				return u.AddListContext(testContext(t), "1.1.1.1", "lan", "dns")
			},
			wantArgs: []string{"add_list", "network.lan.dns=1.1.1.1"},
		},
		{
			name: "delete list value",
			run: func(t *testing.T, u *UCI) error {
				return u.DeleteListContext(testContext(t), "1.1.1.1", "lan", "dns")
			},
			wantArgs: []string{"del_list", "network.lan.dns=1.1.1.1"},
		},
		{
			name: "add anonymous section",
			run: func(t *testing.T, u *UCI) error {
				name, err := u.AddContext(testContext(t), "rule")
				require.Equal(t, "cfg0a1b2", name)

				return err
			},
			wantArgs: []string{"add", "network", "rule"},
		},

		// invalid arguments
		{
			name: "commit rejects an invalid path",
			run: func(t *testing.T, u *UCI) error {
				return u.CommitContext(testContext(t), "la-n")
			},
			wantErr: ErrArgumentsMalformed,
		},
		{
			name: "revert rejects an invalid path",
			run: func(t *testing.T, u *UCI) error {
				return u.RevertContext(testContext(t), "la-n")
			},
			wantErr: ErrArgumentsMalformed,
		},
		{
			name: "delete requires a path beyond the configuration",
			run: func(t *testing.T, u *UCI) error {
				return u.DeleteContext(testContext(t))
			},
			wantErr: ErrArgumentsMalformed,
		},
		{
			name: "set requires a section and an option",
			run: func(t *testing.T, u *UCI) error {
				return u.SetContext(testContext(t), "static", "lan")
			},
			wantErr: ErrArgumentsMalformed,
		},
		{
			name: "set rejects an empty value",
			run: func(t *testing.T, u *UCI) error {
				return u.SetContext(testContext(t), " ", "lan", "proto")
			},
			wantErr: ErrArgumentsMalformed,
		},
		{
			name: "add list rejects an empty value",
			run: func(t *testing.T, u *UCI) error {
				return u.AddListContext(testContext(t), "", "lan", "dns")
			},
			wantErr: ErrArgumentsMalformed,
		},
		{
			name: "delete list rejects an empty value",
			run: func(t *testing.T, u *UCI) error {
				return u.DeleteListContext(testContext(t), "\t", "lan", "dns")
			},
			wantErr: ErrArgumentsMalformed,
		},
		{
			name: "add rejects an invalid type",
			run: func(t *testing.T, u *UCI) error {
				_, err := u.AddContext(testContext(t), "ru-le")

				return err
			},
			wantErr: ErrArgumentsMalformed,
		},
		{
			name:   "add rejects an invalid target",
			target: "net-work",
			run: func(t *testing.T, u *UCI) error {
				_, err := u.AddContext(testContext(t), "rule")

				return err
			},
			wantErr: ErrArgumentsMalformed,
		},
		{
			name: "show rejects a path deeper than a section",
			run: func(t *testing.T, u *UCI) error {
				_, err := u.ShowContext(testContext(t), "lan", "proto", "extra")

				return err
			},
			wantErr: ErrArgumentsMalformed,
		},
		{
			name: "get requires a path beyond the configuration",
			run: func(t *testing.T, u *UCI) error {
				_, err := u.GetContext(testContext(t))

				return err
			},
			wantErr: ErrArgumentsMalformed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			target := tt.target
			if target == "" {
				target = "network"
			}

			fake := &fakeCaller{stdout: "cfg0a1b2"}
			u := New(target, fake)

			err := tt.run(t, u)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Empty(t, fake.calls, "uci must not be invoked when validation fails")

				return
			}

			require.NoError(t, err)
			requireCall(t, fake, binary, tt.wantArgs...)
		})
	}
}

func Test_UCI_ShowContext_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		stdout    string
		err       error
		wantArgs  []string
		wantErr   error
		wantCheck func(t *testing.T, config Config)
	}{
		// valid output
		{
			name:     "parses the configuration",
			stdout:   "network.lan=interface\nnetwork.lan.proto='static'\nnetwork.lan.dns='1.1.1.1'\x1f'8.8.8.8'",
			wantArgs: []string{"-d", delimiter, "show", "network"},
			wantCheck: func(t *testing.T, config Config) {
				t.Helper()

				section, ok := config.Section("lan")
				require.True(t, ok)
				require.Equal(t, "interface", section.Type())

				dns, ok := section.Option("dns")
				require.True(t, ok)
				require.Equal(t, []string{"1.1.1.1", "8.8.8.8"}, dns.List())
			},
		},

		// invalid output and caller errors
		{
			name:    "reports unparsable output",
			stdout:  "not a config",
			wantErr: ErrContentsDamaged,
		},
		{
			name:    "maps a caller error",
			err:     errors.New("uci: Entry not found"),
			wantErr: ErrPathNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeCaller{stdout: tt.stdout, err: tt.err}
			u := New("network", fake)

			config, err := u.ShowContext(testContext(t))

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)

				return
			}

			require.NoError(t, err)
			requireCall(t, fake, binary, tt.wantArgs...)

			if tt.wantCheck != nil {
				tt.wantCheck(t, config)
			}
		})
	}
}

func Test_UCI_GetContext_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		stdout   string
		path     []string
		want     []string
		wantArgs []string
		wantErr  error
	}{
		// section and option paths
		{
			name:     "section returns its type",
			stdout:   "interface",
			path:     []string{"lan"},
			want:     []string{"interface"},
			wantArgs: []string{"-d", delimiter, "get", "network.lan"},
		},
		{
			name:     "option returns its values",
			stdout:   "1.1.1.1\x1f'My Wifi'",
			path:     []string{"lan", "dns"},
			want:     []string{"1.1.1.1", "My Wifi"},
			wantArgs: []string{"-d", delimiter, "get", "network.lan.dns"},
		},

		// invalid output
		{
			name:    "reports an unparsable section type",
			stdout:  "inter-face",
			path:    []string{"lan"},
			wantErr: ErrContentsDamaged,
		},
		{
			name:    "reports an empty option",
			stdout:  "",
			path:    []string{"lan", "dns"},
			wantErr: ErrContentsDamaged,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeCaller{stdout: tt.stdout}
			u := New("network", fake)

			got, err := u.GetContext(testContext(t), tt.path...)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
			requireCall(t, fake, binary, tt.wantArgs...)
		})
	}
}

func Test_wrapError_Unit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want error
	}{
		// known uci errors
		{name: "out of memory", in: "uci: Out of memory", want: ErrMemoryRanDry},
		{name: "invalid argument", in: "uci: Invalid argument", want: ErrArgumentsMalformed},
		{name: "io error", in: "uci: I/O error", want: ErrPermissionsMissed},
		{name: "parse error", in: "uci: Parse error", want: ErrContentsDamaged},
		{name: "entry not found", in: "uci: Entry not found", want: ErrPathNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.ErrorIs(t, wrapError(errors.New(tt.in)), tt.want)
		})
	}

	t.Run("unknown errors are preserved", func(t *testing.T) {
		t.Parallel()

		base := errors.New("boom")

		err := wrapError(base)

		require.ErrorIs(t, err, base)
		require.EqualError(t, err, "go-uci: process failed (boom)")
	})
}

func Test_New_Unit(t *testing.T) {
	t.Parallel()

	t.Run("defaults to the local caller", func(t *testing.T) {
		t.Parallel()

		_, ok := New("network").remote.(*rpc.Default)
		require.True(t, ok)
	})

	t.Run("uses the provided caller", func(t *testing.T) {
		t.Parallel()

		fake := &fakeCaller{}

		require.Equal(t, fake, New("network", fake).remote)
	})
}

func Test_UCI_Close_Unit(t *testing.T) {
	t.Parallel()

	t.Run("closes the caller", func(t *testing.T) {
		t.Parallel()

		fake := &fakeCaller{}

		require.NoError(t, New("network", fake).Close())
		require.True(t, fake.closed)
	})

	t.Run("propagates the close error", func(t *testing.T) {
		t.Parallel()

		boom := errors.New("boom")

		require.ErrorIs(t, New("network", &fakeCaller{err: boom}).Close(), boom)
	})
}
