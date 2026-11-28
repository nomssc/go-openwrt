//    _        _  __        __
//   (_)___   (_)/ /_   ___/ /
//  / // _ \ / // __/_ / _  /
// /_//_//_//_/ \__/(_)\_,_/
//

package initd

import (
	"context"
	"errors"
	"fmt"

	"github.com/nomssc/go-openwrt/initd/internal/invocation"
	"github.com/nomssc/go-openwrt/tools/connection"
	"github.com/nomssc/go-openwrt/tools/validation"
)

var (
	ErrNotInitialized = errors.New("init.d: not initialized")

	ErrInvalidArgument = errors.New("init.d: invalid argument")
	ErrMalformedPath   = errors.New("malformed path")

	ErrBrokenCommand = errors.New("init.d: broken command")

	ErrNotInstalled          = errors.New("init.d: not installed")
	ErrConnectionUnavailable = errors.New("init.d: connection unavailable")
)

type Invoker interface {
	ProcessContext(ctx context.Context, command string, arguments ...string) (int, error)
}

type Connector interface {
	Close() error
	Route() []string
	PrepareRemote(arguments []string) []string
}

type ConnectionDefault struct {
	*connection.ConnectionDefault
}

func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{connection.NewConnectionDefault()}
}

type ConnectionSSH struct {
	*connection.ConnectionSSH
}

func NewConnectionSSH(user, address string, port int, key string) *ConnectionSSH {
	return &ConnectionSSH{connection.NewConnectionSSH(user, address, port, key)}
}

type InitD struct {
	target string

	invocation Invoker

	connection Connector

	binary    string
	authentic bool
}

func Open(target string, connection Connector) *InitD {
	initd := &InitD{
		target: target,

		invocation: invocation.New(),

		connection: connection,

		binary:    "/etc/init.d",
		authentic: true,
	}

	return initd
}

func (i *InitD) Close() error {
	if !i.authentic {
		return ErrNotInitialized
	}

	return i.connection.Close()
}

func (i *InitD) StartContext(ctx context.Context) error {
	if !i.authentic {
		return ErrNotInitialized
	}

	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	credentials := i.connection.Route()

	remote := i.connection.PrepareRemote([]string{
		fmt.Sprintf("%s/%s", i.binary, i.target),
		"start",
	})

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return ErrBrokenCommand
	}

	code, err := i.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return handleError(code, err)
	}

	return nil
}

func (i *InitD) StopContext(ctx context.Context) error {
	if !i.authentic {
		return ErrNotInitialized
	}

	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	credentials := i.connection.Route()

	remote := i.connection.PrepareRemote([]string{
		fmt.Sprintf("%s/%s", i.binary, i.target),
		"stop",
	})

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return ErrBrokenCommand
	}

	code, err := i.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return handleError(code, err)
	}

	return nil
}

func (i *InitD) RestartContext(ctx context.Context) error {
	if !i.authentic {
		return ErrNotInitialized
	}

	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	credentials := i.connection.Route()

	remote := i.connection.PrepareRemote([]string{
		fmt.Sprintf("%s/%s", i.binary, i.target),
		"restart",
	})

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return ErrBrokenCommand
	}

	code, err := i.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return handleError(code, err)
	}

	return nil
}

func (i *InitD) EnableContext(ctx context.Context) error {
	if !i.authentic {
		return ErrNotInitialized
	}

	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	credentials := i.connection.Route()

	remote := i.connection.PrepareRemote([]string{
		fmt.Sprintf("%s/%s", i.binary, i.target),
		"enable",
	})

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return ErrBrokenCommand
	}

	code, err := i.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return handleError(code, err)
	}

	return nil
}

func (i *InitD) DisableContext(ctx context.Context) error {
	if !i.authentic {
		return ErrNotInitialized
	}

	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	credentials := i.connection.Route()

	remote := i.connection.PrepareRemote([]string{
		fmt.Sprintf("%s/%s", i.binary, i.target),
		"disable",
	})

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return ErrBrokenCommand
	}

	code, err := i.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return handleError(code, err)
	}

	return nil
}

func handleError(code int, err error) error {
	switch code {
	case 127:
		return ErrNotInstalled
	case 255:
		return ErrConnectionUnavailable
	}

	return fmt.Errorf("init.d: %w", err)
}
