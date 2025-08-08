package message

//定义错误码
const (
	ErrCodeSuccess      = 0
	ErrCodeUserNotFound = 1001
	ErrCodeInvalidPwd   = 1002
	ErrCodeConnFailed   = 2001
	ErrCodeUnknown      = 3000
)

type Result struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}
