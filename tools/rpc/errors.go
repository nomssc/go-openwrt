package rpc

import "errors"

var (
	ErrInvalidArgument = errors.New("invalid argument")
	ErrEmptyCommand    = errors.New("no command")
)
