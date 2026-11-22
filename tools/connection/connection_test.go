package connection

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)


// sshBaseOptions is what every ssh call has to start with, before the
// multiplexing options that are added per connection.
var sshBaseOptions = []string{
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

// expectedSSHOptions returns the full option slice that NewConnectionSSH
// builds for the given user, address, and port. The ControlPath is derived
// from the same hash, so it matches what the connection produces.
func expectedSSHOptions(user, address string, port int) []string {
	hash := sha256.Sum256([]byte(fmt.Sprintf("%s@%s:%d", user, address, port)))
	control := filepath.Join(os.TempDir(), fmt.Sprintf("pwssh-%x", hash[:8]))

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
		"-o", "ControlMaster=auto",
		"-o", "ControlPath=" + control,
		"-o", "ControlPersist=5m",
		"-T",
	}
}

// Escaping holds the values that the quoting has to survive. The values are
// shared by both connections.
var escaping = []struct {
	name string
	in   string
	want string // The value with every quote escaped, and nothing else changed.
}{
	{name: "plain word", in: "network", want: "network"},
	{name: "with a space", in: "a b", want: "a b"},
	{name: "with spaces around", in: "  a  ", want: "  a  "},
	{name: "one quote", in: "it's", want: `it'\''s`},
	{name: "quote at the start", in: "'a", want: `'\''a`},
	{name: "quote at the end", in: "a'", want: `a'\''`},
	{name: "only a quote", in: "'", want: `'\''`},
	{name: "two quotes in a row", in: "a''b", want: `a'\'''\''b`},
	{name: "already escaped quote", in: `a'\''b`, want: `a'\''\'\'''\''b`},
	{name: "double quote is kept", in: `a"b`, want: `a"b`},
	{name: "backslash is kept", in: `a\b`, want: `a\b`},
	{name: "dollar is kept", in: "$(reboot)", want: "$(reboot)"},
	{name: "backtick is kept", in: "`reboot`", want: "`reboot`"},
	{name: "semicolon is kept", in: "a; reboot #", want: "a; reboot #"},
	{name: "quote and a command", in: "a'; reboot #", want: `a'\''; reboot #`},
	{name: "newline is kept", in: "a\nb", want: "a\nb"},
	{name: "tab inside", in: "a\tb", want: "a\tb"},
	{name: "non-ascii", in: "żółw 'x'", want: `żółw '\''x'\''`},
	{name: "unquoted text with an equals sign", in: "a='b'", want: `a='\''b'\''`},
}

var blanks = []string{"", " ", "   ", "\t", "\n", " \t\n"}

func Test_NewConnectionDefault_Unit(t *testing.T) {
	got := NewConnectionDefault()

	require.NotNil(t, got)
	require.Equal(t, &ConnectionDefault{}, got)
}

func Test_NewConnectionSSH_Unit(t *testing.T) {
	tests := []struct {
		name    string
		user    string
		address string
		port    int
		key     string
	}{
		// Valid
		{name: "usual values", user: "root", address: "192.168.1.1", port: 22, key: "/root/.ssh/id"},
		{name: "host name", user: "admin", address: "router.lan", port: 2222, key: "/home/a/key"},

		// New only stores what it is given: Route refuses the values that are not usable
		{name: "empty values", user: "", address: "", port: 0, key: ""},
		{name: "negative port", user: "root", address: "192.168.1.1", port: -1, key: "/k"},
		{name: "blank values", user: " ", address: " ", port: 22, key: " "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewConnectionSSH(tt.user, tt.address, tt.port, tt.key)

			require.NotNil(t, got)
			require.Equal(t, tt.user, got.user)
			require.Equal(t, tt.address, got.address)
			require.Equal(t, tt.port, got.port)
			require.Equal(t, tt.key, got.key)
			require.Equal(t, "ssh", got.binary)
			require.Equal(t, expectedSSHOptions(tt.user, tt.address, tt.port), got.options)
		})
	}

	t.Run("every call has its own options", func(t *testing.T) {
		a := NewConnectionSSH("root", "h", 22, "/k")
		b := NewConnectionSSH("root", "h", 22, "/k")

		a.options[1] = "changed"

		require.Equal(t, expectedSSHOptions("root", "h", 22), b.options)
	})
}

func Test_ConnectionDefault_Route_Unit(t *testing.T) {
	got := NewConnectionDefault().Route()

	// The command is run as it is, so there is nothing to put before it. The
	// result is an empty list and not a missing one.
	require.NotNil(t, got)
	require.Empty(t, got)

	t.Run("a zero connection gives the same", func(t *testing.T) {
		require.Equal(t, []string{}, (&ConnectionDefault{}).Route())
	})

	t.Run("every call gives its own list", func(t *testing.T) {
		c := NewConnectionDefault()

		first := c.Route()
		first = append(first, "changed")

		require.Equal(t, []string{}, c.Route())
		require.Equal(t, []string{"changed"}, first)
	})
}

func Test_ConnectionDefault_PrepareRemote_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		// Valid
		{name: "one argument", in: []string{"uci"}, want: []string{"uci"}},
		{name: "several arguments", in: []string{"uci", "show", "network"}, want: []string{"uci", "show", "network"}},
		{name: "arguments are not quoted", in: []string{"a b", "it's", "$(x)"}, want: []string{"a b", "it's", "$(x)"}},
		{name: "empty argument", in: []string{""}, want: []string{""}},
		{name: "empty arguments between others", in: []string{"a", "", "b"}, want: []string{"a", "", "b"}},

		// Invalid
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: []string{}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewConnectionDefault().PrepareRemote(tt.in)

			require.Equal(t, tt.want, got)

			if tt.want == nil {
				require.Nil(t, got)
			}
		})
	}

	t.Run("does not change what it is given", func(t *testing.T) {
		in := []string{"uci", "show"}

		_ = NewConnectionDefault().PrepareRemote(in)

		require.Equal(t, []string{"uci", "show"}, in)
	})
}

func Test_ConnectionDefault_ClearSymbols_Unit(t *testing.T) {
	c := NewConnectionDefault()

	// Valid: the value is escaped and put in quotes, because it is given to a
	// shell as one word.
	for _, tt := range escaping {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, "'"+tt.want+"'", c.ClearSymbols(tt.in))
		})
	}

	// Invalid
	for _, in := range blanks {
		t.Run("blank "+strings.ReplaceAll(strings.ReplaceAll(in, "\n", `\n`), "\t", `\t`)+"|", func(t *testing.T) {
			require.Equal(t, "", c.ClearSymbols(in))
		})
	}
}

func Test_ConnectionDefault_Delimit_Unit(t *testing.T) {
	require.Equal(t, "' '", NewConnectionDefault().Delimit())
}

func Test_ConnectionSSH_Route_Unit(t *testing.T) {
	tests := []struct {
		name    string
		user    string
		address string
		port    int
		key     string
	}{
		// Valid
		{name: "usual values", user: "root", address: "192.168.1.1", port: 22, key: "/root/.ssh/id"},
		{name: "host name and another port", user: "admin", address: "router.lan", port: 2222, key: "/home/a/key"},
		{name: "lowest port", user: "root", address: "h", port: 1, key: "k"},
		{name: "highest port", user: "root", address: "h", port: 65535, key: "k"},
		{name: "ipv6 address", user: "root", address: "fe80::1", port: 22, key: "k"},
		{name: "key with a space is one argument", user: "root", address: "h", port: 22, key: "/my keys/id"},

		// Invalid
		{name: "empty user", user: "", address: "h", port: 22, key: "k"},
		{name: "blank user", user: "  ", address: "h", port: 22, key: "k"},
		{name: "tab user", user: "\t", address: "h", port: 22, key: "k"},
		{name: "empty address", user: "root", address: "", port: 22, key: "k"},
		{name: "blank address", user: "root", address: " ", port: 22, key: "k"},
		{name: "newline address", user: "root", address: "\n", port: 22, key: "k"},
		{name: "zero port", user: "root", address: "h", port: 0, key: "k"},
		{name: "negative port", user: "root", address: "h", port: -1, key: "k"},
		{name: "empty key", user: "root", address: "h", port: 22, key: ""},
		{name: "blank key", user: "root", address: "h", port: 22, key: "   "},
		{name: "tab key", user: "root", address: "h", port: 22, key: "\t"},
		{name: "nothing", user: "", address: "", port: 0, key: ""},
		{name: "only the user", user: "root"},
		{name: "only the port", port: 22},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewConnectionSSH(tt.user, tt.address, tt.port, tt.key).Route()

			// Invalid inputs produce nil from Route.
			if strings.TrimSpace(tt.user) == "" || strings.TrimSpace(tt.address) == "" || tt.port <= 0 || strings.TrimSpace(tt.key) == "" {
				require.Nil(t, got)
				return
			}

			expected := append(
				append([]string{"ssh"}, expectedSSHOptions(tt.user, tt.address, tt.port)...),
				"-i", tt.key, "-p", fmt.Sprintf("%d", tt.port), fmt.Sprintf("%s@%s", tt.user, tt.address),
			)

			require.Equal(t, expected, got)
		})
	}

	t.Run("every call gives its own list", func(t *testing.T) {
		c := NewConnectionSSH("root", "h", 22, "k")

		first := c.Route()
		first[1] = "changed"
		first[0] = "changed"

		second := c.Route()

		require.Equal(t, "ssh", second[0])
		require.Equal(t, "-o", second[1])
		require.Equal(t, expectedSSHOptions("root", "h", 22), c.options)
	})

	t.Run("route does not change the connection", func(t *testing.T) {
		c := NewConnectionSSH("root", "h", 22, "k")

		_ = c.Route()

		require.Equal(t, NewConnectionSSH("root", "h", 22, "k"), c)
	})

	t.Run("the options never allow a password", func(t *testing.T) {
		got := NewConnectionSSH("root", "h", 22, "k").Route()

		require.Contains(t, got, "BatchMode=yes")
		require.Contains(t, got, "PasswordAuthentication=no")
		require.Contains(t, got, "IdentitiesOnly=yes")
	})
}

func Test_ConnectionSSH_PrepareRemote_Unit(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		// Valid
		{name: "one argument", in: []string{"uci"}, want: []string{"'uci'"}},
		{name: "several arguments", in: []string{"uci", "show", "network"}, want: []string{"'uci'", "'show'", "'network'"}},
		{name: "argument with a space", in: []string{"a b"}, want: []string{"'a b'"}},
		{name: "empty argument", in: []string{""}, want: []string{"''"}},
		{name: "empty arguments between others", in: []string{"a", "", "b"}, want: []string{"'a'", "''", "'b'"}},
		{name: "order is kept", in: []string{"c", "a", "b"}, want: []string{"'c'", "'a'", "'b'"}},
		{name: "quotes inside are left to ClearSymbols", in: []string{`it'\''s`}, want: []string{`'it'\''s'`}},
		{name: "a delimiter", in: []string{`'\'' '\''`}, want: []string{`''\'' '\'''`}},

		// Invalid
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: []string{}, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewConnectionSSH("root", "h", 22, "k").PrepareRemote(tt.in)

			require.Equal(t, tt.want, got)

			if tt.want == nil {
				require.Nil(t, got)
			}
		})
	}

	t.Run("does not change what it is given", func(t *testing.T) {
		in := []string{"uci", "show"}

		_ = NewConnectionSSH("root", "h", 22, "k").PrepareRemote(in)

		require.Equal(t, []string{"uci", "show"}, in)
	})

	t.Run("result does not share storage with what it is given", func(t *testing.T) {
		in := []string{"uci", "show"}

		got := NewConnectionSSH("root", "h", 22, "k").PrepareRemote(in)
		got[0] = "changed"

		require.Equal(t, []string{"uci", "show"}, in)
	})

	t.Run("does not depend on the connection values", func(t *testing.T) {
		require.Equal(t, []string{"'a'"}, (&ConnectionSSH{}).PrepareRemote([]string{"a"}))
	})
}

func Test_ConnectionSSH_ClearSymbols_Unit(t *testing.T) {
	c := NewConnectionSSH("root", "h", 22, "k")

	// Valid: the value is only escaped, because PrepareRemote puts it in quotes.
	for _, tt := range escaping {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, c.ClearSymbols(tt.in))
		})
	}

	// Invalid
	for _, in := range blanks {
		t.Run("blank "+strings.ReplaceAll(strings.ReplaceAll(in, "\n", `\n`), "\t", `\t`)+"|", func(t *testing.T) {
			require.Equal(t, "", c.ClearSymbols(in))
		})
	}
}

func Test_ConnectionSSH_Delimit_Unit(t *testing.T) {
	require.Equal(t, `'\'' '\''`, NewConnectionSSH("root", "h", 22, "k").Delimit())
}

// Shell runs the command line in a shell and gives what it printed: the same
// thing a local shell, or the shell on the router behind ssh, does with it.
func shell(t *testing.T, line string) string {
	t.Helper()

	path, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no shell on this machine")
	}

	out, err := exec.Command(path, "-c", line).Output()
	require.NoError(t, err, "line %q", line)

	return string(out)
}

// The two connections must give a value to the shell as it was, whatever the
// value is. This is what keeps a value from becoming a command.
func Test_Connection_Quoting_Functional(t *testing.T) {
	values := []string{
		"plain", "a b", "it's", "'", "''", "'a'", `a"b`, `a\b`, "$(echo hacked)", "`echo hacked`",
		"a; echo hacked", "a'; echo hacked #", "a' ; echo hacked ; '", "a\nb", "*", "~", "$HOME", "!!", "żółw 'x'",
		`'\''`, "  spaces  ",
	}

	for _, v := range values {
		t.Run("default "+v, func(t *testing.T) {
			c := NewConnectionDefault()

			// The default connection gives the quoted value to the local shell.
			require.Equal(t, v, shell(t, "printf %s "+c.ClearSymbols(v)))
		})

		t.Run("ssh "+v, func(t *testing.T) {
			c := NewConnectionSSH("root", "h", 22, "k")

			// Ssh joins the arguments with spaces, and the shell on the router reads them.
			remote := c.PrepareRemote([]string{"printf", "%s", c.ClearSymbols(v)})

			require.Equal(t, v, shell(t, strings.Join(remote, " ")))
		})
	}

	t.Run("a value that is blank is not given at all", func(t *testing.T) {
		require.Equal(t, "", NewConnectionDefault().ClearSymbols(" "))
		require.Equal(t, "", NewConnectionSSH("root", "h", 22, "k").ClearSymbols(" "))
	})
}

// The delimiter is given to uci, which puts it between the values of an option.
// It has to arrive as ' ' so that the values can be read back as 'a' 'b'.
func Test_Connection_Delimit_Functional(t *testing.T) {
	t.Run("default connection gives it to uci as it is", func(t *testing.T) {
		require.Equal(t, "' '", NewConnectionDefault().Delimit())
	})

	t.Run("ssh connection gives ' ' after the shell on the router", func(t *testing.T) {
		c := NewConnectionSSH("root", "h", 22, "k")

		remote := c.PrepareRemote([]string{"printf", "%s", c.Delimit()})

		// The delimiter is put in quotes like any other argument, and the same
		// shell removes them again.
		require.Equal(t, "' '", shell(t, strings.Join(remote, " ")))
	})
}

func Test_ConnectionDefault_CloseContext_Unit(t *testing.T) {
	c := NewConnectionDefault()

	require.NoError(t, c.CloseContext(context.Background()))
}

func Test_ConnectionSSH_CloseContext_Unit(t *testing.T) {
	c := NewConnectionSSH("root", "192.168.1.1", 22, "/root/.ssh/id")

	require.NoError(t, c.CloseContext(context.Background()))
}
