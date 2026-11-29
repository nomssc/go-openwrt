//	            _
//	__ __ ____ (_)
// / // // __// /
// \_,_/ \__//_/

// Package uci reads and writes OpenWrt's Unified Configuration Interface.
// A UCI value is bound to one configuration, such as "network" or "firewall",
// and runs the uci binary through a Connector, either locally or over SSH.
// Output from show and get is parsed into the Config, Section, and Option
// models.
package uci

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/nomssc/go-openwrt/tools/connection"
	"github.com/nomssc/go-openwrt/tools/validation"
	"github.com/nomssc/go-openwrt/uci/internal/invocation"
)

var (
	// ErrNotInitialized is reported when a UCI that was not created with
	// Open is used.
	ErrNotInitialized = errors.New("uci: not initialized")

	// ErrInvalidArgument is reported when an argument fails validation before
	// uci is invoked.
	ErrInvalidArgument = errors.New("uci: invalid argument")
	// ErrMalformedPath is reported alongside ErrInvalidArgument when a path has
	// the wrong number of segments or contains characters outside the accepted
	// set.
	ErrMalformedPath = errors.New("malformed path")
	// ErrMalformedType is reported alongside ErrInvalidArgument when a section
	// type contains characters outside the accepted set.
	ErrMalformedType = errors.New("malformed type")
	// ErrMalformedValue is reported alongside ErrInvalidArgument when a value is
	// empty or whitespace only.
	ErrMalformedValue = errors.New("malformed value")

	// ErrBrokenCommand is reported when the connection and arguments do not form
	// a runnable command.
	ErrBrokenCommand = errors.New("uci: broken command")

	// ErrOutOfMemory is reported when uci runs out of memory.
	ErrOutOfMemory = errors.New("uci: out of memory")
	// ErrBadSyntax is reported when uci rejects a command as invalid.
	ErrBadSyntax = errors.New("uci: bad syntax")
	// ErrPermissionDenied is reported when a configuration file cannot be read
	// or written.
	ErrPermissionDenied = errors.New("uci: permission denied")
	// ErrDamagedFile is reported when a configuration file is damaged and cannot
	// be parsed.
	ErrDamagedFile = errors.New("uci: damaged file")
	// ErrNotFound is reported when the requested configuration, section, or
	// option does not exist.
	ErrNotFound = errors.New("uci: not found")

	// ErrNotInstalled is reported when the uci binary is not installed on the
	// device.
	ErrNotInstalled = errors.New("uci: not installed")
	// ErrConnectionUnavailable is reported when the device cannot be reached over
	// the connection.
	ErrConnectionUnavailable = errors.New("uci: connection unavailable")

	// ErrCantConvert is reported when uci output cannot be parsed into the
	// expected model.
	ErrCantConvert = errors.New("uci: can't convert")
)

// Invoker runs a command and returns its standard output, exit code, and any
// error. The production implementation executes the command through os/exec.
type Invoker interface {
	ProcessContext(ctx context.Context, command string, arguments ...string) (string, int, error)
}

// Connector describes the transport a UCI uses to reach the device. In
// addition to routing and quoting, it supplies the delimiter used to split
// multi-valued output. It is satisfied by the ConnectionDefault and
// ConnectionSSH adapters below.
type Connector interface {
	Close() error
	Route() []string
	PrepareRemote(arguments []string) []string
	ClearSymbols(value string) string
	Delimit() string
}

// ConnectionDefault adapts the local connection from the connection package to
// the Connector interface.
type ConnectionDefault struct {
	*connection.ConnectionDefault
}

// NewConnectionDefault returns a UCI connection that runs commands on the local
// machine.
func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{connection.NewConnectionDefault()}
}

// ConnectionSSH adapts the SSH connection from the connection package to the
// Connector interface.
type ConnectionSSH struct {
	*connection.ConnectionSSH
}

// NewConnectionSSH returns a UCI connection that runs commands on the device at
// address over SSH as user, authenticating with the private key at key.
func NewConnectionSSH(user, address string, port int, key string) *ConnectionSSH {
	return &ConnectionSSH{connection.NewConnectionSSH(user, address, port, key)}
}

// UCI reads and writes one OpenWrt configuration, such as "network". Use Open
// to create one and Close to release its connection.
type UCI struct {
	target string

	invocation Invoker

	connection Connector

	binary    string
	authentic bool
}

// Open returns a UCI bound to the configuration named target and to the given
// connection.
func Open(target string, connection Connector) *UCI {
	uci := &UCI{
		target: target,

		invocation: invocation.New(),

		connection: connection,

		binary:    "uci",
		authentic: true,
	}

	return uci
}

// Close releases the connection held by the UCI. The UCI must not be used after
// Close returns.
func (u *UCI) Close() error {
	if !u.authentic {
		return ErrNotInitialized
	}

	return u.connection.Close()
}

// CommitContext writes pending changes to disk. With no path it commits the
// whole configuration; otherwise it commits the given path.
func (u *UCI) CommitContext(ctx context.Context, path ...string) error {
	if !u.authentic {
		return ErrNotInitialized
	}

	p := append([]string{u.target}, path...)

	if !validation.IsValidPath(p) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 3)
	remote = append(remote,
		u.binary,
		"commit",
		strings.Join(p, "."),
	)
	remote = u.connection.PrepareRemote(remote)

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return ErrBrokenCommand
	}

	_, code, err := u.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return handleError(code, err)
	}

	return nil
}

// RevertContext discards pending changes for the given path, or for the whole
// configuration when no path is supplied.
func (u *UCI) RevertContext(ctx context.Context, path ...string) error {
	if !u.authentic {
		return ErrNotInitialized
	}

	p := append([]string{u.target}, path...)

	if !validation.IsValidPath(p) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 3)
	remote = append(remote,
		u.binary,
		"revert",
		strings.Join(p, "."),
	)
	remote = u.connection.PrepareRemote(remote)

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return ErrBrokenCommand
	}

	_, code, err := u.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return handleError(code, err)
	}

	return nil
}

// AddContext creates a new anonymous section of type tt and returns its
// generated name.
func (u *UCI) AddContext(ctx context.Context, tt string) (string, error) {
	if !u.authentic {
		return "", ErrNotInitialized
	}

	if !validation.IsValidKey(u.target) {
		return "", fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	if !validation.IsValidType(tt) {
		return "", fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedType)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 4)
	remote = append(remote,
		u.binary,
		"add",
		u.target,
		tt,
	)
	remote = u.connection.PrepareRemote(remote)

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return "", ErrBrokenCommand
	}

	raw, code, err := u.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return "", handleError(code, err)
	}

	list, ok := toList(raw)
	if !ok {
		return "", ErrCantConvert
	}

	return strings.Join(list, ""), nil
}

// DeleteContext removes the section or option at the given path. The path must
// contain at least one segment beyond the configuration.
func (u *UCI) DeleteContext(ctx context.Context, path ...string) error {
	if !u.authentic {
		return ErrNotInitialized
	}

	p := append([]string{u.target}, path...)

	if len(p) < 2 || !validation.IsValidPath(p) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 3)
	remote = append(remote,
		u.binary,
		"delete",
		strings.Join(p, "."),
	)
	remote = u.connection.PrepareRemote(remote)

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return ErrBrokenCommand
	}

	_, code, err := u.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return handleError(code, err)
	}

	return nil
}

// SetContext sets the option at the given path to value, replacing any previous
// value. The path must contain exactly a section and an option.
func (u *UCI) SetContext(ctx context.Context, value string, path ...string) error {
	if !u.authentic {
		return ErrNotInitialized
	}

	p := append([]string{u.target}, path...)

	if len(p) != 3 || !validation.IsValidPath(p) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedValue)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 3)
	remote = append(
		remote,
		u.binary,
		"set",
		fmt.Sprintf("%s=%s", strings.Join(p, "."), u.connection.ClearSymbols(value)),
	)
	remote = u.connection.PrepareRemote(remote)

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return ErrBrokenCommand
	}

	_, code, err := u.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return handleError(code, err)
	}

	return nil
}

// AddListContext appends value to the list option at the given path. The path
// must contain exactly a section and an option.
func (u *UCI) AddListContext(ctx context.Context, value string, path ...string) error {
	if !u.authentic {
		return ErrNotInitialized
	}

	p := append([]string{u.target}, path...)

	if len(p) != 3 || !validation.IsValidPath(p) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedValue)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 3)
	remote = append(
		remote,
		u.binary,
		"add_list",
		fmt.Sprintf("%s=%s", strings.Join(p, "."), u.connection.ClearSymbols(value)),
	)
	remote = u.connection.PrepareRemote(remote)

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return ErrBrokenCommand
	}

	_, code, err := u.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return handleError(code, err)
	}

	return nil
}

// DeleteListContext removes value from the list option at the given path. The
// path must contain exactly a section and an option.
func (u *UCI) DeleteListContext(ctx context.Context, value string, path ...string) error {
	if !u.authentic {
		return ErrNotInitialized
	}

	p := append([]string{u.target}, path...)

	if len(p) != 3 || !validation.IsValidPath(p) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedValue)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 3)
	remote = append(
		remote,
		u.binary,
		"del_list",
		fmt.Sprintf("%s=%s", strings.Join(p, "."), u.connection.ClearSymbols(value)),
	)
	remote = u.connection.PrepareRemote(remote)

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return ErrBrokenCommand
	}

	_, code, err := u.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return handleError(code, err)
	}

	return nil
}

// ShowContext returns the configuration at the given path. With no path it
// returns the whole configuration; with one segment it returns the named
// section. The output is parsed into a Config.
func (u *UCI) ShowContext(ctx context.Context, path ...string) (Config, error) {
	if !u.authentic {
		return Config{}, ErrNotInitialized
	}

	p := append([]string{u.target}, path...)

	if len(p) > 2 || !validation.IsValidPath(p) {
		return Config{}, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 5)
	remote = append(remote,
		u.binary,
		"show",
		strings.Join(p, "."),
	)
	remote = u.connection.PrepareRemote(remote)

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return Config{}, ErrBrokenCommand
	}

	raw, code, err := u.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return Config{}, handleError(code, err)
	}

	config, ok := toConfig(raw)
	if !ok {
		return Config{}, ErrCantConvert
	}

	return config, nil
}

// GetContext returns the values at the given path. A path ending at a section
// returns the section type as a single value; a path ending at an option returns
// that option's values. At least one segment beyond the configuration is
// required.
func (u *UCI) GetContext(ctx context.Context, path ...string) ([]string, error) {
	if !u.authentic {
		return nil, ErrNotInitialized
	}

	p := append([]string{u.target}, path...)

	if len(p) < 2 || !validation.IsValidPath(p) {
		return nil, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	credentials := u.connection.Route()

	remote := make([]string, 0, 5)
	remote = append(remote,
		u.binary,
		"-d", u.connection.Delimit(),
		"get",
		strings.Join(p, "."),
	)
	remote = u.connection.PrepareRemote(remote)

	command := make([]string, 0, len(credentials)+len(remote))
	command = append(command, credentials...)
	command = append(command, remote...)

	if len(command) < 2 {
		return nil, ErrBrokenCommand
	}

	raw, code, err := u.invocation.ProcessContext(ctx, command[0], command[1:]...)
	if err != nil {
		return nil, handleError(code, err)
	}

	switch len(p) {
	case 2:
		tt, ok := toType(raw)
		if !ok {
			return nil, ErrCantConvert
		}

		return []string{tt}, nil
	default:
		list, ok := toList(raw)
		if !ok {
			return nil, ErrCantConvert
		}

		return list, nil
	}
}

func handleError(code int, err error) error {
	switch {
	case strings.Contains(err.Error(), "uci: Out of memory"):
		return ErrOutOfMemory
	case strings.Contains(err.Error(), "uci: Invalid argument"):
		return ErrBadSyntax
	case strings.Contains(err.Error(), "uci: I/O error"):
		return ErrPermissionDenied
	case strings.Contains(err.Error(), "uci: Parse error"):
		return ErrDamagedFile
	case strings.Contains(err.Error(), "uci: Entry not found"):
		return ErrNotFound
	default:
		switch code {
		case 127:
			return ErrNotInstalled
		case 255:
			return ErrConnectionUnavailable
		}

		return fmt.Errorf("uci: %w", err)
	}
}
