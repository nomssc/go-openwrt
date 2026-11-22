package connection

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type ConnectionDefault struct{}

func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{}
}

func (c *ConnectionDefault) CloseContext(ctx context.Context) error {
	return nil
}

func (c *ConnectionDefault) Route() []string {
	return []string{}
}

func (c *ConnectionDefault) PrepareRemote(arguments []string) []string {
	if len(arguments) == 0 {
		return nil
	}

	return arguments
}

func (c *ConnectionDefault) ClearSymbols(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}

	var cleared string

	cleared = strings.ReplaceAll(value, `'`, `'\''`)
	cleared = "'" + cleared + "'"

	return cleared
}

func (c *ConnectionDefault) Delimit() string {
	return "' '"
}

type ConnectionSSH struct {
	user    string
	address string
	port    int
	key     string
	options []string
	control string

	binary string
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

		binary: "ssh",
	}
}

func (c *ConnectionSSH) CloseContext(ctx context.Context) error {
	if c.control == "" {
		return nil
	}

	_ = os.Remove(c.control)

	cmd := exec.CommandContext(
		ctx,
		c.binary,
		append(
			[]string{
				"-o", "BatchMode=yes",
				"-o", "IdentitiesOnly=yes",
				"-o", "StrictHostKeyChecking=accept-new",
				"-o", "ConnectTimeout=5",
				"-o", "LogLevel=ERROR",
				"-o", "ControlPath=" + c.control,
				"-O", "stop",
				fmt.Sprintf("%s@%s", c.user, c.address),
			},
			"-p", strconv.Itoa(c.port),
		)...,
	)

	_ = cmd.Run()

	return nil
}

func (c *ConnectionSSH) Route() []string {
	if strings.TrimSpace(c.user) == "" || strings.TrimSpace(c.address) == "" || c.port <= 0 || strings.TrimSpace(c.key) == "" {
		return nil
	}

	credentials := make([]string, 0, len(c.options)+6)
	credentials = append(credentials, c.binary)
	credentials = append(credentials, c.options...)
	credentials = append(credentials, "-i", c.key, "-p", strconv.Itoa(c.port), fmt.Sprintf("%s@%s", c.user, c.address))

	return credentials
}

func (c *ConnectionSSH) PrepareRemote(arguments []string) []string {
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
	if strings.TrimSpace(value) == "" {
		return ""
	}

	cleared := strings.ReplaceAll(value, `'`, `'\''`)

	return cleared
}

func (c *ConnectionSSH) Delimit() string {
	return `'\'' '\''`
}
