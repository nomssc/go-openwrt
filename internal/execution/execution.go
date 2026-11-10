package execution

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type Execution struct{}

func New() *Execution {
	return &Execution{}
}

func (e *Execution) RunContext(ctx context.Context, command string, arguments ...string) (string, string, error) {
	if strings.TrimSpace(command) == "" {
		return "", "", ErrExecutionForbidCommand
	}
	if len(arguments) == 0 {
		return "", "", ErrExecutionForbidArguments
	}

	var stdout, stderr bytes.Buffer

	c := exec.CommandContext(ctx, command, arguments...)
	c.Stdout = &stdout
	c.Stderr = &stderr

	err := c.Run()
	if err != nil {
		return "", strings.TrimSpace(stderr.String()), fmt.Errorf("%w. %w", ErrExecutionUnexpectedOutcome, err)
	}

	out := stdout.String()

	return out, "", nil
}
