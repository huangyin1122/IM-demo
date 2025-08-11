package process

import (
	"encoding/json"
	_ "encoding/json"
	"fmt"
	"net"
	"os"

	"github.com/huangyin1122/IM-demo.git/common"
	"github.com/huangyin1122/IM-demo.git/utils"
)

func ShowMenu() {
	fmt.Println("------------恭喜xxx登录成功------------")
	fmt.Println("------------1.显示用户在线列表------------")
	fmt.Println("------------2.发送信息------------")
	fmt.Println("------------3.查询历史信息------------")
	fmt.Println("------------4.退出系统------------")
	fmt.Println("请选择1-4")
	var key int
	fmt.Scanln(&key)
	fmt.Println()
	fmt.Println()
	fmt.Println()

	switch key {
	case 1:
		OutputOnline()
	case 2:
		fmt.Println("请输入要发送的消息：")
		var content string
		fmt.Scanln(&content)
		smsProcess := &SmsProcess{}
		fmt.Println("请选择是群发消息还是私法，群发请选1，私法请选择2")
		var choice int
		for {
			fmt.Scanln(&choice)
			if choice == 1 {
				smsProcess.SendGroupMes(content, curUser.UserId)
				break
			} else if choice == 2 {
				fmt.Println("请输入消息接收人的id号：")
				var receiveId int
				fmt.Scanln(&receiveId)
				smsProcess.SendSingleMes(content, curUser.UserId, receiveId)
				break
			} else {
				fmt.Println("选择错误，请重新选择")
			}
		}

	case 3:
		QueryHistory()
	case 4:
		fmt.Println("你选择了退出系统")
		os.Exit(0)
	}
}

func SeverUserProce(Conn net.Conn) {
	//创建一个transfer实例，不断读取服务器发来的信息
	tf := &utils.Transfer{
		Conn: Conn,
	}

	for {
		fmt.Println("客户端正在等待服务端发送信息")
		mes, err := tf.Readpkg()
		if err != nil {
			fmt.Println("tf.Readpkg() err=", err)
		}

		switch mes.Type {
		//如果读取到的信息为在新用户信息类型
		case common.NotifyUserStatusMesType:
			UpdateOnline(mes)
			OutputOnline()

		case common.SmsMesType:
			//调用一个函数将群发信息显示出来
			OutGroupSendNews(mes)
		case common.SmsSingleMesType:
			OutGroupSendNews(mes)
		case common.HistoryResMesType: //处理返回来的历史信息
			ShowHistoryMes(mes)
		default:
			fmt.Println("读取到信息类型暂时处理不了！")
		}
		// fmt.Println("mes=" , mes)
		//读取到新增在线用户信息
	}
}

// // 客户端查询历史消息的实现
func QueryHistory() {
	var targetId, msgType, pageSize, pageNumber int
	fmt.Println("请输入查询类型(1=私聊,2=群聊):")
	fmt.Scanln(&msgType)
	if msgType == 1 {
		fmt.Println("请输入对方用户ID:")
		fmt.Scanln(&targetId)
	}
	fmt.Println("请输入要查询消息的页码:")
	fmt.Scanln(&pageNumber)
	fmt.Println("请输入每页消息条数:")
	fmt.Scanln(&pageSize)

	// 构建查询请求并发送给服务端
	req := common.HistoryReqMes{
		UserId:     curUser.UserId,
		TargetId:   targetId,
		MsgType:    msgType,
		PageSize:   pageSize,
		PageNumber: pageNumber,
	}

	data, _ := json.Marshal(req)
	var message common.Message
	message.Type = common.HistoryMesType
	message.Data = string(data)
	data, _ = json.Marshal(message)

	tf := &utils.Transfer{Conn: curUser.Conn}
	tf.Writepkg(data)

	// 接收并显示服务端返回的历史消息（需在SeverUserProce中处理响应）
}

func ShowHistoryMes(mes common.Message) {
	var historyRes common.HistoryResMes
	err := json.Unmarshal([]byte(mes.Data), &historyRes)
	if err != nil {
		fmt.Println("解析历史消息失败：", err)
		return
	}
	if historyRes.Code != 200 {
		fmt.Println("查询失败：", historyRes.Message)
		return
	}
	fmt.Println("-----------------历史消息-----------------")

	if len(historyRes.Data) == 0 {
		fmt.Println("暂无历史消息")
	} else {
		for i, msg := range historyRes.Data {
			sender := msg.SenderId
			receiver := msg.ReceiverId
			time := msg.SendTime
			content := msg.Content

			if msg.MsgType == 1 { // 私聊
				if sender == curUser.UserId {
					fmt.Printf("%d. 我 -> %d [%s]: %s\n", i+1, receiver, time, content)
				} else {
					fmt.Printf("%d. %d -> 我 [%s]: %s\n", i+1, sender, time, content)
				}
			} else { // 群聊
				fmt.Printf("%d. %d [群聊] [%s]: %s\n", i+1, sender, time, content)
			}
		}
	}
	fmt.Println("-----------------------------------------")
}
