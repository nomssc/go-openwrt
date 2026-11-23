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
func (u *Utility) ManageContext(ctx context.Context, command string, path []string) error {
	if strings.TrimSpace(command) == "" {
		return fmt.Errorf("%w, unusable command", ErrInvalidInput)
	}
	if !validation.IsValidPath(path) {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 3)
	remote = append(remote,
		u.binary,
		command,
		strings.Join(path, "."),
	)
	remote = u.connection.PrepareRemote(remote)

	c := make([]string, 0, len(credentials)+len(remote))
	c = append(c, credentials...)
	c = append(c, remote...)

	if len(c) < 2 {
		return fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	_, err := u.execution.RunContext(ctx, c[0], c[1:]...)
	if err != nil {
		return handleError(err)
	}

	return nil
}

func (u *Utility) CreateContext(ctx context.Context, path string, tt string) (string, error) {
	if !validation.IsValidSection(path) {
		return "", fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}
	if !validation.IsValidType(tt) {
		return "", fmt.Errorf("%w, unusable type", ErrInvalidInput)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 4)
	remote = append(remote,
		u.binary,
		"add",
		path,
		tt,
	)
	remote = u.connection.PrepareRemote(remote)

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return "", fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	result, err := u.execution.RunContext(ctx, command[0], command[1:]...)
	if err != nil {
		return "", handleError(err)
	}

	return result, nil
}

func (u *Utility) DeleteContext(ctx context.Context, path []string) error {
	if !validation.IsValidPath(path) {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 3)
	remote = append(remote,
		u.binary,
		"delete",
		strings.Join(path, "."),
	)
	remote = u.connection.PrepareRemote(remote)

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	_, err := u.execution.RunContext(ctx, command[0], command[1:]...)
	if err != nil {
		return handleError(err)
	}

	return nil
}

func (u *Utility) ChangeContext(ctx context.Context, command string, path []string, value string) error {
	if strings.TrimSpace(command) == "" {
		return fmt.Errorf("%w, unusable command", ErrInvalidInput)
	}
	if !validation.IsValidPath(path) {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 3)
	remote = append(
		remote,
		u.binary,
		command,
		fmt.Sprintf("%s=%s", strings.Join(path, "."), u.connection.ClearSymbols(value)),
	)
	remote = u.connection.PrepareRemote(remote)

	c := make([]string, 0, len(credentials)+len(remote))
	c = append(c, credentials...)
	c = append(c, remote...)

	if len(c) < 2 {
		return fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	_, err := u.execution.RunContext(ctx, c[0], c[1:]...)
	if err != nil {
		return handleError(err)
	}

	return nil
}

func (u *Utility) ViewContext(ctx context.Context, command string, path []string, delimit bool) (string, error) {
	if strings.TrimSpace(command) == "" {
		return "", fmt.Errorf("%w, unusable command", ErrInvalidInput)
	}
	if !validation.IsValidPath(path) {
		return "", fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 5)
	remote = append(remote, u.binary)

	if delimit {
		delimiter := u.connection.Delimit()
		if delimiter != "" {
			remote = append(remote, "-d", delimiter)
		}
	}

	remote = append(remote,
		command,
		strings.Join(path, "."),
	)

	remote = u.connection.PrepareRemote(remote)

	c := make([]string, 0, len(credentials)+len(remote))
	c = append(c, credentials...)
	c = append(c, remote...)

	if len(c) < 2 {
		return "", fmt.Errorf("%w, some parts are missing", ErrWrongQuery)
	}

	result, err := u.execution.RunContext(ctx, c[0], c[1:]...)
	if err != nil {
		return "", handleError(err)
	}

	return result, nil
}

func handleError(err error) error {
	if err == nil {
		return nil
	}

	e := err.Error()

	switch {
	case errors.Is(err, execution.ErrInvalidInput) || errors.Is(err, execution.ErrConnectionImpossible):
		return err
	default:
		switch {
		case strings.Contains(e, "uci: Entry not found"):
			return ErrNotExistingRecord
		case strings.Contains(e, "uci: I/O error"):
			return ErrRejectedOperation
		case strings.Contains(e, "uci: Parse error"):
			return ErrMalformedFile
		case strings.Contains(e, "uci: Duplicate entry"):
			return ErrDuplicateRecord
		default:
			return fmt.Errorf("%w: %w", ErrExecutionFailure, err)
		}
	}
}
