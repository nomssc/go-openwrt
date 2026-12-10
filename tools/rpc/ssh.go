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

const (
	protocol = "tcp"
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
	c *ssh.Client
}

// NewSSH connects to the configured server and returns a transport bound to it.
// The connection stays open until [SSH.Close] is called.
func NewSSH(config SSHConfig) (*SSH, error) {
	client, err := ssh.Dial(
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

	return &SSH{c: client}, nil
}

// Query runs command with arguments and returns its trimmed standard output.
func (s *SSH) Query(command string, arguments []string) (string, error) {
	return s.QueryContext(context.Background(), command, arguments)
}

// QueryContext runs command with arguments and returns its trimmed standard
// output. The command is killed when ctx is done, in which case the returned
// error wraps [context.Context.Err].
func (s *SSH) QueryContext(ctx context.Context, command string, arguments []string) (string, error) {
	if strings.TrimSpace(command) == "" {
		return "", fmt.Errorf("%w, %w", ErrInvalidArgument, ErrEmptyCommand)
	}

	session, err := s.c.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	var stdout, stderr bytes.Buffer

	session.Stdout = &stdout
	session.Stderr = &stderr

	err = session.Start(buildCommand(command, arguments))
	if err != nil {
		return "", err
	}

	complete := make(chan error, 1)

	go func() {
		defer close(complete)

		complete <- session.Wait()
	}()

	select {
	case <-ctx.Done():
		_ = session.Signal(ssh.SIGKILL)

		return "", ctx.Err()
	case err := <-complete:
		if err != nil {
			var xerr *ssh.ExitError

			if !errors.As(err, &xerr) {
				return "", err
			}

			message := strings.TrimSpace(stderr.String())
			if message == "" {
				message = xerr.String()
			}

			return "", fmt.Errorf("%s", message)
		}

		return strings.TrimSpace(stdout.String()), nil
	}
}

func buildCommand(command string, arguments []string) string {
	var b strings.Builder

	b.WriteString(command)

	for _, argument := range arguments {
		b.WriteString(" '")
		b.WriteString(strings.ReplaceAll(argument, "'", `'\''`))
		b.WriteByte('\'')
	}

	return b.String()
}

// Close closes the underlying SSH connection.
func (s *SSH) Close() error {
	err := s.c.Close()
	if err != nil {
		return err
	}

	return nil
}
