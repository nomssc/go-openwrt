package initd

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

func Test_InitD_Unit(t *testing.T) {
	t.Parallel()

	boom := errors.New("boom")

	tests := []struct {
		name            string
		target          string
		callerErr       error
		run             func(ctx context.Context, i *InitD) error
		wantArgs        []string
		wantErrIs       []error
		wantErrContains string
	}{
		// valid service names
		{
			name:     "start",
			target:   "passwall",
			run:      func(ctx context.Context, i *InitD) error { return i.StartContext(ctx) },
			wantArgs: []string{"start"},
		},
		{
			name:     "stop",
			target:   "passwall",
			run:      func(ctx context.Context, i *InitD) error { return i.StopContext(ctx) },
			wantArgs: []string{"stop"},
		},
		{
			name:     "restart",
			target:   "passwall",
			run:      func(ctx context.Context, i *InitD) error { return i.RestartContext(ctx) },
			wantArgs: []string{"restart"},
		},
		{
			name:     "enable",
			target:   "passwall",
			run:      func(ctx context.Context, i *InitD) error { return i.EnableContext(ctx) },
			wantArgs: []string{"enable"},
		},
		{
			name:     "disable",
			target:   "passwall",
			run:      func(ctx context.Context, i *InitD) error { return i.DisableContext(ctx) },
			wantArgs: []string{"disable"},
		},

		// invalid service names
		{
			name:      "rejects an empty name",
			target:    "",
			run:       func(ctx context.Context, i *InitD) error { return i.StartContext(ctx) },
			wantErrIs: []error{ErrInvalidArgument, ErrMalformedPath},
		},
		{
			name:      "rejects a dash",
			target:    "pass-wall",
			run:       func(ctx context.Context, i *InitD) error { return i.StartContext(ctx) },
			wantErrIs: []error{ErrInvalidArgument, ErrMalformedPath},
		},
		{
			name:      "rejects a space",
			target:    "pass wall",
			run:       func(ctx context.Context, i *InitD) error { return i.StartContext(ctx) },
			wantErrIs: []error{ErrInvalidArgument, ErrMalformedPath},
		},
		{
			name:      "rejects a path separator",
			target:    "../passwall",
			run:       func(ctx context.Context, i *InitD) error { return i.StartContext(ctx) },
			wantErrIs: []error{ErrInvalidArgument, ErrMalformedPath},
		},

		// caller failures
		{
			name:            "wraps a caller error",
			target:          "passwall",
			callerErr:       boom,
			run:             func(ctx context.Context, i *InitD) error { return i.StopContext(ctx) },
			wantArgs:        []string{"stop"},
			wantErrIs:       []error{boom},
			wantErrContains: "init.d: ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeCaller{err: tt.callerErr}
			i := Open(tt.target, fake)

			err := tt.run(testContext(t), i)

			if len(tt.wantErrIs) != 0 {
				for _, target := range tt.wantErrIs {
					require.ErrorIs(t, err, target)
				}

				if tt.wantErrContains != "" {
					require.ErrorContains(t, err, tt.wantErrContains)
				}

				if tt.wantArgs == nil {
					require.Empty(t, fake.calls, "init.d must not be invoked when validation fails")

					return
				}
			} else {
				require.NoError(t, err)
			}

			require.Len(t, fake.calls, 1)
			require.Equal(t, "/etc/init.d/"+tt.target, fake.calls[0].command)
			require.Equal(t, tt.wantArgs, fake.calls[0].arguments)
		})
	}
}

func Test_Open_Unit(t *testing.T) {
	t.Parallel()

	t.Run("defaults to the local caller", func(t *testing.T) {
		t.Parallel()

		_, ok := Open("passwall").remote.(*rpc.Default)
		require.True(t, ok)
	})

	t.Run("uses the provided caller", func(t *testing.T) {
		t.Parallel()

		fake := &fakeCaller{}

		require.Equal(t, fake, Open("passwall", fake).remote)
	})
}

func Test_InitD_Close_Unit(t *testing.T) {
	t.Parallel()

	t.Run("closes the caller", func(t *testing.T) {
		t.Parallel()

		fake := &fakeCaller{}

		require.NoError(t, Open("passwall", fake).Close())
		require.True(t, fake.closed)
	})

	t.Run("propagates the close error", func(t *testing.T) {
		t.Parallel()

		boom := errors.New("boom")

		require.ErrorIs(t, Open("passwall", &fakeCaller{err: boom}).Close(), boom)
	})
}
