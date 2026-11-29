//	  _        _  __        __
//	 (_)___   (_)/ /_   ___/ /
//	/ // _ \ / // __/_ / _  /
// /_//_//_//_/ \__/(_)\_,_/

// Package initd controls services on an OpenWrt device through their
// /etc/init.d scripts. An InitD value is bound to a single service and exposes
// the start, stop, restart, enable, and disable actions.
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
	// ErrNotInitialized is reported when an InitD that was not created with
	// Open is used.
	ErrNotInitialized = errors.New("init.d: not initialized")

	// ErrInvalidArgument is reported when a service name fails validation.
	ErrInvalidArgument = errors.New("init.d: invalid argument")

	// ErrMalformedPath is reported alongside ErrInvalidArgument when the
	// service name contains characters outside the accepted set.
	ErrMalformedPath = errors.New("malformed path")

	// ErrBrokenCommand is reported when no command could be assembled.
	ErrBrokenCommand = errors.New("init.d: broken command")

	// ErrNotInstalled is reported when the init.d script does not exist on the
	// device.
	ErrNotInstalled = errors.New("init.d: not installed")

	// ErrConnectionUnavailable is reported when the device cannot be reached.
	ErrConnectionUnavailable = errors.New("init.d: connection unavailable")
)

// Invoker runs a command and returns its exit code and any error. The
// production implementation executes the command through os/exec.
type Invoker interface {
	ProcessContext(ctx context.Context, command string, arguments ...string) (int, error)
}

// Connector describes the transport an InitD uses to reach the device. It is
// satisfied by the ConnectionDefault and ConnectionSSH adapters below.
type Connector interface {
	Close() error
	Route() []string
	PrepareRemote(arguments []string) []string
}

// ConnectionDefault adapts the local connection from the connection package to
// the Connector interface.
type ConnectionDefault struct {
	*connection.ConnectionDefault
}

// NewConnectionDefault returns an InitD connection that runs commands on the
// local machine.
func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{connection.NewConnectionDefault()}
}

// ConnectionSSH adapts the SSH connection from the connection package to the
// Connector interface.
type ConnectionSSH struct {
	*connection.ConnectionSSH
}

// NewConnectionSSH returns an InitD connection that runs commands on the device
// at address over SSH as user, authenticating with the private key at key.
func NewConnectionSSH(user, address string, port int, key string) *ConnectionSSH {
	return &ConnectionSSH{connection.NewConnectionSSH(user, address, port, key)}
}

// InitD controls a single OpenWrt service through its /etc/init.d script. Use
// Open to create one and Close to release its connection.
type InitD struct {
	target string

	invocation Invoker

	connection Connector

	binary    string
	authentic bool
}

// Open returns an InitD bound to the service named target, such as "passwall",
// and to the given connection.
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

// Close releases the connection held by the InitD. The InitD must not be used
// after Close returns.
func (i *InitD) Close() error {
	if !i.authentic {
		return ErrNotInitialized
	}

	return i.connection.Close()
}

// StartContext starts the service.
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

// StopContext stops the service.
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

// RestartContext restarts the service.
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

// EnableContext enables the service so it starts automatically on boot.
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

// DisableContext disables the service so it no longer starts automatically on
// boot.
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
