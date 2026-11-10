package connection

import (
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

func Test_NewConnectionSSH_Unit(t *testing.T) {
	tests := []struct {
		name    string
		user    string
		address string
		port    int
		key     string
	}{
		// Valid
		{name: "typical router", user: "root", address: "192.168.1.1", port: 22, key: "/home/me/.ssh/id_ed25519"},
		{name: "custom port", user: "admin", address: "router.lan", port: 2222, key: "/keys/router"},
		{name: "ipv6 address", user: "root", address: "fd00::1", port: 22, key: "/keys/router"},

		// The constructor does not validate its arguments
		{name: "empty values are stored as they are", user: "", address: "", port: 0, key: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewConnectionSSH(tt.user, tt.address, tt.port, tt.key)

			require.NotNil(t, got)
			require.Equal(t, &ConnectionSSH{
				user:    tt.user,
				address: tt.address,
				port:    tt.port,
				key:     tt.key,
				options: sshDefaultOptions(),
				binary:  "ssh",
			}, got)
		})
	}
}

func Test_ConnectionSSH_Credentials_Unit(t *testing.T) {
	tests := []struct {
		name    string
		conn    *ConnectionSSH
		want    []string
		wantErr error
	}{
		// Valid
		{
			name: "constructed connection",
			conn: NewConnectionSSH("root", "192.168.1.1", 22, "/home/me/.ssh/id_ed25519"),
			want: append(append([]string{"ssh"}, sshDefaultOptions()...),
				"-i", "/home/me/.ssh/id_ed25519", "-p", "22", "root@192.168.1.1"),
		},
		{
			name: "custom port",
			conn: NewConnectionSSH("admin", "router.lan", 2222, "/keys/router"),
			want: append(append([]string{"ssh"}, sshDefaultOptions()...),
				"-i", "/keys/router", "-p", "2222", "admin@router.lan"),
		},
		{
			name: "custom binary",
			conn: &ConnectionSSH{user: "root", address: "10.0.0.1", port: 22, key: "/k", options: []string{"-T"}, binary: "/usr/bin/ssh"},
			want: []string{"/usr/bin/ssh", "-T", "-i", "/k", "-p", "22", "root@10.0.0.1"},
		},
		{
			name: "empty but non-nil options",
			conn: &ConnectionSSH{user: "root", address: "10.0.0.1", port: 22, key: "/k", options: []string{}, binary: "ssh"},
			want: []string{"ssh", "-i", "/k", "-p", "22", "root@10.0.0.1"},
		},

		// Invalid
		{
			name:    "empty user",
			conn:    &ConnectionSSH{user: "", address: "10.0.0.1", port: 22, key: "/k", options: []string{"-T"}, binary: "ssh"},
			wantErr: ErrSSHForbidCredentials,
		},
		{
			name:    "empty address",
			conn:    &ConnectionSSH{user: "root", address: "", port: 22, key: "/k", options: []string{"-T"}, binary: "ssh"},
			wantErr: ErrSSHForbidCredentials,
		},
		{
			name:    "zero port",
			conn:    &ConnectionSSH{user: "root", address: "10.0.0.1", port: 0, key: "/k", options: []string{"-T"}, binary: "ssh"},
			wantErr: ErrSSHForbidCredentials,
		},
		{
			name:    "empty key",
			conn:    &ConnectionSSH{user: "root", address: "10.0.0.1", port: 22, key: "", options: []string{"-T"}, binary: "ssh"},
			wantErr: ErrSSHForbidCredentials,
		},
		{
			name:    "nil options",
			conn:    &ConnectionSSH{user: "root", address: "10.0.0.1", port: 22, key: "/k", options: nil, binary: "ssh"},
			wantErr: ErrSSHForbidCredentials,
		},
		{
			name:    "empty binary",
			conn:    &ConnectionSSH{user: "root", address: "10.0.0.1", port: 22, key: "/k", options: []string{"-T"}, binary: ""},
			wantErr: ErrSSHForbidCredentials,
		},
		{
			name:    "zero value connection",
			conn:    &ConnectionSSH{},
			wantErr: ErrSSHForbidCredentials,
		},
		{
			name:    "constructed connection with empty user",
			conn:    NewConnectionSSH("", "192.168.1.1", 22, "/k"),
			wantErr: ErrSSHForbidCredentials,
		},
		{
			name:    "constructed connection with empty address",
			conn:    NewConnectionSSH("root", "", 22, "/k"),
			wantErr: ErrSSHForbidCredentials,
		},
		{
			name:    "constructed connection with zero port",
			conn:    NewConnectionSSH("root", "192.168.1.1", 0, "/k"),
			wantErr: ErrSSHForbidCredentials,
		},
		{
			name:    "constructed connection with empty key",
			conn:    NewConnectionSSH("root", "192.168.1.1", 22, ""),
			wantErr: ErrSSHForbidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.conn.Credentials()

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_ConnectionSSH_BuildRemote_Unit(t *testing.T) {
	tests := []struct {
		name    string
		in      []string
		want    []string
		wantErr error
	}{
		// Valid
		{name: "single argument", in: []string{"uci"}, want: []string{`'uci'`}},
		{name: "several arguments", in: []string{"uci", "show", "network"}, want: []string{`'uci'`, `'show'`, `'network'`}},
		{name: "argument with spaces", in: []string{"echo", "hello world"}, want: []string{`'echo'`, `'hello world'`}},
		{name: "argument with dots and equals", in: []string{"uci", "set", "network.lan.proto=static"}, want: []string{`'uci'`, `'set'`, `'network.lan.proto=static'`}},
		{name: "empty string argument is quoted", in: []string{""}, want: []string{`''`}},
		{name: "sanitized argument is wrapped as it is", in: []string{`it'\''s`}, want: []string{`'it'\''s'`}},
		{name: "raw single quote is not escaped here", in: []string{"it's"}, want: []string{`'it's'`}},

		// Invalid
		{name: "nil arguments", in: nil, wantErr: ErrConnectionForbidArguments},
		{name: "empty arguments", in: []string{}, wantErr: ErrConnectionForbidArguments},
	}

	c := NewConnectionSSH("root", "192.168.1.1", 22, "/k")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := make([]string, len(tt.in))
			copy(original, tt.in)

			got, err := c.BuildRemote(tt.in...)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)

			// The caller's arguments must stay untouched
			require.Equal(t, original, tt.in)
		})
	}
}

func Test_ConnectionSSH_Sanitize_Unit(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr error
	}{
		// Valid
		{name: "plain value", in: "value", want: `value`},
		{name: "digits", in: "123", want: `123`},
		{name: "value with spaces", in: "a b", want: `a b`},
		{name: "surrounding spaces are preserved", in: "  padded  ", want: `  padded  `},
		{name: "value with equals sign", in: "a=b", want: `a=b`},
		{name: "value with dollar sign", in: "$HOME", want: `$HOME`},
		{name: "value with backslash", in: `back\slash`, want: `back\slash`},
		{name: "value with double quote", in: `say "hi"`, want: `say "hi"`},
		{name: "value with newline", in: "a\nb", want: "a\nb"},
		{name: "non-ascii value", in: "über", want: `über`},
		{name: "single quote inside", in: "it's", want: `it'\''s`},
		{name: "only a single quote", in: "'", want: `'\''`},
		{name: "two single quotes", in: "''", want: `'\'''\''`},
		{name: "already quoted value", in: "'a'", want: `'\''a'\''`},

		// Invalid
		{name: "empty", in: "", wantErr: ErrConnectionForbidArguments},
		{name: "single space", in: " ", wantErr: ErrConnectionForbidArguments},
		{name: "only whitespace", in: " \t\n", wantErr: ErrConnectionForbidArguments},
	}

	c := NewConnectionSSH("root", "192.168.1.1", 22, "/k")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.Sanitize(tt.in)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Equal(t, "", got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func Test_ConnectionSSH_Delimit_Unit(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		// Valid
		{name: "delimiter closes and reopens a doubly quoted value", want: `'\'' '\''`},
	}

	c := NewConnectionSSH("root", "192.168.1.1", 22, "/k")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, c.Delimit())
		})
	}
}
