package rpc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// Default runs commands on the local machine.
type Default struct{}

// NewDefault returns a transport that runs commands locally.
func NewDefault() *Default {
	return &Default{}
}

// Query runs command with arguments and returns its trimmed standard output.
func (d *Default) Query(command string, arguments []string) (string, error) {
	return d.QueryContext(context.Background(), command, arguments)
}

// QueryContext runs command with arguments and returns its trimmed standard
// output. The process is killed when ctx is done, in which case the returned
// error wraps [context.Context.Err].
func (d *Default) QueryContext(ctx context.Context, command string, arguments []string) (string, error) {
	const wait = time.Second * 2

	if strings.TrimSpace(command) == "" {
		return "", fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	var stdout, stderr bytes.Buffer

	c := exec.CommandContext(ctx, command, arguments...)
	c.Stdout = &stdout
	c.Stderr = &stderr
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	c.Cancel = func() error {
		if c.Process == nil {
			return nil
		}

		return syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
	}
	c.WaitDelay = wait

	err := c.Run()
	if err != nil {
		switch {
		case ctx.Err() != nil:
			return "", d.wrapError(ctx.Err(), "")
		case errors.Is(err, exec.ErrWaitDelay):
		default:
			return "", d.wrapError(err, stderr.String())
		}
	}

	return strings.TrimSpace(stdout.String()), nil
}

// Close has nothing to release and always returns nil.
func (d *Default) Close() error {
	return nil
}

func (d *Default) wrapError(err error, stderr string) error {
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s: %w", module, ErrUtilityNotInstalled)
	}

	var xerr *exec.ExitError

	if !errors.As(err, &xerr) {
		return fmt.Errorf("%s: query failed (%w)", module, err)
	}

	message := strings.TrimSpace(stderr)
	if message == "" {
		message = xerr.String()
	}

	return fmt.Errorf("%s: query failed (%s)", module, message)
}
