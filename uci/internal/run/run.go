package run

import (
	"context"
	"errors"
	"github.com/nomssc/go-openwrt/internal/execution"
	"strings"
)

type Run struct {
	e *execution.Execution
}

func New() *Run {
	return &Run{e: execution.New()}
}

func (r *Run) RunContext(ctx context.Context, command string, arguments ...string) (string, error) {
	stdout, stderr, err := r.e.RunContext(ctx, command, arguments...)
	if err != nil {
		switch {
		case errors.Is(err, execution.ErrExecutionForbidCommand) || errors.Is(err, execution.ErrExecutionForbidArguments):
			return "", err
		default:
			switch {
			case strings.Contains(stderr, "uci: Entry not found"):
				return "", ErrRunRejectedNotExistingPath
			case strings.Contains(stderr, "uci: I/O error"):
				return "", ErrRunRejectedOperation
			case strings.Contains(stderr, "uci: Parse error"):
				return "", ErrRunRejectedFileContents
			case strings.Contains(stderr, "uci: Duplicate entry"):
				return "", ErrRunRejectedDuplicate
			default:
				return "", err
			}
		}
	}

	return stdout, nil
}
