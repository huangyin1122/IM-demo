package process

import (
	"encoding/json"
	"fmt"

	message "github.com/huangyin1122/IM-demo.git/common"
	"github.com/huangyin1122/IM-demo.git/utils"
)

type SmsProcess struct {
	//暂时不需要字段
}

// 写出一个像服务器发送群发消息的方法
func (this *SmsProcess) SendGroupMes(content string, userId int) message.Result {
	var mes message.Message
	mes.Type = message.SmsMesType
	var smsMes message.SmsMes
	smsMes.Content = content
	smsMes.UserId = userId
	data, err := json.Marshal(smsMes)
	if err != nil {
		return message.Result{
			Code: message.ErrCodeUnknown,
			Msg:  err.Error(),
		}
	}
	mes.Data = string(data)

	data, err = json.Marshal(mes)
	if err != nil {
		return message.Result{
			Code: message.ErrCodeUnknown,
			Msg:  err.Error(),
		}
	}
	//创建传输结构体实例
	tf := &utils.Transfer{
		Conn: curUser.Conn,
	}
	err = tf.Writepkg(data)
	if err != nil {
		return message.Result{
			Code: message.ErrCodeUnknown,
			Msg:  err.Error(),
		}
	}

	return message.Result{
		Code: message.ErrCodeSuccess,
		Msg:  "群发消息成功",
	}
}

// 创建一个函数像服务器发送私发信息
func (this *SmsProcess) SendSingleMes(content string, UserId int, receiveId int) {
	var mes message.Message
	mes.Type = message.SmsSingleMesType
	var smsMes message.SmsMes
	smsMes.Content = content
	smsMes.UserId = UserId
	smsMes.ReceiveId = receiveId

	data, err := json.Marshal(smsMes)
	if err != nil {
		fmt.Println("data , err := json.Marshal(smsMes) err=", err)
		return
	}
	mes.Data = string(data)

	data, err = json.Marshal(mes)
	if err != nil {
		fmt.Println("data , err := json.Marshal(mes) err=", err)
		return
	}
	//创建传输结构体实例
	tf := &utils.Transfer{
		Conn: curUser.Conn,
	}
	err = tf.Writepkg(data)
	if err != nil {
		fmt.Println("err = tf.Writepkg(data) err =", err)
		return
	}

}
