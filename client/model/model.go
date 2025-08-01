package model
import(
	"net"
	"go_code/tcp-net/work02/common"
)

type CurUser struct{
	message.User
	Conn net.Conn
}