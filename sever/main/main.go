package main

import (
	"fmt"
	"go_code/tcp-net/work02/sever/model"
	"net"
	"sync"
)

// 这里编写一个函数完成对UserDao的初始化任务
func initUserDao() {
	//这里的clientPool是在redis.go中定义的全局变量
	model.MyUserDao = model.NewUserDao(clientPool)
}

const workerCount = 100                 //固定worker数量
var jobChan = make(chan net.Conn, 1000) //一个存放连接的管道，缓冲区大小为1000

func main() {
	//服务器启动时就对clientPool初始化
	//即对与redis数据库的连接初始化
	initClientPool()
	//对MyUserDao的初始化
	initUserDao()
	//提示信息
	fmt.Println("服务器在端口8889监听。。。。。。")

	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for conn := range jobChan {
				processor := &Processor{Conn: conn}
				processor.process1() //对连接的客户端信息进行处理
			}
		}()
	}

	//监听窗口，将连接放入任务队列
	listen, err := net.Listen("tcp", "0.0.0.0:8889")
	if err != nil {
		fmt.Println("net.Listen err=", err)
		return
	}
	defer listen.Close()
	for {
		fmt.Println("等待客户端来连接服务器。。。。。")
		conn, err := listen.Accept()
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println("成功连接客户端")
		jobChan <- conn //将连接放入管道，交给worker处理
	}
}
