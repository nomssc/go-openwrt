//                                   __   _
//  ____ ___   ___   ___  ___  ____ / /_ (_)___   ___
// / __// _ \ / _ \ / _ \/ -_)/ __// __// // _ \ / _ \
// \__/ \___//_//_//_//_/\__/ \__/ \__//_/ \___//_//_/
//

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

var ErrNotInitialized = errors.New("connection: not initialized")

type ConnectionDefault struct {
	authentic bool
}

func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{
		authentic: true,
	}
}

func (c *ConnectionDefault) Close() error {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	return nil
}

func (c *ConnectionDefault) Route() []string {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	return []string{}
}

func (c *ConnectionDefault) PrepareRemote(arguments []string) []string {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	return arguments
}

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

func (c *ConnectionDefault) Delimit() string {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	return "' '"
}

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

func (c *ConnectionSSH) Delimit() string {
	if !c.authentic {
		panic(ErrNotInitialized)
	}

	return `'\'' '\''`
}
