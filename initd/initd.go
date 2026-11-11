//                  _      _ __     __
//   ___ ____  ____(_)__  (_) /____/ /
//  / _ `/ _ \/___/ / _ \/ / __/ _  /
//  \_, /\___/   /_/_//_/_/\__/\_,_/
// /___/
//

package initd

import (
	"context"
	"fmt"
	"github.com/nomssc/go-openwrt/initd/internal/helpers"
	"github.com/nomssc/go-openwrt/initd/internal/run"
	"github.com/nomssc/go-openwrt/internal/connection"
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

type InitD struct {
	run        Runner
	connection Connector

	binary string
	target string
}

func New(target string, conn Connector) *InitD {
	if conn == nil {
		panic(ErrInvalidConnection)
	}

	switch c := conn.(type) {
	case *ConnectionDefault:
		if c == nil {
			panic(ErrInvalidConnection)
		}
	case *ConnectionSSH:
		if c == nil {
			panic(ErrInvalidConnection)
		}
	default:
		panic(ErrInvalidConnection)
	}

	if !helpers.IsValidTarget(target) {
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
		"disable",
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
