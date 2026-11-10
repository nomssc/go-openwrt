package connection

import (
	"fmt"
	"strconv"
	"strings"
)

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

func (c *ConnectionSSH) Credentials() ([]string, error) {
	if c.user == "" || c.address == "" || c.port == 0 || c.key == "" || c.options == nil || c.binary == "" {
		return nil, ErrSSHForbidCredentials
	}

	credentials := make([]string, 0, len(c.options)+6)
	credentials = append(credentials, c.binary)
	credentials = append(credentials, c.options...)
	credentials = append(credentials, "-i", c.key, "-p", strconv.Itoa(c.port), fmt.Sprintf("%s@%s", c.user, c.address))

	return credentials, nil
}

func (c *ConnectionSSH) BuildRemote(arguments ...string) ([]string, error) {
	if len(arguments) == 0 {
		return nil, ErrConnectionForbidArguments
	}

	quoted := make([]string, len(arguments))

	for i, v := range arguments {
		quoted[i] = "'" + v + "'"
	}

	return quoted, nil
}

func (c *ConnectionSSH) Sanitize(value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		return "", ErrConnectionForbidArguments
	}

	value = strings.ReplaceAll(value, `'`, `'\''`)

	return value, nil
}

func (c *ConnectionSSH) Delimit() string {
	return `'\'' '\''`
}
