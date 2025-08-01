package process
import(
	"fmt"
	"net"
	"go_code/tcp-net/work02/utils"
	"go_code/tcp-net/work02/common"
	"go_code/tcp-net/work02/sever/model"
	"encoding/json"
	
)

type UserProcess struct{
	Conn net.Conn
	//增加一个字段表示是属于哪个用户的连接
	UserId int
}

//编写一个通知其他在线用户，我已经上线
func (this *UserProcess) NotifyOnlineOthers(userId int){
	for id , up := range userMgr.onlineUsers{
		if id == userId{
			continue
		}
		up.NotifyOnlineme(userId)
	}
}

func (this *UserProcess) NotifyOnlineme(userId int){
	var mes message.Message
	mes.Type = message.NotifyUserStatusMesType

	var notifyUserStatusMes message.NotifyUserStatusMes
	notifyUserStatusMes.UserId = userId
	notifyUserStatusMes.Status = UserOnline

	//进行序列化
	data , err := json.Marshal(notifyUserStatusMes)
	if err != nil{
		fmt.Println("json.Marshal(notifyUserStatusMes) err = " ,err)
		return
	}
	mes.Data = string(data)

	data , err = json.Marshal(mes)
	if err != nil{
		fmt.Println("json.Marshal(mes) err = " ,err)
		return
	}
	tf := &utils.Transfer{
		Conn : this.Conn,
	}
	//向客户端发送实时在线信息
	err = tf.Writepkg(data)
	if err != nil{
		fmt.Println("tf.Writepkg(data) err = " ,err)
		return
	}

}




//定义一个函数来进行注册信息处理
func (this *UserProcess)SeverProcessRegister(mes *message.Message) (err error){
	var registerMes message.RegisterMes
	//将mes.Data反序列化获得登录的用户id和pwd所在结构体
	err = json.Unmarshal([]byte(mes.Data) , &registerMes)
	if err != nil{
		fmt.Println("json.Unmarshal([]byte(mes.Data) , &registerMes) err=" , err)
		return
	}
	//随后根据下面的判断结果，将相关信息发送回客户端
	var resMes message.Message
	resMes.Type = message.RegisterResMesType
	var registerResMes message.RegisterResMes
	//随后利用数据库
	err = model.MyUserDao.Register(&registerMes.User)
	if err != nil{
		if err == model.ERROR_USER_EXISTS{
			registerResMes.Code = 501
			registerResMes.Error = model.ERROR_USER_EXISTS.Error()
			
		}else{
			registerResMes.Code = 502
			registerResMes.Error = "注册发生未知错误"
			
		}
	}else{
		registerResMes.Code = 200
	}
	
	//随后将要返回的消息进行序列化发送
	data , err := json.Marshal(registerResMes)
	if err != nil{
		fmt.Println("json.Marshal(registerResMes) err=" ,err)
		return
	}
	resMes.Data = string(data)
	data , err = json.Marshal(resMes)
	if err != nil{
		fmt.Println("json.Marshal(resMes) err=" , err)
		return
	}
	//随后将data进行发送
	//将发送环节封装成一个函数，放在message.go公用文件中
	tf := &utils.Transfer{
		Conn : this.Conn,
	}
	err = tf.Writepkg(data)
	return
}


//再定义一个函数来进行登录信息处理
func (this *UserProcess)SeverProcessLogin(mes *message.Message) (err error){
	var loginMes message.LoginMes
	//将mes.Data反序列化获得登录的用户id和pwd所在结构体
	err = json.Unmarshal([]byte(mes.Data) , &loginMes)
	if err != nil{
		fmt.Println("json.Unmarshal([]byte(mes.Data) , &loginMes) err=" , err)
		return
	}
	//随后根据下面的判断结果，将相关信息发送回客户端
	var resMes message.Message
	resMes.Type = message.LoginResMesType
	var loginResMes message.LoginResMes
	////随后利用数据库
	
	//现在利用redis数据库去验证
	user ,err := model.MyUserDao.Login(loginMes.UserId, loginMes.UserPwd)
	if err != nil{
		if err == model.ERROR_USER_NOEXISTS{
			loginResMes.Code = 500
			//err.Error()是将err的错误信息转换为字符串并返回
			loginResMes.Error = err.Error()
		}else if err == model.ERROR_USER_PWD{
			loginResMes.Code = 400
			loginResMes.Error = err.Error()
		}else {
			loginResMes.Code = 505
			loginResMes.Error = "未知错误,程序错误"
		}	
	}else{
		loginResMes.Code = 200
		//这里用户登录成功，将用户加入在线列表中
		//并将登录成功的UserId赋值给this的UserId字段
		this.UserId = loginMes.UserId
		userMgr.AddOnlineUsers(this)
		//这里再将在线用户信息加入返回给客户端的信息结构体中
		for id , _ := range userMgr.onlineUsers{
			loginResMes.UsersId = append(loginResMes.UsersId , id)
		}
		//通知其他用户，我上线了
		this.NotifyOnlineOthers(loginMes.UserId)

		
		fmt.Println(user,"登录成功！！！！")
	}
	
	// if loginMes.UserId == 123 && loginMes.UserPwd == "abc"{
	// 	loginResMes.Code = 200
		
	// }else{
	// 	loginResMes.Code = 500
	// 	loginResMes.Error = "用户未注册,请注册后在登陆"
	// }
	//随后将要返回的消息进行序列化发送
	data , err := json.Marshal(loginResMes)
	if err != nil{
		fmt.Println("json.Marshal(loginResMes) err=" ,err)
		return
	}
	resMes.Data = string(data)
	data , err = json.Marshal(resMes)
	if err != nil{
		fmt.Println("json.Marshal(resMes) err=" , err)
		return
	}
	//随后将data进行发送
	//将发送环节封装成一个函数，放在message.go公用文件中
	tf := &utils.Transfer{
		Conn : this.Conn,
	}
	err = tf.Writepkg(data)
	return
}
