//	            _
//	__ __ ____ (_)
// / // // __// /
// \_,_/ \__//_/

// Package uci reads and writes OpenWrt's Unified Configuration Interface.
// A [UCI] value is bound to one configuration, such as "network" or "firewall",
// and runs the uci binary through a [Caller], either locally or over SSH.
// Output from show and get is parsed into the [Config], [Section], and [Option]
// models.
package uci

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nomssc/go-openwrt/tools/rpc"
	"github.com/nomssc/go-openwrt/tools/validation"
	"golang.org/x/crypto/ssh"
)

const (
	binary    = "uci"
	delimiter = "\x1f"
)

var (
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

	// ErrCantConvert is reported when uci output cannot be parsed into the
	// expected model.
	ErrCantConvert = errors.New("uci: can't convert")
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

// SSH is a [Caller] that runs uci commands over an SSH connection. It is safe
// for concurrent use and must be closed with [rpc.SSH.Close] when no longer
// needed.
type SSH struct {
	*rpc.SSH
}

// NewSSH connects to an OpenWrt device over SSH and returns a caller bound to
// it. The caller must be closed when no longer needed.
func NewSSH(config SSHConfig) (*SSH, error) {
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

// UCI reads and writes one configuration through a [Caller]. It is safe for
// concurrent use when the underlying caller is.
type UCI struct {
	target string

	remote Caller
}

// New returns a [UCI] bound to target, such as "network". If no caller is
// supplied, the local [rpc.Default] is used.
func New(target string, remote ...Caller) *UCI {
	var r Caller

	if len(remote) != 0 {
		r = remote[0]
	}

	if r == nil {
		r = rpc.NewDefault()
	}

	u := &UCI{
		target: target,

		remote: r,
	}

	return u
}

// Close releases the connection held by the UCI. The UCI must not be used after
// Close returns.
func (u *UCI) Close() error {
	err := u.remote.Close()
	if err != nil {
		return err
	}

	return nil
}

// Commit is a no Context variation of [UCI.CommitContext].
func (u *UCI) Commit(path ...string) error {
	return u.CommitContext(context.Background(), path...)
}

// Revert is a no Context variation of [UCI.RevertContext].
func (u *UCI) Revert(path ...string) error {
	return u.RevertContext(context.Background(), path...)
}

// Add is a no Context variation of [UCI.AddContext].
func (u *UCI) Add(tt string) (string, error) {
	return u.AddContext(context.Background(), tt)
}

// Delete is a no Context variation of [UCI.DeleteContext].
func (u *UCI) Delete(path ...string) error {
	return u.DeleteContext(context.Background(), path...)
}

// Set is a no Context variation of [UCI.SetContext].
func (u *UCI) Set(value string, path ...string) error {
	return u.SetContext(context.Background(), value, path...)
}

// AddList is a no Context variation of [UCI.AddListContext].
func (u *UCI) AddList(value string, path ...string) error {
	return u.AddListContext(context.Background(), value, path...)
}

// DeleteList is a no Context variation of [UCI.DeleteListContext].
func (u *UCI) DeleteList(value string, path ...string) error {
	return u.DeleteListContext(context.Background(), value, path...)
}

// Show is a no Context variation of [UCI.ShowContext].
func (u *UCI) Show(path ...string) (Config, error) {
	return u.ShowContext(context.Background(), path...)
}

// Get is a no Context variation of [UCI.GetContext].
func (u *UCI) Get(path ...string) ([]string, error) {
	return u.GetContext(context.Background(), path...)
}

// CommitContext writes pending changes to disk. With no path it commits the
// whole configuration; otherwise it commits the given path.
func (u *UCI) CommitContext(ctx context.Context, path ...string) error {
	p := append([]string{u.target}, path...)

	if !validation.IsValidPath(p) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	_, err := u.remote.QueryContext(
		ctx,
		binary,
		[]string{
			"commit", strings.Join(p, "."),
		},
	)
	if err != nil {
		return wrapError(err)
	}

	return nil
}

// RevertContext discards pending changes for the given path, or for the whole
// configuration when no path is supplied.
func (u *UCI) RevertContext(ctx context.Context, path ...string) error {
	p := append([]string{u.target}, path...)

	if !validation.IsValidPath(p) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	_, err := u.remote.QueryContext(
		ctx,
		binary,
		[]string{
			"revert", strings.Join(p, "."),
		},
	)
	if err != nil {
		return wrapError(err)
	}

	return nil
}

// AddContext creates a new anonymous section of type tt and returns its
// generated name.
func (u *UCI) AddContext(ctx context.Context, tt string) (string, error) {
	if !validation.IsValidKey(u.target) {
		return "", fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	if !validation.IsValidType(tt) {
		return "", fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedType)
	}

	raw, err := u.remote.QueryContext(
		ctx,
		binary,
		[]string{
			"add", u.target, tt,
		})
	if err != nil {
		return "", wrapError(err)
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
	p := append([]string{u.target}, path...)

	if len(p) < 2 || !validation.IsValidPath(p) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	_, err := u.remote.QueryContext(
		ctx,
		binary,
		[]string{
			"delete", strings.Join(p, "."),
		},
	)
	if err != nil {
		return wrapError(err)
	}

	return nil
}

// SetContext sets the option at the given path to value, replacing any previous
// value. The path must contain exactly a section and an option.
func (u *UCI) SetContext(ctx context.Context, value string, path ...string) error {
	p := append([]string{u.target}, path...)

	if len(p) != 3 || !validation.IsValidPath(p) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedValue)
	}

	_, err := u.remote.QueryContext(
		ctx,
		binary,
		[]string{
			"set", fmt.Sprintf("%s=%s", strings.Join(p, "."), value),
		},
	)
	if err != nil {
		return wrapError(err)
	}

	return nil
}

// AddListContext appends value to the list option at the given path. The path
// must contain exactly a section and an option.
func (u *UCI) AddListContext(ctx context.Context, value string, path ...string) error {
	p := append([]string{u.target}, path...)

	if len(p) != 3 || !validation.IsValidPath(p) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedValue)
	}

	_, err := u.remote.QueryContext(
		ctx,
		binary,
		[]string{
			"add_list", fmt.Sprintf("%s=%s", strings.Join(p, "."), value),
		},
	)
	if err != nil {
		return wrapError(err)
	}

	return nil
}

// DeleteListContext removes value from the list option at the given path. The
// path must contain exactly a section and an option.
func (u *UCI) DeleteListContext(ctx context.Context, value string, path ...string) error {
	p := append([]string{u.target}, path...)

	if len(p) != 3 || !validation.IsValidPath(p) {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedValue)
	}

	_, err := u.remote.QueryContext(
		ctx,
		binary,
		[]string{
			"del_list", fmt.Sprintf("%s=%s", strings.Join(p, "."), value),
		},
	)
	if err != nil {
		return wrapError(err)
	}

	return nil
}

// ShowContext returns the configuration at the given path. With no path it
// returns the whole configuration; with one segment it returns the named
// section. The output is parsed into a Config.
func (u *UCI) ShowContext(ctx context.Context, path ...string) (Config, error) {
	p := append([]string{u.target}, path...)

	if len(p) > 2 || !validation.IsValidPath(p) {
		return Config{}, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	raw, err := u.remote.QueryContext(
		ctx,
		binary,
		[]string{
			"-d", delimiter,
			"show", strings.Join(p, "."),
		},
	)
	if err != nil {
		return Config{}, wrapError(err)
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
	p := append([]string{u.target}, path...)

	if len(p) < 2 || !validation.IsValidPath(p) {
		return nil, fmt.Errorf("%w, %w", ErrInvalidArgument, ErrMalformedPath)
	}

	raw, err := u.remote.QueryContext(
		ctx,
		binary,
		[]string{
			"-d", delimiter,
			"get", strings.Join(p, "."),
		},
	)
	if err != nil {
		return nil, wrapError(err)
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

func wrapError(err error) error {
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
		return fmt.Errorf("uci: %w", err)
	}
}
