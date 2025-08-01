package message
import(

)
type User struct{
	//为了序列化和反序列化成功
	//用户信息的json字符串的key和结构体字段对应的tag名字保持一致
	UserId int  `json:userId`
	UserPwd string   `json:userPwd`
	UserName string   `json:userName`
	UserStatus int    `json:userStatus`
}