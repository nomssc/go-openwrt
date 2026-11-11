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
	"github.com/nomssc/go-openwrt/internal/execution"
	"github.com/nomssc/go-openwrt/tools/connection"
)

type Runner interface {
	RunContext(ctx context.Context, command string, arguments ...string) (string, error)
}

type Connector interface {
	Credentials() ([]string, error)
	BuildRemote(arguments ...string) ([]string, error)
}

type ConnectionDefault struct {
	*connection.ConnectionDefault
}

func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{connection.NewConnectionDefault()}
}

type ConnectionSSH struct {
	*connection.ConnectionSSH
}

func NewConnectionSSH(user, address string, port int, key string) *ConnectionSSH {
	return &ConnectionSSH{connection.NewConnectionSSH(user, address, port, key)}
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
		run:        run.New(execution.New()),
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
