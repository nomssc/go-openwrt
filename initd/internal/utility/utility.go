package utility

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/nomssc/go-openwrt/initd/internal/tools/validation"
	"github.com/nomssc/go-openwrt/internal/execution"
	globalvalidation "github.com/nomssc/go-openwrt/internal/validation"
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

func New(binary string, c Connector, e Executor) *Utility {
	return &Utility{
		connection: c,
		execution:  e,

		binary: binary,
	}
}

type Query struct {
	Target  string
	Command string
}

func (u *Utility) ProcessContext(ctx context.Context, q Query) (string, error) {
	if strings.TrimSpace(u.binary) == "" {
		return "", fmt.Errorf("%w, unusable binary", ErrInvalidInput)
	}
	if !globalvalidation.IsAlphanumeric(q.Command) {
		return "", fmt.Errorf("%w, unusable command", ErrInvalidInput)
	}
	if !validation.IsValidTarget(q.Target) {
		return "", fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	query := u.buildRequest(q)
	if len(query) == 0 {
		return "", fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	out, err := u.execution.RunContext(ctx, query[0], query[1:]...)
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

func (u *Utility) buildRequest(q Query) []string {
	if strings.TrimSpace(u.binary) == "" || strings.TrimSpace(q.Command) == "" || strings.TrimSpace(q.Target) == "" {
		return nil
	}

	credentials := u.connection.Route()
	if credentials == nil {
		return nil
	}

	remote := u.connection.PrepareRemote([]string{
		fmt.Sprintf("%s/%s", u.binary, q.Target),
		q.Command,
	})

	query := make([]string, 0, len(credentials)+len(remote))
	query = append(query, credentials...)
	query = append(query, remote...)

	if len(query) < 2 {
		return nil
	}

	return query
}
