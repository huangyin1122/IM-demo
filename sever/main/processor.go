package main

import (
	"fmt"
	"io"
	"net"

	"github.com/huangyin1122/IM-demo.git/common"
	"github.com/huangyin1122/IM-demo.git/sever/process"
	"github.com/huangyin1122/IM-demo.git/utils"
)

type Processor struct {
	Conn net.Conn
}

// 定义一个函数对客户端发来的消息进行处理
func (this *Processor) process1() {
	defer this.Conn.Close()
	fmt.Println("正在接受信息")
	for {
		tf := &utils.Transfer{
			Conn: this.Conn,
		}
		mes, err := tf.Readpkg()
		//fmt.Println("mes = " , mes)
		fmt.Println()

		if err != nil {
			if err == io.EOF {
				fmt.Println("客户端退出，则服务端也正常退出")
				return
			} else {
				fmt.Println("readpkg err=", err)
				return
				//fmt.Println("逻辑错误")
			}
		}
		err = this.SeverProcessMes(&mes)
		if err != nil {
			return
		}

	}

}

// 定义一个函数来判断客户端发来的消息是什么类型
func (this *Processor) SeverProcessMes(mes *common.Message) (err error) {
	switch mes.Type {
	case common.LoginMesType:
		//调用登录系统处理函数
		up := &process.UserProcess{
			Conn: this.Conn,
		}
		err = up.SeverProcessLogin(mes)

	case common.RegisterMesType:
		//调用注册 系统处理函数
		up := &process.UserProcess{
			Conn: this.Conn,
		}
		err = up.SeverProcessRegister(mes)

	case common.SmsMesType:
		//调用群发信息处理函数，转给其他用户
		smsProcess := &process.SmsProcess{}
		smsProcess.SendGroupOther(mes)
	case common.SmsSingleMesType:
		smsProcess := &process.SmsProcess{}
		smsProcess.SendSingle(mes)

	case common.HistoryMesType: //查询历史消息的类型
		hp := &process.HistoryProcess{Conn: this.Conn}
		hp.QueryHistory(mes)

	default:
		fmt.Println("输入信息类型不存在，请重新输入")
	}
	return
}
