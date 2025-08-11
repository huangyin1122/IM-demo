package process

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/huangyin1122/IM-demo.git/common"
	"github.com/huangyin1122/IM-demo.git/utils"
)

type SmsProcess struct {
}

func (this *SmsProcess) SendGroupOther(mes *common.Message) {
	//先反序列化获得发送信息的id
	var smsMes common.SmsMes
	err := json.Unmarshal([]byte(mes.Data), &smsMes)
	if err != nil {
		fmt.Println("json.Unmarshal(mes.Data , &smsMes) err=", err)
		return
	}
	//将mes序列化以便后来发送
	data, err := json.Marshal(mes)
	if err != nil {
		fmt.Println("json.Marshal(mes) err=", err)
		return
	}

	for id, up := range userMgr.onlineUsers { //遍历在线用户并发送信息
		//过滤掉自己
		if id == smsMes.UserId {
			continue
		}
		//创建发送信息结构体实例
		tf := &utils.Transfer{
			Conn: up.Conn,
		}
		err = tf.Writepkg(data)
		if err != nil {
			fmt.Println("tf.Writepkg(data) err=", err)
			return
		}
		// 新增：保存群聊消息到MySQL
		history := common.MessageHistory{
			SenderId:   smsMes.UserId,
			ReceiverId: 0, // 0 标识群聊
			Content:    smsMes.Content,
			MsgType:    2, // 2=群聊
			SendTime:   time.Now().Format("2006-01-02 15:04:05"),
		}
		if err := common.Db.Create(&history).Error; err != nil {
			fmt.Println("保存群聊消息到MySQL失败：", err)
		}
	}

}
func (this *SmsProcess) SendSingle(mes *common.Message) {
	//先反序列化获得发送信息的id
	var smsMes common.SmsMes
	err := json.Unmarshal([]byte(mes.Data), &smsMes)
	if err != nil {
		fmt.Println("json.Unmarshal(mes.Data , &smsMes) err=", err)
		return
	}
	//将mes序列化以便后来发送
	data, err := json.Marshal(mes)
	if err != nil {
		fmt.Println("json.Marshal(mes) err=", err)
		return
	}
	up := userMgr.onlineUsers[smsMes.ReceiveId]

	//创建发送信息结构体实例
	tf := &utils.Transfer{
		Conn: up.Conn,
	}
	err = tf.Writepkg(data)
	if err != nil {
		fmt.Println("tf.Writepkg(data) err=", err)
		return
	}

	//历史消息持久化
	//保存消息到MySQL
	history := common.MessageHistory{
		SenderId:   smsMes.UserId,
		ReceiverId: smsMes.ReceiveId,
		Content:    smsMes.Content,
		MsgType:    1, // 1=私聊
		SendTime:   time.Now().Format("2006-01-02 15:04:05"),
	}
	// 使用全局db插入
	if err := common.Db.Create(&history).Error; err != nil {
		fmt.Println("保存私聊消息到MySQL失败：", err)
	}

}
