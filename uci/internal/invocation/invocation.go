package invocation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

var (
	ErrInvalidArgument = errors.New("invalid argument")
	ErrNoCommand       = errors.New("no command")
	ErrNoArguments     = errors.New("no command")
)

type Invocation struct{}

func New() *Invocation {
	return &Invocation{}
}

func (i *Invocation) ProcessContext(ctx context.Context, command string, arguments ...string) (string, int, error) {
	if strings.TrimSpace(command) == "" {
		return "", 0, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrNoCommand)
	}

	if len(arguments) == 0 {
		return "", 0, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrNoArguments)
	}

	var stdout, stderr bytes.Buffer

	c := exec.CommandContext(ctx, command, arguments...)
	c.Stdout = &stdout
	c.Stderr = &stderr

	err := c.Run()
	if err != nil {
		var code int
		var e error

		xerr, ok := errors.AsType[*exec.ExitError](err)
		if ok {
			code = xerr.ExitCode()
		}

		e = errors.New(strings.TrimSpace(stderr.String()))

		return "", code, e
	}

	result := strings.TrimSpace(stdout.String())

	return result, 0, nil
}
