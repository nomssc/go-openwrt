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
)

var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrProcessingFailure = errors.New("processing failure")
)

type Processor interface {
	QueryContext(ctx context.Context, service, command string) error
}

type Connector interface {
	CloseContext(ctx context.Context) error
	Route() []string
	PrepareRemote(arguments []string) []string
}

type InitD struct {
	utility Processor

	connection Connector

	target string
}

func New(target string, connection Connector) *InitD {
	initd := &InitD{
		utility: utility.New(connection),

		connection: connection,

		target: target,
	}

	return initd
}

func (i *InitD) CloseContext(ctx context.Context) error {
	return i.connection.CloseContext(ctx)
}

func (i *InitD) StartContext(ctx context.Context) error {
	if strings.TrimSpace(i.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	return i.process(ctx, "start")
}

func (i *InitD) StopContext(ctx context.Context) error {
	if strings.TrimSpace(i.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	return i.process(ctx, "stop")
}

func (i *InitD) RestartContext(ctx context.Context) error {
	if strings.TrimSpace(i.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	return i.process(ctx, "restart")
}

func (i *InitD) EnableContext(ctx context.Context) error {
	if strings.TrimSpace(i.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	return i.process(ctx, "enable")
}

func (i *InitD) DisableContext(ctx context.Context) error {
	if strings.TrimSpace(i.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	return i.process(ctx, "disable")
}

func (i *InitD) process(ctx context.Context, command string) error {
	if strings.TrimSpace(i.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	if strings.TrimSpace(command) == "" {
		return fmt.Errorf("%w, unusable command", ErrInvalidInput)
	}

	err := i.utility.QueryContext(ctx, i.target, command)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}
