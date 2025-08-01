package model
import(
	"errors"
)

//根据用户信息自定义一些错误
var(
	ERROR_USER_NOEXISTS = errors.New("该用户不存在")
	ERROR_USER_EXISTS = errors.New("用户已经存在")
	ERROR_USER_PWD = errors.New("密码错误")
)