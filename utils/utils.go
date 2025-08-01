package utils
import(
	"fmt"
	"net"
	"encoding/json"
	"encoding/binary"
	"go_code/tcp-net/work02/common"

)

type Transfer struct{
	Conn net.Conn
	Buf [8096]byte
}

func (this *Transfer)Readpkg() (mes message.Message , err error){
	//读取客户端发送的信息
	//首先读取发送的信息长度信息
	// var buf []byte
	// buf = make([]byte , 8896)
	//conn.Read在conn没有关闭的时候才会阻塞
	//如果客户端关闭了conn,就不会阻塞
	_ , err = this.Conn.Read(this.Buf[:4])
	if err != nil{
		fmt.Println("this.Conn.Read(this.Buf[:4]) err=" , err)
		return
	}
	//获取长度
	pkglen := binary.BigEndian.Uint32(this.Buf[:4])
	//然后根据pkglen来读取信息

	n , err := this.Conn.Read(this.Buf[:pkglen])
	if n != int(pkglen) || err != nil{
		fmt.Println("this.Conn.Read(this.Buf[:pkglen]) err=" ,err)
		return
	}

	//
	err = json.Unmarshal(this.Buf[:pkglen] , &mes)
	if err != nil{
		fmt.Println("Unmarshal err=" ,err)
	}
	return
	
}

func (this *Transfer)Writepkg(data []byte) (err error){
	//此时data就是我们最终要发送的信息
	//但是发送最害怕遇到丢包，首先先发送信息的长度
	//让服务器对接受到的实际信息长度与正确的长度进行比较，如果不相等，说明丢包
	//即发送失败
	var pkglen uint32
	pkglen = uint32(len(data))
	//var bytes [4]byte
	//将长度信息转换为一个切片，即改变bytes
	binary.BigEndian.PutUint32(this.Buf[:4] , pkglen)
	_ , err = this.Conn.Write(this.Buf[:4])
	if err != nil{
		fmt.Println("Write(this.Buf[:]) err=" , err)
		return
	}
	//现在开始正式发送客户端的信息
	_, err = this.Conn.Write(data)
	if err != nil{
		fmt.Println("this.Conn.Write(data) err=", err)
		return
	}
	return nil
}