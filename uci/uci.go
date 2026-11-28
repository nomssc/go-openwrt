//              _
//  __ __ ____ (_)
// / // // __// /
// \_,_/ \__//_/
//

package uci

import (
	"context"
	"errors"
	"fmt"
	"github.com/nomssc/go-openwrt/tools/connection"
	"github.com/nomssc/go-openwrt/tools/validation"
	"github.com/nomssc/go-openwrt/uci/internal/invocation"
	"strings"
)

var (
	ErrNotInitialized = errors.New("uci: not initialized")

	ErrInvalidArgument = errors.New("uci: invalid argument")
	ErrMalformedPath   = errors.New("malformed path")
	ErrMalformedType   = errors.New("malformed type")
	ErrMalformedValue  = errors.New("malformed value")

	ErrBrokenCommand = errors.New("uci: broken command")

	ErrOutOfMemory      = errors.New("uci: out of memory")
	ErrBadSyntax        = errors.New("uci: bad syntax")
	ErrPermissionDenied = errors.New("uci: permission denied")
	ErrDamagedFile      = errors.New("uci: damaged file")
	ErrNotFound         = errors.New("uci: not found")

	ErrNotInstalled          = errors.New("uci: not installed")
	ErrConnectionUnavailable = errors.New("uci: connection unavailable")

	ErrCantConvert = errors.New("uci: can't convert")
)

type Invoker interface {
	ProcessContext(ctx context.Context, command string, arguments ...string) (string, int, error)
}

type Connector interface {
	Close() error
	Route() []string
	PrepareRemote(arguments []string) []string
	ClearSymbols(value string) string
	Delimit() string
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

type UCI struct {
	target string

	invocation Invoker

	connection Connector

	binary    string
	authentic bool
}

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

func (u *UCI) Close() error {
	if !u.authentic {
		return ErrNotInitialized
	}

	return u.connection.Close()
}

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
