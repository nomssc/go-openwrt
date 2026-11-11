package connection

import "errors"

var (
	ErrForbidArguments = errors.New("connection: forbid arguments")
)

var (
	ErrSSHForbidCredentials = errors.New("ssh: forbid credentials")
)
