package utility

import (
	"context"
	"errors"
	"fmt"
	"github.com/nomssc/go-openwrt/tools/execution"
	"github.com/nomssc/go-openwrt/tools/validation"
	"strings"
)

var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrWrongQuery        = errors.New("wrong query")
	ErrRejectedOperation = errors.New("rejected operation")
	ErrMalformedFile     = errors.New("malformed file")
	ErrDuplicateRecord   = errors.New("duplicate record")
	ErrNotExistingRecord = errors.New("not existing record")
	ErrExecutionFailure  = errors.New("execution failure")
)

type Connector interface {
	Route() []string
	PrepareRemote(arguments []string) []string
	ClearSymbols(value string) string
	Delimit() string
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

		binary: "uci",
	}
}

type Query struct {
	Command string
	Keys    []string
	Value   string

	UseDelimeter bool
	UseEquality  bool
}

func (u *Utility) ProcessContext(ctx context.Context, query Query) (string, error) {
	if strings.TrimSpace(u.binary) == "" {
		return "", fmt.Errorf("%w, unusable binary", ErrInvalidInput)
	}
	if !validation.IsAlphanumeric(query.Command) {
		return "", fmt.Errorf("%w, unusable command", ErrInvalidInput)
	}
	if !validation.IsValidKeys(query.Keys) {
		return "", fmt.Errorf("%w, unusable keys", ErrInvalidInput)
	}
	if (len(query.Keys) <= 2 && strings.TrimSpace(query.Value) != "") && !validation.IsAlphanumeric(query.Value) {
		return "", fmt.Errorf("%w, unusable ctype", ErrInvalidInput)
	}

	command := u.buildRequest(query)
	if len(command) == 0 {
		return "", fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	out, err := u.execution.RunContext(ctx, command[0], command[1:]...)
	if err != nil {
		e := err.Error()

		switch {
		case errors.Is(err, execution.ErrInvalidInput) || errors.Is(err, execution.ErrConnectionImpossible):
			return "", err
		default:
			switch {
			case strings.Contains(e, "uci: Entry not found"):
				return "", ErrNotExistingRecord
			case strings.Contains(e, "uci: I/O error"):
				return "", ErrRejectedOperation
			case strings.Contains(e, "uci: Parse error"):
				return "", ErrMalformedFile
			case strings.Contains(e, "uci: Duplicate entry"):
				return "", ErrDuplicateRecord
			default:
				return "", fmt.Errorf("%w: %w", ErrExecutionFailure, err)
			}
		}
	}

	return out, nil
}

func (u *Utility) buildRequest(query Query) []string {
	if strings.TrimSpace(u.binary) == "" || strings.TrimSpace(query.Command) == "" || len(query.Keys) == 0 {
		return nil
	}

	credentials := u.connection.Route()
	if credentials == nil {
		return nil
	}

	remote := make([]string, 0, 6)

	remote = append(remote, u.binary)

	if query.UseDelimeter {
		delimiter := u.connection.Delimit()
		if delimiter == "" {
			return nil
		}

		remote = append(remote, "-d", delimiter)
	}

	remote = append(remote, query.Command)

	var strategy []string

	if query.Value != "" {
		query.Value = u.connection.ClearSymbols(query.Value)
		if query.Value == "" {
			return nil
		}

		if query.UseEquality {
			strategy = append(strategy, fmt.Sprintf("%s=%s", strings.Join(query.Keys, "."), query.Value))
		} else {
			strategy = append(strategy, strings.Join(query.Keys, "."), query.Value)
		}
	} else {
		strategy = append(strategy, strings.Join(query.Keys, "."))
	}

	remote = append(remote, strategy...)

	remote = u.connection.PrepareRemote(remote)

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return nil
	}

	return command
}
