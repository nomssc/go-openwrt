package execution

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

var (
	ErrInvalidInput         = errors.New("invalid input")
	ErrConnectionImpossible = errors.New("connection is impossible")
)

type Execution struct{}

func New() *Execution {
	return &Execution{}
}

func (e *Execution) RunContext(ctx context.Context, command string, arguments ...string) (string, error) {
	if strings.TrimSpace(command) == "" {
		return "", fmt.Errorf("%w, unusable command", ErrInvalidInput)
	}
	if len(arguments) == 0 {
		return "", fmt.Errorf("%w, unusable arguments", ErrInvalidInput)
	}

	var stdout, stderr bytes.Buffer

	c := exec.CommandContext(ctx, command, arguments...)
	c.Stdout = &stdout
	c.Stderr = &stderr

	err := c.Run()
	if err != nil {
		var exit *exec.ExitError

		message := strings.TrimSpace(stderr.String())

		if errors.As(err, &exit) {
			switch {
			case exit.ExitCode() == 255:
				return "", fmt.Errorf("%w: %s", ErrConnectionImpossible, message)
			}
		}

		if message == "" {
			message = err.Error()
		}

		return "", fmt.Errorf("%s", message)
	}

	out := stdout.String()

	return out, nil
}
