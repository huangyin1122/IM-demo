package process

import (
	"encoding/json"
	"fmt"

	"github.com/huangyin1122/IM-demo.git/common"
	"github.com/huangyin1122/IM-demo.git/utils"
)

type SmsProcess struct {
	//暂时不需要字段
}

// 写出一个像服务器发送群发消息的方法
func (this *SmsProcess) SendGroupMes(content string, userId int) common.Result {
	var mes common.Message
	mes.Type = common.SmsMesType
	var smsMes common.SmsMes
	smsMes.Content = content
	smsMes.UserId = userId
	data, err := json.Marshal(smsMes)
	if err != nil {
		return common.Result{
			Code: common.ErrCodeUnknown,
			Msg:  err.Error(),
		}
	}
	mes.Data = string(data)

	data, err = json.Marshal(mes)
	if err != nil {
		return common.Result{
			Code: common.ErrCodeUnknown,
			Msg:  err.Error(),
		}
	}
	//创建传输结构体实例
	tf := &utils.Transfer{
		Conn: curUser.Conn,
	}
	err = tf.Writepkg(data)
	if err != nil {
		return common.Result{
			Code: common.ErrCodeUnknown,
			Msg:  err.Error(),
		}
	}

	return common.Result{
		Code: common.ErrCodeSuccess,
		Msg:  "群发消息成功",
	}
}

// 创建一个函数像服务器发送私发信息
func (this *SmsProcess) SendSingleMes(content string, UserId int, receiveId int) {
	var mes common.Message
	mes.Type = common.SmsSingleMesType
	var smsMes common.SmsMes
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
