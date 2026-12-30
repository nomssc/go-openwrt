package rpc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// SSHConfig configures an [SSH] transport.
type SSHConfig struct {
	// User is the remote login name.
	User string
	// Host is the remote host or IP address.
	Host string
	// Port is the remote TCP port.
	Port string
	// Auth lists the authentication methods offered to the server.
	Auth []ssh.AuthMethod
	// Callback verifies the server host key. It must not be nil.
	Callback ssh.HostKeyCallback
	// Timeout bounds the initial TCP dial.
	Timeout time.Duration
}

// SSH runs commands over a single SSH connection. It is safe for concurrent use
// and must be closed with [SSH.Close] when no longer needed.
type SSH struct {
	cryptossh *ssh.Client
}

// NewSSH connects to the configured server and returns a transport bound to it.
// The connection stays open until [SSH.Close] is called.
func NewSSH(config SSHConfig) (*SSH, error) {
	const protocol = "tcp"

	cryptossh, err := ssh.Dial(
		protocol,
		net.JoinHostPort(config.Host, config.Port),
		&ssh.ClientConfig{
			User:            config.User,
			Auth:            config.Auth,
			HostKeyCallback: config.Callback,
			Timeout:         config.Timeout,
		},
	)
	if err != nil {
		return nil, err
	}

	return &SSH{cryptossh: cryptossh}, nil
}

// Query runs command with arguments and returns its trimmed standard output.
func (s *SSH) Query(command string, arguments []string) (string, error) {
	return s.QueryContext(context.Background(), command, arguments)
}

// QueryContext runs command with arguments and returns its trimmed standard
// output. The command is killed when ctx is done, in which case the returned
// error wraps [context.Context.Err].
func (s *SSH) QueryContext(ctx context.Context, command string, arguments []string) (string, error) {
	const wait = time.Second * 2

	if strings.TrimSpace(command) == "" {
		return "", fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	session, err := s.cryptossh.NewSession()
	if err != nil {
		return "", s.wrapError(err, "")
	}
	defer func() {
		_ = session.Close()
	}()

	stdin, err := session.StdinPipe()
	if err != nil {
		return "", s.wrapError(err, "")
	}
	defer func() {
		_ = stdin.Close()
	}()

	var stdout, stderr bytes.Buffer

	session.Stdout = &stdout
	session.Stderr = &stderr

	err = session.Start(buildCommand(command, arguments))
	if err != nil {
		return "", s.wrapError(err, "")
	}

	complete := make(chan error, 1)
	done := make(chan struct{})

	go func() {
		defer close(done)
		defer close(complete)

		complete <- session.Wait()
	}()

	select {
	case <-ctx.Done():
		_ = stdin.Close()

		select {
		case <-time.After(wait):
			_ = session.Close()
		case <-done:
		}

		return "", s.wrapError(ctx.Err(), "")
	case err := <-complete:
		if err != nil {
			return "", s.wrapError(err, stderr.String())
		}

		return strings.TrimSpace(stdout.String()), nil
	}
}

func buildCommand(command string, arguments []string) string {
	const prefix = "if command -v setsid >/dev/null 2>&1; then exec setsid "

	quote := func(argument string) string {
		return "'" + strings.ReplaceAll(argument, "'", `'\''`) + "'"
	}

	var b strings.Builder

	b.WriteString(command)

	for _, argument := range arguments {
		b.WriteByte(' ')
		b.WriteString(quote(argument))
	}

	script := `mode=$2
cmd=
kill_cmd() {
	if [ "$mode" = group ]; then
		kill -KILL "-$$" 2>/dev/null
	elif [ -n "$cmd" ]; then
		kill -KILL "$cmd" 2>/dev/null
	fi
}
trap kill_cmd HUP INT TERM
exec 3<&0
sh -c "$1" </dev/null 3<&- &
cmd=$!
(
	while read -r line <&3; do :; done
	kill_cmd
) >/dev/null 2>&1 <&3 &
watcher=$!
wait "$cmd"
status=$?
kill "$watcher" 2>/dev/null
wait "$watcher" 2>/dev/null
exit "$status"`

	in := "sh -c " + quote(script) + " sh " + quote(b.String()) + " "

	return prefix + in + "group; else exec " + in + "pid; fi"
}

// Close closes the underlying SSH connection.
func (s *SSH) Close() error {
	return s.cryptossh.Close()
}

func (s *SSH) wrapError(err error, stderr string) error {
	var xerr *ssh.ExitError

	if !errors.As(err, &xerr) {
		return fmt.Errorf("%s: query failed (%w)", module, err)
	}

	if xerr.ExitStatus() == 127 {
		return fmt.Errorf("%s: %w", module, ErrUtilityNotInstalled)
	}

	message := strings.TrimSpace(stderr)
	if message == "" {
		message = xerr.String()
	}

	return fmt.Errorf("%s: query failed (%s)", module, message)
}
