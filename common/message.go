package message

//定义两个消息类型常量
const(
	LoginMesType             =     "LoginMes"
	LoginResMesType          =     "LoginResMes"
	//定义两个跟注册相关的类型常量
	RegisterMesType          =     "RegisterMes"
	RegisterResMesType       =  "RegisterResMes"
	NotifyUserStatusMesType  =   "NotifyUserStatusMes"
	SmsMesType				 =   "SmsMes"
	SmsSingleMesType				 =   "SmsSingleMes"
)
type Message struct{
	Type string  `json:"type"`
	Data string  `json:"data"`
}

//定义登录所需的数据类型
type LoginMes struct{
	UserId int         `json:"userId"`
	UserPwd string	   `json:"userPwd"`	
	UserName string    `json:"userName"`
}

type LoginResMes struct{
	Code int     `json:"code"`//返回状态码，500表示未注册，200表示登录成功
	//这里加入一个字段用来返回给客户端在线用户信息
	UsersId []int  `json:"usersId"`
	Error string   `json:"error"` //返回错误信息
}

//定义注册用户所需要的数据类型
type RegisterMes struct{
	User User
}
type RegisterResMes struct{
	Code int     `json:"code"`//返回状态码，501表示已有词id,502表示注册失败，200表示登录成功
	Error string   `json:"error"` //返回错误信息
}

//为了响应服务端对客户在线信息的实时推送创建一个信息类型
type NotifyUserStatusMes struct{
	UserId int  `json:"userId"`
	Status int  `json:"status"`
}

//定义一个群发消息的消息类型结构体
type SmsMes struct{
	User
	Content string	`json:"content"`
	ReceiveId int   `json:"receiveId"`
}


// func Readpkg(conn net.Conn) (mes Message , err error){
// 	//读取客户端发送的信息
// 	//首先读取发送的信息长度信息
// 	var buf []byte
// 	buf = make([]byte , 8896)
// 	//conn.Read在conn没有关闭的时候才会阻塞
// 	//如果客户端关闭了conn,就不会阻塞
// 	_ , err = conn.Read(buf[:4])
// 	if err != nil{
// 		fmt.Println("conn.Read(buf) err=" , err)
// 		return
// 	}
// 	//获取长度
// 	pkglen := binary.BigEndian.Uint32(buf[:4])
// 	//然后根据pkglen来读取信息

// 	n , err := conn.Read(buf[:pkglen])
// 	if n != int(pkglen) || err != nil{
// 		fmt.Println("Read(buf[:pkglen]) err=" ,err)
// 		return
// 	}
// 	err = json.Unmarshal(buf[:pkglen] , &mes)
// 	if err != nil{
// 		fmt.Println("Unmarshal err=" ,err)
// 	}
// 	return
	
// }

// func Writepkg(conn net.Conn , data []byte) (err error){
// 	//此时data就是我们最终要发送的信息
// 	//但是发送最害怕遇到丢包，首先先发送信息的长度
// 	//让服务器对接受到的实际信息长度与正确的长度进行比较，如果不相等，说明丢包
// 	//即发送失败
// 	var pkglen uint32
// 	pkglen = uint32(len(data))
// 	var bytes [4]byte
// 	//将长度信息转换为一个切片，即改变bytes
// 	binary.BigEndian.PutUint32(bytes[:4] , pkglen)
// 	_ , err = conn.Write(bytes[:])
// 	if err != nil{
// 		fmt.Println("Write(bytes[:]) err=" , err)
// 		return
// 	}
// 	//现在开始正式发送客户端的信息
// 	_, err = conn.Write(data)
// 	if err != nil{
// 		fmt.Println("Write(data) err=", err)
// 		return
// 	}
// 	return nil
// }