package utility

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/nomssc/go-openwrt/tools/execution"
	"github.com/nomssc/go-openwrt/tools/validation"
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

type Query struct {
	Target  string
	Command string
}

func (u *Utility) ProcessContext(ctx context.Context, query Query) (string, error) {
	if strings.TrimSpace(u.binary) == "" {
		return "", fmt.Errorf("%w, unusable binary", ErrInvalidInput)
	}
	if !validation.IsAlphanumeric(query.Command) {
		return "", fmt.Errorf("%w, unusable command", ErrInvalidInput)
	}
	if !validation.IsValidTarget(query.Target) {
		return "", fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	command := u.buildRequest(query)
	if len(command) == 0 {
		return "", fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	out, err := u.execution.RunContext(ctx, command[0], command[1:]...)
	if err != nil {
		switch {
		case errors.Is(err, execution.ErrInvalidInput) || errors.Is(err, execution.ErrConnectionImpossible):
			return "", err
		default:
			return "", fmt.Errorf("%w: %w", ErrExecutionFailure, err)
		}
	}

	return out, nil
}

func (u *Utility) buildRequest(query Query) []string {
	if strings.TrimSpace(u.binary) == "" || strings.TrimSpace(query.Command) == "" || strings.TrimSpace(query.Target) == "" {
		return nil
	}

	credentials := u.connection.Route()
	if credentials == nil {
		return nil
	}

	remote := u.connection.PrepareRemote([]string{
		fmt.Sprintf("%s/%s", u.binary, query.Target),
		query.Command,
	})

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return nil
	}

	return command
}
