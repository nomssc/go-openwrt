package connection

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_NewConnectionDefault_Unit(t *testing.T) {
	// Act
	c := NewConnectionDefault()

	// Assert
	require.NotNil(t, c)
	require.NoError(t, c.Close())
}

func Test_ConnectionDefault_Route_Unit(t *testing.T) {
	// Arrange
	c := NewConnectionDefault()

	// Act
	got := c.Route()

	// Assert
	require.Equal(t, []string{}, got)

	// A route is a fresh list on every call.
	mutated := append(got, "mutated")

	require.Equal(t, []string{"mutated"}, mutated)
	require.Equal(t, []string{}, c.Route())
}

func Test_ConnectionDefault_PrepareRemote_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: []string{}, want: []string{}},
		{name: "one argument", in: []string{"uci"}, want: []string{"uci"}},
		{name: "several arguments", in: []string{"uci", "show", "network"}, want: []string{"uci", "show", "network"}},
		{name: "shell syntax is passed through", in: []string{"a b", "it's", "$(reboot)"}, want: []string{"a b", "it's", "$(reboot)"}},
		{name: "empty argument", in: []string{""}, want: []string{""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			c := NewConnectionDefault()

			// Act
			got := c.PrepareRemote(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_ConnectionDefault_ClearSymbols_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "space only", in: " ", want: ""},
		{name: "whitespace only", in: " \t\n", want: ""},
		{name: "plain value", in: "network", want: "'network'"},
		{name: "spaces are kept", in: "  a b  ", want: "'  a b  '"},
		{name: "single quote", in: "it's", want: `'it'\''s'`},
		{name: "quote only", in: "'", want: `''\'''`},
		{name: "two quotes", in: "a''b", want: `'a'\'''\''b'`},
		{name: "leading quote", in: "'a", want: `''\''a'`},
		{name: "double quote is not special", in: `a"b`, want: `'a"b'`},
		{name: "backslash is not special", in: `a\b`, want: `'a\b'`},
		{name: "command substitution is quoted", in: "$(reboot)", want: "'$(reboot)'"},
		{name: "newline is kept", in: "a\nb", want: "'a\nb'"},
		{name: "non-ascii", in: "żółw 'x'", want: `'żółw '\''x'\'''`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			c := NewConnectionDefault()

			// Act
			got := c.ClearSymbols(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_ConnectionDefault_Delimit_Unit(t *testing.T) {
	// Arrange
	c := NewConnectionDefault()

	// Act
	got := c.Delimit()

	// Assert
	require.Equal(t, "' '", got)
}

func Test_ConnectionDefault_Uninitialized_Unit(t *testing.T) {
	// Arrange
	c := &ConnectionDefault{}

	tests := []struct {
		name string
		call func()
	}{
		{name: "Close", call: func() { _ = c.Close() }},
		{name: "Route", call: func() { _ = c.Route() }},
		{name: "PrepareRemote", call: func() { _ = c.PrepareRemote([]string{"uci"}) }},
		{name: "ClearSymbols", call: func() { _ = c.ClearSymbols("value") }},
		{name: "Delimit", call: func() { _ = c.Delimit() }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act & Assert
			require.PanicsWithValue(t, ErrNotInitialized, tt.call)
		})
	}
}

func Test_ConnectionSSH_Route_Unit(t *testing.T) {
	// Arrange
	c := NewConnectionSSH("root", "192.168.1.1", 22, "/root/.ssh/id")

	// Act
	got := c.Route()

	// Assert
	require.Equal(t, "ssh", got[0])
	require.Equal(t, []string{
		"-i", "/root/.ssh/id",
		"-p", "22",
		"root@192.168.1.1",
	}, got[len(got)-5:])

	for _, option := range []string{
		"BatchMode=yes",
		"IdentitiesOnly=yes",
		"PasswordAuthentication=no",
		"KbdInteractiveAuthentication=no",
		"StrictHostKeyChecking=accept-new",
		"ConnectTimeout=5",
		"ControlMaster=auto",
		"ControlPersist=5m",
		"LogLevel=ERROR",
		"-T",
	} {
		require.Contains(t, got, option)
	}
}

func Test_ConnectionSSH_ControlPath_Unit(t *testing.T) {
	// Arrange
	first := NewConnectionSSH("root", "router.lan", 22, "/k")
	same := NewConnectionSSH("root", "router.lan", 22, "/k")
	otherPort := NewConnectionSSH("root", "router.lan", 2222, "/k")
	otherUser := NewConnectionSSH("admin", "router.lan", 22, "/k")

	firstControl := controlPathFrom(t, first.Route())

	// Assert
	require.Equal(t, firstControl, controlPathFrom(t, same.Route()))
	require.NotEqual(t, firstControl, controlPathFrom(t, otherPort.Route()))
	require.NotEqual(t, firstControl, controlPathFrom(t, otherUser.Route()))
	require.Equal(t, filepath.Clean(os.TempDir()), filepath.Dir(firstControl))
	require.True(t, strings.HasPrefix(filepath.Base(firstControl), "pwssh-"))
}

func Test_ConnectionSSH_PrepareRemote_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: []string{}, want: nil},
		{name: "one argument", in: []string{"uci"}, want: []string{"'uci'"}},
		{name: "several arguments", in: []string{"uci", "show", "network"}, want: []string{"'uci'", "'show'", "'network'"}},
		{name: "argument with a space", in: []string{"a b"}, want: []string{"'a b'"}},
		{name: "empty argument", in: []string{""}, want: []string{"''"}},
		{name: "empty argument between others", in: []string{"a", "", "b"}, want: []string{"'a'", "''", "'b'"}},
		{name: "already escaped quote", in: []string{`it'\''s`}, want: []string{`'it'\''s'`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			c := NewConnectionSSH("root", "h", 22, "k")

			// Act
			got := c.PrepareRemote(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
		})
	}

	t.Run("does not mutate the input", func(t *testing.T) {
		// Arrange
		c := NewConnectionSSH("root", "h", 22, "k")
		in := []string{"uci", "show"}

		// Act
		got := c.PrepareRemote(in)
		got[0] = "changed"

		// Assert
		require.Equal(t, []string{"uci", "show"}, in)
	})
}

func Test_ConnectionSSH_ClearSymbols_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "space only", in: " ", want: ""},
		{name: "whitespace only", in: " \t\n", want: ""},
		{name: "plain value", in: "network", want: "network"},
		{name: "spaces are kept", in: "  a b  ", want: "  a b  "},
		{name: "single quote", in: "it's", want: `it'\''s`},
		{name: "quote only", in: "'", want: `'\''`},
		{name: "two quotes", in: "a''b", want: `a'\'''\''b`},
		{name: "leading quote", in: "'a", want: `'\''a`},
		{name: "double quote is not special", in: `a"b`, want: `a"b`},
		{name: "backslash is not special", in: `a\b`, want: `a\b`},
		{name: "command substitution is kept", in: "$(reboot)", want: "$(reboot)"},
		{name: "newline is kept", in: "a\nb", want: "a\nb"},
		{name: "non-ascii", in: "żółw 'x'", want: `żółw '\''x'\''`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			c := NewConnectionSSH("root", "h", 22, "k")

			// Act
			got := c.ClearSymbols(tt.in)

			// Assert
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_ConnectionSSH_Delimit_Unit(t *testing.T) {
	// Arrange
	c := NewConnectionSSH("root", "h", 22, "k")

	// Act
	got := c.Delimit()

	// Assert
	require.Equal(t, `'\'' '\''`, got)
}

func Test_ConnectionSSH_Close_Unit(t *testing.T) {
	t.Run("without a control path it does nothing", func(t *testing.T) {
		// Arrange
		c := NewConnectionSSH("root", "192.168.1.1", 22, "/k")
		c.control = ""

		// Act
		err := c.Close()

		// Assert
		require.NoError(t, err)
	})

	t.Run("removes the control file even when ssh is unavailable", func(t *testing.T) {
		// Arrange
		c := NewConnectionSSH("root", "192.168.1.1", 22, "/k")
		c.binary = filepath.Join(t.TempDir(), "missing-ssh")
		c.control = filepath.Join(t.TempDir(), "control")
		require.NoError(t, os.WriteFile(c.control, []byte("socket"), 0o600))

		// Act
		err := c.Close()

		// Assert
		require.NoError(t, err)
		_, statErr := os.Stat(c.control)
		require.True(t, os.IsNotExist(statErr))
	})
}

func Test_ConnectionSSH_Uninitialized_Unit(t *testing.T) {
	// Arrange
	c := &ConnectionSSH{}

	tests := []struct {
		name string
		call func()
	}{
		{name: "Close", call: func() { _ = c.Close() }},
		{name: "Route", call: func() { _ = c.Route() }},
		{name: "PrepareRemote", call: func() { _ = c.PrepareRemote([]string{"uci"}) }},
		{name: "ClearSymbols", call: func() { _ = c.ClearSymbols("value") }},
		{name: "Delimit", call: func() { _ = c.Delimit() }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act & Assert
			require.PanicsWithValue(t, ErrNotInitialized, tt.call)
		})
	}
}

func controlPathFrom(t *testing.T, route []string) string {
	t.Helper()

	for _, argument := range route {
		if strings.HasPrefix(argument, "ControlPath=") {
			return strings.TrimPrefix(argument, "ControlPath=")
		}
	}

	t.Fatal("ssh route has no ControlPath option")
	return ""
}
