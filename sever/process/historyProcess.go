package process

import (
	"encoding/json"
	"net"

	"github.com/huangyin1122/IM-demo.git/common"
	"github.com/huangyin1122/IM-demo.git/utils"
)

// HistoryProcess 历史消息处理器（类似SmsProcess）
type HistoryProcess struct {
	Conn net.Conn // 客户端连接
}

// 处理客户端的历史消息查询请求
func (this *HistoryProcess) QueryHistory(mes *common.Message) {
	var req common.HistoryReqMes
	json.Unmarshal([]byte(mes.Data), &req)

	// 构建查询条件
	var histories []common.MessageHistory
	db := common.Db.Model(&common.MessageHistory{})

	if req.MsgType == 1 { // 私聊：查询双方的消息
		//查询a发给b的消息 以及 b发给a的消息
		db = db.Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)",
			req.UserId, req.TargetId, req.TargetId, req.UserId)
	} else if req.MsgType == 2 { // 群聊：查询群聊消息（receiver_id=0）
		db = db.Where("receiver_id = 0")
	}

	// 分页查询
	offset := (req.PageNumber - 1) * req.PageSize
	db.Order("send_time DESC").Limit(req.PageSize).Offset(offset).Find(&histories)

	// 构建响应
	res := common.HistoryResMes{
		Code:    200, //200说明查询成功
		Message: "查询成功",
		Data:    histories,
	}
	resData, _ := json.Marshal(res)

	// 发送响应给客户端
	var resMes common.Message
	resMes.Type = "HistoryResMesType"
	resMes.Data = string(resData)
	data, _ := json.Marshal(resMes)
	tf := &utils.Transfer{Conn: this.Conn}
	tf.Writepkg(data)
}
