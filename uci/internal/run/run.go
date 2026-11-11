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
	out, err := r.e.RunContext(ctx, command, arguments...)
	if err != nil {
		switch {
		case errors.Is(err, execution.ErrForbidCommand) || errors.Is(err, execution.ErrForbidArguments):
			return "", err
		case errors.Is(err, execution.ErrRejectedNotExistingPath) || errors.Is(err, execution.ErrRejectedFaultyConnection):
			return "", err
		default:
			switch {
			case strings.Contains(err.Error(), "uci: Entry not found"):
				return "", ErrRunRejectedNotExistingPath
			case strings.Contains(err.Error(), "uci: I/O error"):
				return "", ErrRunRejectedOperation
			case strings.Contains(err.Error(), "uci: Parse error"):
				return "", ErrRunRejectedFileContents
			case strings.Contains(err.Error(), "uci: Duplicate entry"):
				return "", ErrRunRejectedDuplicate
			default:
				return "", err
			}
		}
	}

	return out, nil
}
