package connection

import "errors"

var (
	ErrConnectionForbidArguments = errors.New("connection: forbid arguments")
)

var (
	ErrSSHForbidCredentials = errors.New("ssh: forbid credentials")
)
