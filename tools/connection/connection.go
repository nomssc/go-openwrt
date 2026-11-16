package connection

import (
	"fmt"
	"strconv"
	"strings"
)

type Connector interface {
	Route() []string
	PrepareRemote(arguments []string) []string
	ClearSymbols(value string) string
	Delimit() string
}

type ConnectionDefault struct{}

func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{}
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

	binary string
}

func NewConnectionSSH(user, address string, port int, key string) *ConnectionSSH {
	return &ConnectionSSH{
		user:    user,
		address: address,
		port:    port,
		key:     key,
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
			"-T",
		},

		binary: "ssh",
	}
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
