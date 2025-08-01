package process
import(
	"fmt"
	"os"
	"net"
	"go_code/tcp-net/work02/utils"
	"go_code/tcp-net/work02/common"
	_"encoding/json"
	_"go_code/tcp-net/work02/sever/process"
)

func ShowMenu(){
	fmt.Println("------------恭喜xxx登录成功------------")
	fmt.Println("------------1.显示用户在线列表------------")
	fmt.Println("------------2.发送信息------------")
	fmt.Println("------------3.信息列表------------")
	fmt.Println("------------4.退出系统------------")
	fmt.Println("请选择1-4")
	var key int
	fmt.Scanln(&key)
	fmt.Println("\n\n\n")

	switch key{
	case 1:
		OutputOnline()
	case 2:
		fmt.Println("请输入要发送的消息：")
		var content string
		fmt.Scanln(&content)
		smsProcess := &SmsProcess{}
		fmt.Println("请选择是群发消息还是私法，群发请选1，私法请选择2")
		var choice int
		for{
			fmt.Scanln(&choice)
			if choice == 1{
				smsProcess.SendGroupMes(content , curUser.UserId)
				break
			}else if choice == 2{
				fmt.Println("请输入消息接收人的id号：")
				var receiveId int
				fmt.Scanln(&receiveId)
				smsProcess.SendSingleMes(content , curUser.UserId ,receiveId)
				break
			}else{
				fmt.Println("选择错误，请重新选择")
			}
		}
		
		
	case 3:
		fmt.Println("------------3.信息列表------------")
	case 4:
		fmt.Println("你选择了退出系统")
		os.Exit(0)
	}
}

func  SeverUserProce(Conn net.Conn){
	//创建一个transfer实例，不断读取服务器发来的信息
	tf := &utils.Transfer{
		Conn : Conn,
	}

	for{
		fmt.Println("客户端正在等待服务端发送信息")
		mes , err := tf.Readpkg()
		if err != nil{
			fmt.Println("tf.Readpkg() err=" , err)
		}

		switch mes.Type{
			//如果读取到的信息为在新用户信息类型
		 	case message.NotifyUserStatusMesType:
				UpdateOnline(mes)
				OutputOnline()

			case message.SmsMesType:
				//调用一个函数将群发信息显示出来
				OutGroupSendNews(mes)
			case message.SmsSingleMesType:
				OutGroupSendNews(mes)

			default:
				fmt.Println("读取到信息类型暂时处理不了！")
		}
		// fmt.Println("mes=" , mes)
		//读取到新增在线用户信息
	}
}



