package process
import(
	"fmt"
	"encoding/json"
	"go_code/tcp-net/work02/utils"
	"go_code/tcp-net/work02/common"
	
)

type SmsProcess struct{

}

func (this *SmsProcess) SendGroupOther(mes *message.Message){
	//先反序列化获得发送信息的id
	var smsMes message.SmsMes
	err := json.Unmarshal([]byte(mes.Data) , &smsMes)
	if err != nil{
		fmt.Println("json.Unmarshal(mes.Data , &smsMes) err=",err)
		return
	}
	//将mes序列化以便后来发送
	data , err := json.Marshal(mes)
	if err != nil{
		fmt.Println("json.Marshal(mes) err=" ,err)
		return
	}

	for id , up := range userMgr.onlineUsers{//遍历在线用户并发送信息
		//过滤掉自己
		if id == smsMes.UserId{
			continue
		}
		//创建发送信息结构体实例
		tf := &utils.Transfer{
			Conn : up.Conn ,
		}
		err = tf.Writepkg(data)
		if err != nil{
			fmt.Println("tf.Writepkg(data) err=" ,err)
			return
		}

	}
	
}
func (this *SmsProcess) SendSingle(mes *message.Message){
	//先反序列化获得发送信息的id
	var smsMes message.SmsMes
	err := json.Unmarshal([]byte(mes.Data) , &smsMes)
	if err != nil{
		fmt.Println("json.Unmarshal(mes.Data , &smsMes) err=",err)
		return
	}
	//将mes序列化以便后来发送
	data , err := json.Marshal(mes)
	if err != nil{
		fmt.Println("json.Marshal(mes) err=" ,err)
		return
	}
	up := userMgr.onlineUsers[smsMes.ReceiveId]
	
			//创建发送信息结构体实例
		tf := &utils.Transfer{
			Conn : up.Conn ,
		}
		err = tf.Writepkg(data)
		if err != nil{
			fmt.Println("tf.Writepkg(data) err=" ,err)
			return
		}
			
}