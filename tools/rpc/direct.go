package rpc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type Default struct{}

func NewDefault() *Default {
	return &Default{}
}

func (d *Default) Query(command string, arguments []string) (string, error) {
	return d.QueryContext(context.Background(), command, arguments)
}

func (d *Default) QueryContext(ctx context.Context, command string, arguments []string) (string, error) {
	if strings.TrimSpace(command) == "" {
		return "", fmt.Errorf("%w, %w", ErrInvalidArgument, ErrEmptyCommand)
	}

	var stdout, stderr bytes.Buffer

	c := exec.CommandContext(ctx, command, arguments...)
	c.Stdout = &stdout
	c.Stderr = &stderr

	err := c.Run()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		var xerr *exec.ExitError

		if !errors.As(err, &xerr) {
			return "", err
		}

		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = xerr.String()
		}

		return "", fmt.Errorf("%s", message)
	}

	return strings.TrimSpace(stdout.String()), nil
}

func (d *Default) Close() error {
	return nil
}
