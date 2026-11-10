package initd

import (
	"context"
	"errors"
	"fmt"
	"github.com/nomssc/go-openwrt/initd/internal/run"
	"github.com/nomssc/go-openwrt/internal/connection"
	"strings"
)

var (
	ErrFailedRunning    = errors.New("initd: failed running")
	ErrFailedConnecting = errors.New("initd: failed connecting")

	ErrInvalidConnection = errors.New("initd: passing invalid connection produced a panic")
	ErrInvalidTarget     = errors.New("initd: passing invalid target produced a panic")
)

type Runner interface {
	RunContext(ctx context.Context, command string, arguments ...string) (string, error)
}

type Connector interface {
	Credentials() ([]string, error)
	BuildRemote(arguments ...string) ([]string, error)
}

type ConnectionDefault struct {
	c *connection.ConnectionDefault
}

func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{c: connection.NewConnectionDefault()}
}

func (c *ConnectionDefault) Credentials() ([]string, error) {
	return c.c.Credentials()
}

func (c *ConnectionDefault) BuildRemote(arguments ...string) ([]string, error) {
	return c.c.BuildRemote(arguments...)
}

func (c *ConnectionDefault) Sanitize(value string) (string, error) {
	return c.c.Sanitize(value)
}

func (c *ConnectionDefault) Delimit() string {
	return c.c.Delimit()
}

type ConnectionSSH struct {
	c *connection.ConnectionSSH
}

func NewConnectionSSH(user, address string, port int, key string) *ConnectionSSH {
	return &ConnectionSSH{c: connection.NewConnectionSSH(user, address, port, key)}
}

func (c *ConnectionSSH) Credentials() ([]string, error) {
	return c.c.Credentials()
}

func (c *ConnectionSSH) BuildRemote(arguments ...string) ([]string, error) {
	return c.c.BuildRemote(arguments...)
}

func (c *ConnectionSSH) Sanitize(value string) (string, error) {
	return c.c.Sanitize(value)
}

func (c *ConnectionSSH) Delimit() string {
	return c.c.Delimit()
}

type InitD struct {
	run        Runner
	connection Connector

	binary string
	target string
}

func New(target string, conn Connector) *InitD {
	switch conn.(type) {
	case *ConnectionDefault:
	case *ConnectionSSH:
	default:
		panic(ErrInvalidConnection)
	}

	switch {
	case conn == nil:
		panic(ErrInvalidConnection)
	case strings.TrimSpace(target) == "":
		panic(ErrInvalidTarget)
	}

	initd := &InitD{
		run:        run.New(),
		connection: conn,

		binary: "/etc/init.d",
		target: target,
	}

	return initd
}

func (i *InitD) StartContext(ctx context.Context) error {
	c, err := i.connection.Credentials()
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := i.connection.BuildRemote(
		fmt.Sprintf("%s/%s", i.binary, i.target),
		"start",
	)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	_, err = i.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	return nil
}

func (i *InitD) StopContext(ctx context.Context) error {
	c, err := i.connection.Credentials()
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := i.connection.BuildRemote(
		fmt.Sprintf("%s/%s", i.binary, i.target),
		"stop",
	)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	_, err = i.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	return nil
}

func (i *InitD) RestartContext(ctx context.Context) error {
	c, err := i.connection.Credentials()
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := i.connection.BuildRemote(
		fmt.Sprintf("%s/%s", i.binary, i.target),
		"restart",
	)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	_, err = i.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	return nil
}

func (i *InitD) EnableContext(ctx context.Context) error {
	c, err := i.connection.Credentials()
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := i.connection.BuildRemote(
		fmt.Sprintf("%s/%s", i.binary, i.target),
		"enable",
	)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	_, err = i.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	return nil
}

func (i *InitD) DisableContext(ctx context.Context) error {
	c, err := i.connection.Credentials()
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := i.connection.BuildRemote(
		fmt.Sprintf("%s/%s", i.binary, i.target),
		"enable",
	)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	_, err = i.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	return nil
}
