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
	"time"

	"github.com/nomssc/go-openwrt/tools/rpc"
	"github.com/nomssc/go-openwrt/tools/validation"
	"golang.org/x/crypto/ssh"
)

const (
	binary = "/etc/init.d"
)

var (
	// ErrInvalidArgument is reported when a service name fails validation.
	ErrInvalidArgument = errors.New("init.d: invalid argument")
	// ErrMalformedPath is reported alongside ErrInvalidArgument when the
	// service name contains characters outside the accepted set.
	ErrMalformedPath = errors.New("malformed path")
)

type Caller interface {
	Query(command string, arguments []string) (string, error)
	QueryContext(ctx context.Context, command string, arguments []string) (string, error)
	Close() error
}

type SSHConfig struct {
	User string
	Host string
	Port string
	Auth []ssh.AuthMethod

	Callback ssh.HostKeyCallback

	Timeout time.Duration
}

type SSH struct {
	*rpc.SSH
}

func NewRPCSSH(config SSHConfig) (*SSH, error) {
	r, err := rpc.NewSSH(rpc.SSHConfig{
		User: config.User,
		Host: config.Host,
		Port: config.Port,
		Auth: config.Auth,

		Callback: config.Callback,

		Timeout: config.Timeout,
	})
	if err != nil {
		return nil, err
	}

	return &SSH{SSH: r}, nil
}

// InitD controls a single OpenWrt service through its /etc/init.d script. Use
// Open to create one and Close to release its connection.
type InitD struct {
	target string

	remote Caller
}

// Open returns an InitD bound to the service named target, such as "passwall",
// and to the given connection.
func Open(target string, remote ...Caller) *InitD {
	var r Caller

	if len(remote) != 0 {
		r = remote[0]
	}

	if r == nil {
		r = rpc.NewDefault()
	}

	i := &InitD{
		target: target,

		remote: r,
	}

	return i
}

// Close releases the connection held by the InitD. The InitD must not be used
// after Close returns.
func (i *InitD) Close() error {
	err := i.remote.Close()
	if err != nil {
		return err
	}

	return nil
}

// StartContext starts the service.
func (i *InitD) StartContext(ctx context.Context) error {
	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	_, err := i.remote.QueryContext(
		ctx,
		fmt.Sprintf("%s/%s", binary, i.target),
		[]string{"start"},
	)
	if err != nil {
		return fmt.Errorf("init.d: %w", err)
	}

	return nil
}

// StopContext stops the service.
func (i *InitD) StopContext(ctx context.Context) error {
	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	_, err := i.remote.QueryContext(
		ctx,
		fmt.Sprintf("%s/%s", binary, i.target),
		[]string{"stop"},
	)
	if err != nil {
		return fmt.Errorf("init.d: %w", err)
	}

	return nil
}

// RestartContext restarts the service.
func (i *InitD) RestartContext(ctx context.Context) error {
	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	_, err := i.remote.QueryContext(
		ctx,
		fmt.Sprintf("%s/%s", binary, i.target),
		[]string{"restart"},
	)
	if err != nil {
		return fmt.Errorf("init.d: %w", err)
	}

	return nil
}

// EnableContext enables the service so it starts automatically on boot.
func (i *InitD) EnableContext(ctx context.Context) error {
	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	_, err := i.remote.QueryContext(
		ctx,
		fmt.Sprintf("%s/%s", binary, i.target),
		[]string{"enable"},
	)
	if err != nil {
		return fmt.Errorf("init.d: %w", err)
	}

	return nil
}

// DisableContext disables the service so it no longer starts automatically on
// boot.
func (i *InitD) DisableContext(ctx context.Context) error {
	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	_, err := i.remote.QueryContext(
		ctx,
		fmt.Sprintf("%s/%s", binary, i.target),
		[]string{"disable"},
	)
	if err != nil {
		return fmt.Errorf("init.d: %w", err)
	}

	return nil
}
