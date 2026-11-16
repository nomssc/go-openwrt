package utility

import (
	"context"
	"errors"
	"fmt"
	"github.com/nomssc/go-openwrt/internal/execution"
	globalvalidation "github.com/nomssc/go-openwrt/internal/validation"
	ucivalidation "github.com/nomssc/go-openwrt/uci/internal/tools/validation"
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

func New(binary string, c Connector, e Executor) *Utility {
	return &Utility{
		connection: c,
		execution:  e,

		binary: binary,
	}
}

type Query struct {
	Command string
	Keys    []string
	Value   string

	UseDelimeter bool
	UseEquality  bool
}

func (u *Utility) ProcessContext(ctx context.Context, q Query) (string, error) {
	if strings.TrimSpace(u.binary) == "" {
		return "", fmt.Errorf("%w, unusable binary", ErrInvalidInput)
	}
	if !globalvalidation.IsAlphanumeric(q.Command) {
		return "", fmt.Errorf("%w, unusable command", ErrInvalidInput)
	}
	if !ucivalidation.IsValidKeys(q.Keys) {
		return "", fmt.Errorf("%w, unusable keys", ErrInvalidInput)
	}
	if (len(q.Keys) <= 2 && strings.TrimSpace(q.Value) != "") && !globalvalidation.IsAlphanumeric(q.Value) {
		return "", fmt.Errorf("%w, unusable ctype", ErrInvalidInput)
	}

	query := u.buildRequest(q)
	if len(query) == 0 {
		return "", fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	out, err := u.execution.RunContext(ctx, query[0], query[1:]...)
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

func (u *Utility) buildRequest(q Query) []string {
	if strings.TrimSpace(u.binary) == "" || strings.TrimSpace(q.Command) == "" || len(q.Keys) == 0 {
		return nil
	}

	credentials := u.connection.Route()
	if credentials == nil {
		return nil
	}

	remote := make([]string, 0, 6)

	remote = append(remote, u.binary)

	if q.UseDelimeter {
		delimiter := u.connection.Delimit()
		if delimiter == "" {
			return nil
		}

		remote = append(remote, "-d", delimiter)
	}

	remote = append(remote, q.Command)

	var strategy []string

	if q.Value != "" {
		q.Value = u.connection.ClearSymbols(q.Value)
		if q.Value == "" {
			return nil
		}

		if q.UseEquality {
			strategy = append(strategy, fmt.Sprintf("%s=%s", strings.Join(q.Keys, "."), q.Value))
		} else {
			strategy = append(strategy, strings.Join(q.Keys, "."), q.Value)
		}
	} else {
		strategy = append(strategy, strings.Join(q.Keys, "."))
	}

	remote = append(remote, strategy...)

	remote = u.connection.PrepareRemote(remote)

	query := make([]string, 0, len(credentials)+len(remote))
	query = append(query, credentials...)
	query = append(query, remote...)

	if len(query) < 2 {
		return nil
	}

	return query
}
