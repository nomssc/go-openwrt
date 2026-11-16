package initd

import (
	"github.com/nomssc/go-openwrt/tools/connection"
)

type ConnectionDefault struct {
	*connection.ConnectionDefault
}

func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{connection.NewConnectionDefault()}
}

type ConnectionSSH struct {
	*connection.ConnectionSSH
}

func NewConnectionSSH(user, address string, port int, key string) *ConnectionSSH {
	return &ConnectionSSH{connection.NewConnectionSSH(user, address, port, key)}
}
