package model

import(
	"fmt"
	"github.com/go-redis/redis/v8"  //引入redis包
	"encoding/json"
	"context"
	"go_code/tcp-net/work02/common"
)

var(
	MyUserDao *UserDao
)

type UserDao struct{
	clientPool *redis.Client
}

func NewUserDao(clientPool *redis.Client)(userDao *UserDao){
	userDao = &UserDao{
		clientPool : clientPool,
	}
	return
}

//1.根据用户id返回一个User实例
func (this *UserDao)getUserById(id int) (user *User, err error){
	//通过给定的id去查找这个用户
	ctx := context.Background()
	res, err := this.clientPool.Do(ctx, "HGet" , "users" , id).Result()
	//fmt.Println("this.clientPool.Do().Result() err=" , err)
	//
	//
	//
	//
	//类型断言的问题（）
	//fmt.Printf("res的类型为%T\n\n",res)
	if err != nil{
		if err == redis.Nil{ //表示在哈希表中没有找到这个id
			err = ERROR_USER_NOEXISTS
		}
		return
	}
	
	//
	//
	//
	//类型断言的问题（）
	//
//
//
//在 Go 中，​​接口类型 (interface{})​​ 和 ​​具体类型 (string)​​ 是不同的类型，不能直接相互赋值。
// 即使 i 已经被断言为 string 类型，编译器仍然将其视为 interface{} 类型，
//
//
	res1 ,ok := res.(string)
	if !ok{
		fmt.Println("res.(string) " , ok)
		return
	}
	user = &User{}
	//现在把从数据库中拿到的字符串反序列化
	err = json.Unmarshal([]byte(res1) , user)
	if err != nil{
		fmt.Println("json.Unmarshal([]byte(res) , user) err=" ,err)
		return
	}
	return
}

//2.进行登录验证
func (this *UserDao)Login(userId int, userPwd string)(user *User, err error){
	user, err = this.getUserById(userId)
	if err != nil{
		return
	}
	//此时说明用户被获取到
	if userPwd != user.UserPwd{
		err = ERROR_USER_PWD
		return
	}
	return
}

//3.定义一个注册函数
func (this *UserDao)Register(user *message.User)(err error){
	_, err = this.getUserById(user.UserId)
	if err == nil{
		err = ERROR_USER_EXISTS
		return err
	}else{
		//报错说明数据库不存在这个id号，可以正式注册这个id号
		ctx := context.Background()
		data ,err := json.Marshal(user)
		if err != nil{
			return err
		}
		err = this.clientPool.Do(ctx, "HSet" , "users" , user.UserId, string(data)).Err()
		if err != nil{
			fmt.Println("保存注册用户入库错误")
			return err
		}
		return err
	}
}