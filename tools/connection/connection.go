//                                   __   _
//  ____ ___   ___   ___  ___  ____ / /_ (_)___   ___
// / __// _ \ / _ \ / _ \/ -_)/ __// __// // _ \ / _ \
// \__/ \___//_//_//_//_/\__/ \__/ \__//_/ \___//_//_/

// Package connection provides the transports that run commands on an OpenWrt
// device. ConnectionDefault executes them on the local machine, while
// ConnectionSSH runs them on a remote device over a multiplexed SSH session.
// Both satisfy the Connector contract expected by the uci and initd packages.
package connection

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// ErrNotInitialized is reported when a connection that was not created with
// NewConnectionDefault or NewConnectionSSH is used. The connection methods
// panic with it.
var ErrNotInitialized = errors.New("connection: not initialized")

// ConnectionDefault is the local transport. It runs commands directly on the
// machine executing this library and performs no shell quoting, because no
// remote shell separates it from the command.
type ConnectionDefault struct {
	authentic bool
}

// NewConnectionDefault returns an initialized local connection.
func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{
		authentic: true,
	}
}

// Close releases the resources held by the connection. The local connection
// holds none, so Close only verifies that the connection is initialized.
func (c *ConnectionDefault) Close() error {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	return nil
}

// Route returns the command prefix that selects the remote host. The local
// connection needs none, so Route returns an empty slice.
func (c *ConnectionDefault) Route() []string {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	return []string{}
}

// PrepareRemote returns arguments unchanged, because no shell layer separates
// the local connection from the command it runs.
func (c *ConnectionDefault) PrepareRemote(arguments []string) []string {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	return arguments
}

// ClearSymbols quotes value as a single shell argument. It wraps value in
// single quotes and escapes any single quotes it contains.
func (c *ConnectionDefault) ClearSymbols(value string) string {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	if strings.TrimSpace(value) == "" {
		return ""
	}

	var cleared string

	cleared = strings.ReplaceAll(value, `'`, `'\''`)
	cleared = "'" + cleared + "'"

	return cleared
}

// Delimit returns the separator used to split multi-valued UCI output.
func (c *ConnectionDefault) Delimit() string {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	return "' '"
}

// ConnectionSSH is the SSH transport. It runs commands on a remote device over
// a shared SSH master connection, which stays open until Close is called.
type ConnectionSSH struct {
	user    string
	address string
	port    int
	key     string
	options []string
	control string

	binary    string
	authentic bool
}

// NewConnectionSSH returns a connection that runs commands on address as user
// over SSH at port, authenticating with the private key stored at key. The
// connection is multiplexed through a control socket derived from the target,
// so every command reuses one SSH session.
func NewConnectionSSH(user, address string, port int, key string) *ConnectionSSH {
	hash := sha256.Sum256([]byte(fmt.Sprintf("%s@%s:%d", user, address, port)))
	control := filepath.Join(os.TempDir(), fmt.Sprintf("pwssh-%x", hash[:8]))

	return &ConnectionSSH{
		user:    user,
		address: address,
		port:    port,
		key:     key,
		control: control,
		options: []string{
			"-o", "BatchMode=yes",
			"-o", "IdentitiesOnly=yes",
			"-o", "PasswordAuthentication=no",
			"-o", "KbdInteractiveAuthentication=no",
			"-o", "StrictHostKeyChecking=accept-new",
			"-o", "ConnectTimeout=5",
			"-o", "ServerAliveInterval=5",
			"-o", "ServerAliveCountMax=2",
			"-o", "LogLevel=ERROR",
			"-o", "ControlMaster=auto",
			"-o", "ControlPath=" + control,
			"-o", "ControlPersist=5m",
			"-T",
		},

		binary:    "ssh",
		authentic: true,
	}
}

// Close terminates the shared SSH master connection and removes its control
// socket. It is safe to call even if no master connection was established.
func (c *ConnectionSSH) Close() error {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	if c.control == "" {
		return nil
	}

	cmd := exec.CommandContext(
		context.Background(),
		c.binary,
		"-o", "BatchMode=yes",
		"-o", "IdentitiesOnly=yes",
		"-o", "StrictHostKeyChecking=accept-new",
		"-o", "ConnectTimeout=5",
		"-o", "LogLevel=ERROR",
		"-o", "ControlPath="+c.control,
		"-p", strconv.Itoa(c.port),
		"-O", "exit",
		fmt.Sprintf("%s@%s", c.user, c.address),
	)

	_ = cmd.Run()

	_ = os.Remove(c.control)

	return nil
}

// Route returns the ssh command prefix: connection options, the identity file,
// the port, and the user@address target.
func (c *ConnectionSSH) Route() []string {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	credentials := make([]string, 0, len(c.options)+6)
	credentials = append(credentials, c.binary)
	credentials = append(credentials, c.options...)
	credentials = append(credentials, "-i", c.key, "-p", strconv.Itoa(c.port), fmt.Sprintf("%s@%s", c.user, c.address))

	return credentials
}

// PrepareRemote wraps every argument in single quotes so the remote shell
// passes it through as a single argument. Empty input yields nil.
func (c *ConnectionSSH) PrepareRemote(arguments []string) []string {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	if len(arguments) == 0 {
		return nil
	}

	remote := make([]string, len(arguments))

	for i, argument := range arguments {
		remote[i] = "'" + argument + "'"
	}

	return remote
}

// ClearSymbols escapes single quotes in value so it can be embedded inside a
// single-quoted remote argument. Unlike ConnectionDefault.ClearSymbols, it does
// not wrap value in quotes; PrepareRemote adds the outer quotes.
func (c *ConnectionSSH) ClearSymbols(value string) string {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	if strings.TrimSpace(value) == "" {
		return ""
	}

	cleared := strings.ReplaceAll(value, `'`, `'\''`)

	return cleared
}

// Delimit returns the separator that splits multi-valued UCI output after the
// remote shell has consumed its escaping.
func (c *ConnectionSSH) Delimit() string {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	return `'\'' '\''`
}
