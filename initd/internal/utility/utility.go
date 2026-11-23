package utility

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/nomssc/go-openwrt/tools/execution"
)

var (
	ErrInvalidInput     = errors.New("invalid input")
	ErrWrongQuery       = errors.New("wrong query")
	ErrExecutionFailure = errors.New("execution failure")
)

type Connector interface {
	Route() []string
	PrepareRemote(arguments []string) []string
}

type Executor interface {
	RunContext(ctx context.Context, command string, arguments ...string) (string, error)
}

type Utility struct {
	connection Connector
	execution  Executor

	binary string
}

func New(connection Connector) *Utility {
	return &Utility{
		connection: connection,
		execution:  execution.New(),

		binary: "/etc/init.d",
	}
}

func (u *Utility) QueryContext(ctx context.Context, service, command string) error {
	if strings.TrimSpace(service) == "" {
		return fmt.Errorf("%w, unusable service", ErrInvalidInput)
	}
	if strings.TrimSpace(command) == "" {
		return fmt.Errorf("%w, unusable command", ErrInvalidInput)
	}

	credentials := u.connection.Route()

	remote := u.connection.PrepareRemote([]string{
		fmt.Sprintf("%s/%s", u.binary, service),
		command,
	})

	c := make([]string, 0, len(credentials)+len(remote))
	c = append(c, credentials...)
	c = append(c, remote...)

	if len(c) < 2 {
		return fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	_, err := u.execution.RunContext(ctx, c[0], c[1:]...)
	if err != nil {
		switch {
		case errors.Is(err, execution.ErrInvalidInput) || errors.Is(err, execution.ErrConnectionImpossible):
			return err
		default:
			return fmt.Errorf("%w: %w", ErrExecutionFailure, err)
		}
	}

	return nil
}
