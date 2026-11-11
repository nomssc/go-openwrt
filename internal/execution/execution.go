package execution

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type Execution struct{}

func New() *Execution {
	return &Execution{}
}

func (e *Execution) RunContext(ctx context.Context, command string, arguments ...string) (string, error) {
	if strings.TrimSpace(command) == "" {
		return "", ErrForbidCommand
	}
	if len(arguments) == 0 {
		return "", ErrForbidArguments
	}

	var stdout, stderr bytes.Buffer

	c := exec.CommandContext(ctx, command, arguments...)
	c.Stdout = &stdout
	c.Stderr = &stderr

	err := c.Run()
	if err != nil {
		var exit *exec.ExitError

		if errors.As(err, &exit) {
			e := strings.TrimSpace(stderr.String())

			switch {
			case strings.Contains(e, "not found"):
				return "", fmt.Errorf("%w. %w. %w", ErrRejectedNotExistingPath, e, exit.Error())
			case exit.ExitCode() == 255:
				return "", fmt.Errorf("%w. %w. %w", ErrRejectedFaultyConnection, e, exit.Error())
			default:
				return "", fmt.Errorf("%w. %w. %w", ErrUnexpectedOutcome, e, exit.Error())
			}
		}
	}

	out := stdout.String()

	return out, nil
}
