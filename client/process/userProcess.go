package process
import(
	"fmt"
	"go_code/tcp-net/work02/common"
	"encoding/json"
	"net"
	"go_code/tcp-net/work02/utils"
	"go_code/tcp-net/work02/sever/process"
	"go_code/tcp-net/work02/client/model"
)

type UserProcess struct{
	//暂时没有需要的字段
}
//客户端维护一个全局map变量来维护在线用户信息
// var(
// 	onlineUsers map[int]*message.User
// )
// func init(){
// 	onlineUsers = make(map[int]*message.User , 20)
// }

//定义一个注册所用的函数
func (this *UserProcess)Register(userId int, userPwd string, userName string) (err error){
	//首先先连接到服务器
	conn ,err := net.Dial("tcp" , "208.67.222.222:8889") 
	if err != nil{
		fmt.Printf("Dial err=" , err)
	}
	//一定记得延时关闭
	defer conn.Close()
	tf := &utils.Transfer{
		Conn : conn,
	}
	//创建一个message结构体
	var mes message.Message
	mes.Type = message.RegisterMesType
	
	
	//定义一个未经处理的信息的结构体
	 var registerMes message.RegisterMes 
		registerMes.User.UserId = userId
		registerMes.User.UserPwd = userPwd
		registerMes.User.UserName = userName
	
	//进行序列化,此时得到的data数据格式为[]byte
	data , err := json.Marshal(registerMes)
	if err != nil{
		fmt.Println("json.Marshal err=" , err)
		return
	}
	mes.Data = string(data)
	//对整个message进行序列化，然后发送给服务器
	data , err = json.Marshal(mes)
	if err != nil{
		fmt.Println("json.Marshal(mes) err=" , err)
		return
	}
	//将信息发送给服务器

	err = tf.Writepkg(data)
	if err != nil{
		fmt.Println("tf.Writepkg(data) err=" ,err)
		return
	}
	//读取服务器返回的信息
	
	mes , err = tf.Readpkg()
	if err != nil{
		fmt.Println("message.Readpkg(conn) err=" ,err)
		return
	}

	var registerResMes message.RegisterResMes
	err = json.Unmarshal([]byte(mes.Data) , &registerResMes)
	if err != nil{
		fmt.Println("json.Unmarshal([]byte(mes.Data) , &registerResMes err=" ,err)
	}
	if registerResMes.Code != 200{
		fmt.Println(registerResMes.Error)
		//fmt.Println("注册失败------")
		return
	}else { //else if loginResMes.Code == 200
		fmt.Println("注册成功，请重新登录！！！！！！！")
	}
	return
}
//这是一个登录所用的函数
func (this *UserProcess)Login(userId int, userPwd string) (err error){

	//首先先连接到服务器
	conn ,err := net.Dial("tcp" , "111.42.148.3:8889")
	if err != nil{
		fmt.Printf("Dial err=" , err)
	}
	//一定记得延时关闭
	defer conn.Close()
	tf := &utils.Transfer{
		Conn : conn,
	}

	//创建一个message结构体
	var mes message.Message
	mes.Type = message.LoginMesType
	
	//定义一个未经处理的信息的结构体
	 var loginMes message.LoginMes
		loginMes.UserId = userId
		loginMes.UserPwd = userPwd
	
	//进行序列化,此时得到的data数据格式为[]byte
	data , err := json.Marshal(loginMes)
	if err != nil{
		fmt.Println("json.Marshal err=" , err)
		return
	}
	mes.Data = string(data)

	//对整个message进行序列化，然后发送给服务器
	data , err = json.Marshal(mes)
	if err != nil{
		fmt.Println("json.Marshal(mes) err=" , err)
		return
	}
	//此时data就是我们最终要发送的信息
	//但是发送最害怕遇到丢包，首先先发送信息的长度
	//让服务器对接受到的实际信息长度与正确的长度进行比较，如果不相等，说明丢包
	//即发送失败
	tf.Writepkg(data)
	// var pkglen uint32
	// pkglen = uint32(len(data))
	// var bytes [4]byte
	// //将长度信息转换为一个切片，即改变bytes
	// binary.BigEndian.PutUint32(bytes[:4] , pkglen)
	// _ , err = conn.Write(bytes[:])
	// if err != nil{
	// 	fmt.Println("Write(data) err=" , err)
	// 	return
	// }
	
	// //现在开始正式发送客户端的信息
	// _, err = conn.Write(data)
	// if err != nil{
	// 	fmt.Println("Write(data) err=", err)
	// 	return
	// }


	//现在接受服务器返回的信息
	// tf := &utils.Transfer{
	// 	Conn : conn,
	// }
	mes , err = tf.Readpkg()
	if err != nil{
		fmt.Println("message.Readpkg(conn) err=" ,err)
	}
	var loginResMes message.LoginResMes
	err = json.Unmarshal([]byte(mes.Data) , &loginResMes)
	if err != nil{
		fmt.Println("json.Unmarshal([]byte(mes.Data) , &loginResMes err=" ,err)
	}
	if loginResMes.Code != 200{
		fmt.Println(loginResMes.Error)
		return
	}else { //else if loginResMes.Code == 200
		//这里加入登录成功后显示的列表
		//这里起一个协程，保持和服务器段的通讯，
		//如果服务器有消息发来，不断读取
		
		//这里对 CurUser进行初始化，一直维持着客户端与服务器的连接
		curUser = &model.CurUser{
			Conn : conn,
		}
		curUser.UserId = userId

		//这里登录成功显示在线用户列表
		fmt.Println("在线用户id列表如下：")
		for _ , v := range loginResMes.UsersId{
			if v == userId{
				continue
			}
			fmt.Printf("用户名: %d\n" , v)
		}
		fmt.Printf("\n\n")
		//这里创建一个map,用来在客户端存储在线用户信息
		// onlineUsers := make(map[int]*message.User , 20) 
		for _ , v := range loginResMes.UsersId{
			if v == userId{
				continue
			}
			//
			//
			//注意空指针需要在分配地址后才可赋值，不可直接赋值如：
			//onlineUsers[v].UserId = v
			//onlineUsers[v].UserStatus = process.UserOnline 就会报错因为此时指针为nil
			//
			//
			onlineUsers[v] = &message.User{
				UserId : v,
            	UserStatus : process.UserOnline,
			}
		}


		go SeverUserProce(conn)

		for{
			ShowMenu()
		}
	}
	return
}

