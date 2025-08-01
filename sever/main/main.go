package main
import(
	"fmt"
	"net"	
	"go_code/tcp-net/work02/sever/model"
)

//这里编写一个函数完成对UserDao的初始化任务
func initUserDao(){
	//这里的clientPool是在redis.go中定义的全局变量
	model.MyUserDao = model.NewUserDao(clientPool)
}

func main(){
	//服务器启动时就对clientPool初始化
	//即对与redis数据库的连接初始化
	initClientPool()
	//对MyUserDao的初始化
	initUserDao()
	//提示信息
	fmt.Println("服务器在端口8889监听。。。。。。")
	listen , err := net.Listen("tcp" , "0.0.0.0:8889")
	if err != nil{
		fmt.Println("net.Listen err=" , err)
		return
	}
	defer listen.Close()
	//一旦监听成功，就等待客户端来进行连接
	for{
		fmt.Println("等待客户端来连接服务器。。。。。")
		processor := &Processor{}
		processor.Conn ,err = listen.Accept()
		if err != nil{
			fmt.Println("Accept() err=" ,err)
		}
		fmt.Println("成功连接客户端")

		//一旦连接成功，启用一个协程对客户端信息进行处理
		go processor.process1()	

	}
}