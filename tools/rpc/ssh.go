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

type SSHConfig struct {
	User string
	Host string
	Port string
	Auth []ssh.AuthMethod

	Callback ssh.HostKeyCallback

	Timeout time.Duration
}

type SSH struct {
	c *ssh.Client
}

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

func (s *SSH) Query(command string, arguments []string) (string, error) {
	return s.QueryContext(context.Background(), command, arguments)
}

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

func (s *SSH) Close() error {
	err := s.c.Close()
	if err != nil {
		return err
	}

	return nil
}
