//                  _      _ __     __
//   ___ ____  ____(_)__  (_) /____/ /
//  / _ `/ _ \/___/ / _ \/ / __/ _  /
//  \_, /\___/   /_/_//_/_/\__/\_,_/
// /___/
//

package initd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/nomssc/go-openwrt/initd/internal/utility"
	"github.com/nomssc/go-openwrt/internal/execution"
)

var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrProcessingFailure = errors.New("processing failure")
)

type Processor interface {
	ProcessContext(ctx context.Context, q utility.Query) (string, error)
}

type Connector interface {
	Route() []string
	PrepareRemote(arguments []string) []string
}

type InitD struct {
	utility Processor

	target string
}

func New(target string, c Connector) *InitD {
	initd := &InitD{
		utility: utility.New("/etc/init.d", c, execution.New()),

		target: target,
	}

	return initd
}

func (i *InitD) StartContext(ctx context.Context) error {
	return i.process(ctx, "start")
}

func (i *InitD) StopContext(ctx context.Context) error {
	return i.process(ctx, "stop")
}

func (i *InitD) RestartContext(ctx context.Context) error {
	return i.process(ctx, "restart")
}

func (i *InitD) EnableContext(ctx context.Context) error {
	return i.process(ctx, "enable")
}

func (i *InitD) DisableContext(ctx context.Context) error {
	return i.process(ctx, "disable")
}

func (i *InitD) process(ctx context.Context, command string) error {
	if strings.TrimSpace(i.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	q := utility.Query{
		Target:  i.target,
		Command: command,
	}

	_, err := i.utility.ProcessContext(ctx, q)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}
