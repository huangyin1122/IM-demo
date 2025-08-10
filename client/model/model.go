package model

import (
	"net"

	message "github.com/huangyin1122/IM-demo.git/common"
)

type CurUser struct {
	message.User
	Conn net.Conn
}
