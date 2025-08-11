package model

import (
	"net"

	"github.com/huangyin1122/IM-demo.git/common"
)

type CurUser struct {
	common.User
	Conn net.Conn
}
