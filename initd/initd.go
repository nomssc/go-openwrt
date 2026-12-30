//	  _        _  __        __
//	 (_)___   (_)/ /_   ___/ /
//	/ // _ \ / // __/_ / _  /
// /_//_//_//_/ \__/(_)\_,_/

// Package initd controls services on an OpenWrt device through their
// /etc/init.d scripts. An [InitD] value is bound to a single service,
// such as "network" or "firewall", and runs the uci binary through a
// [Caller], either locally or over SSH.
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
	module = "go-initd"
	binary = "/etc/init.d"
)

var (
	// ErrArgumentsMalformed is reported when the service name contains characters
	// outside the accepted set.
	ErrArgumentsMalformed  = errors.New("arguments are malformed")
	ErrUtilityNotInstalled = errors.New("utility is not installed")
)

// Caller runs an external command and returns its trimmed standard output.
// QueryContext must stop the command and wrap [context.Context.Err] when ctx is
// done. Implementations must be safe for concurrent use.
type Caller interface {
	Query(command string, arguments []string) (string, error)
	QueryContext(ctx context.Context, command string, arguments []string) (string, error)
	Close() error
}

// SSHConfig configures an [SSH] caller.
type SSHConfig struct {
	// User is the remote login name.
	User string
	// Host is the remote host or IP address.
	Host string
	// Port is the remote TCP port.
	Port string
	// Auth lists the authentication methods offered to the server.
	Auth []ssh.AuthMethod
	// Callback verifies the server host key. It must not be nil.
	Callback ssh.HostKeyCallback
	// Timeout bounds the initial TCP dial.
	Timeout time.Duration
}

// SSH is a [Caller] that controls init.d services over an SSH connection. It is
// safe for concurrent use and must be closed with [rpc.SSH.Close] when no
// longer needed.
type SSH struct {
	*rpc.SSH
}

// NewSSH connects to an OpenWrt device over SSH and returns a caller bound to
// it. The caller must be closed when no longer needed.
func NewSSH(config SSHConfig) (*SSH, error) {
	r, err := rpc.NewSSH(rpc.SSHConfig{
		User:     config.User,
		Host:     config.Host,
		Port:     config.Port,
		Auth:     config.Auth,
		Callback: config.Callback,
		Timeout:  config.Timeout,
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

// New returns an InitD bound to the service named target, such as "passwall",
// and to the given connection.
func New(target string, remote ...Caller) *InitD {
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
	return i.remote.Close()
}

// Start is a no Context variation of [InitD.StartContext].
func (i *InitD) Start() error {
	return i.StartContext(context.Background())
}

// Stop is a no Context variation of [InitD.StopContext].
func (i *InitD) Stop() error {
	return i.StopContext(context.Background())
}

// Restart is a no Context variation of [InitD.RestartContext].
func (i *InitD) Restart() error {
	return i.RestartContext(context.Background())
}

// Enable is a no Context variation of [InitD.EnableContext].
func (i *InitD) Enable() error {
	return i.EnableContext(context.Background())
}

// Disable is a no Context variation of [InitD.DisableContext].
func (i *InitD) Disable() error {
	return i.DisableContext(context.Background())
}

// StartContext starts the service.
func (i *InitD) StartContext(ctx context.Context) error {
	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	_, err := i.remote.QueryContext(
		ctx,
		fmt.Sprintf("%s/%s", binary, i.target),
		[]string{"start"},
	)
	if err != nil {
		return wrapError(err)
	}

	return nil
}

// StopContext stops the service.
func (i *InitD) StopContext(ctx context.Context) error {
	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	_, err := i.remote.QueryContext(
		ctx,
		fmt.Sprintf("%s/%s", binary, i.target),
		[]string{"stop"},
	)
	if err != nil {
		return wrapError(err)
	}

	return nil
}

// RestartContext restarts the service.
func (i *InitD) RestartContext(ctx context.Context) error {
	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	_, err := i.remote.QueryContext(
		ctx,
		fmt.Sprintf("%s/%s", binary, i.target),
		[]string{"restart"},
	)
	if err != nil {
		return wrapError(err)
	}

	return nil
}

// EnableContext enables the service so it starts automatically on boot.
func (i *InitD) EnableContext(ctx context.Context) error {
	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	_, err := i.remote.QueryContext(
		ctx,
		fmt.Sprintf("%s/%s", binary, i.target),
		[]string{"enable"},
	)
	if err != nil {
		return wrapError(err)
	}

	return nil
}

// DisableContext disables the service so it no longer starts automatically on
// boot.
func (i *InitD) DisableContext(ctx context.Context) error {
	if !validation.IsValidKey(i.target) {
		return fmt.Errorf("%s: %w", module, ErrArgumentsMalformed)
	}

	_, err := i.remote.QueryContext(
		ctx,
		fmt.Sprintf("%s/%s", binary, i.target),
		[]string{"disable"},
	)
	if err != nil {
		return wrapError(err)
	}

	return nil
}

func wrapError(err error) error {
	switch {
	case errors.Is(err, rpc.ErrUtilityNotInstalled):
		return fmt.Errorf("%s: %w", module, ErrUtilityNotInstalled)
	default:
		return fmt.Errorf("%s: process failed (%w)", module, err)
	}
}
