package process
import(
	"fmt"
	"go_code/tcp-net/work02/common"
	"go_code/tcp-net/work02/sever/process"
	"encoding/json"
	"go_code/tcp-net/work02/client/model"
)

//客户端维护一个全局map变量来维护在线用户信息
var(
	onlineUsers map[int]*message.User = make(map[int]*message.User , 20)
	curUser *model.CurUser
)

//写一个收到信息为在新用户信息类型时的处理函数
func UpdateOnline(mes message.Message){
	var notifyUserStatusMes message.NotifyUserStatusMes
	err := json.Unmarshal([]byte(mes.Data) , &notifyUserStatusMes)
	if err != nil{
		fmt.Println("Unmarshal([]byte(mes.Data) , notifyUserStatusMes) err =" ,err)
		return
	}
	if notifyUserStatusMes.Status == process.UserOnline{
		user := &message.User{
			UserId : notifyUserStatusMes.UserId,
			UserStatus : notifyUserStatusMes.Status,
		} 
		onlineUsers[notifyUserStatusMes.UserId] = user
		// //打印新的在线列表
		// fmt.Println("在线用户列表为：")
		// for id , _ := range onlineUsers{
		// 	fmt.Printf("用户名：%d\n" , id)
		// }
	}
	
}

//创建一个打印现在在线列表函数
func OutputOnline(){
	// 打印新的在线列表
		fmt.Println("在线用户列表为：")
		for id , _ := range onlineUsers{
			fmt.Printf("用户名：%d\n" , id)
		}
}

//创建一个函数显示收到的群发信息
func OutGroupSendNews(mes message.Message){
	var smsMes message.SmsMes
	err := json.Unmarshal([]byte(mes.Data) , &smsMes)
	if err != nil{
		fmt.Println("json.Unmarshal(mes.Data , &smsMes) err=",err)
		return
	}
	content := fmt.Sprintf("用户: %d\t发送了信息: %s" , smsMes.UserId , smsMes.Content)
	fmt.Println(content)
	
}
