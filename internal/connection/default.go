package connection

import "strings"

type ConnectionDefault struct{}

func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{}
}

func (c *ConnectionDefault) Credentials() ([]string, error) {
	return []string{}, nil
}

func (c *ConnectionDefault) BuildRemote(arguments ...string) ([]string, error) {
	if len(arguments) == 0 {
		return nil, ErrConnectionForbidArguments
	}

	return arguments, nil
}

func (c *ConnectionDefault) Sanitize(value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		return "", ErrConnectionForbidArguments
	}

	value = strings.ReplaceAll(value, `'`, `'\''`)
	value = "'" + value + "'"

	return value, nil
}

func (c *ConnectionDefault) Delimit() string {
	return "' '"
}
