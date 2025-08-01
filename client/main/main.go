package main
import(
	"fmt"
	"go_code/tcp-net/work02/client/process"
)

var userId int
var userPwd string
var userName string

func main(){
	//接受用户的选择项
	var key int
	//判断是否还需要循环展示菜单
	var loop bool = true

	for loop{
		fmt.Println("--------------欢迎登陆多人聊天系统--------------")
		fmt.Println("\t\t\t 1.登录聊天室")
		fmt.Println("\t\t\t 2.注册用户")
		fmt.Println("\t\t\t 3.退出系统")
		fmt.Println("\t\t\t 请选择1-3")

		fmt.Scanf("%d\n",&key)

		switch key{
			case 1:
				fmt.Println("登录聊天室")
				var up *process.UserProcess
				fmt.Println("请输入用户的id号：")
				// \n的作用是使scanf把读取值之后的换行符从缓存中清理掉
				// 可以直接用scanln（）就不需要再加\n
				fmt.Scanln(&userId)
				fmt.Println("请输入用户的密码：")
				fmt.Scanf("%s\n" , &userPwd)
				up.Login(userId,userPwd)
				
			case 2:
				fmt.Println("注册用户")
				var up *process.UserProcess
				fmt.Println("请输入注册的id号：")
				fmt.Scanln(&userId)
				fmt.Println("请输入注册的密码：")
				fmt.Scanln(&userPwd)
				fmt.Println("请输入注册的用户名：")
				fmt.Scanln(&userName)
				up.Register(userId, userPwd, userName)

			case 3:
				fmt.Println("退出系统")
				loop = false
			default:
				fmt.Println("输入数字有误,请重新选择")
		}
	}	
}