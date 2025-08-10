package main

import (
	"github.com/go-redis/redis/v8" //引入redis包
	"github.com/huangyin1122/IM-demo.git/config"
)

// 定义一个全局连接池变量
var clientPool *redis.Client

func initClientPool() {

	clientPool = redis.NewClient(&redis.Options{
		Addr:     config.Cfg.Redis.Addr,     // Redis 服务器地址
		Password: config.Cfg.Redis.Password, // Redis 服务器密码，没有则为空
		DB:       config.Cfg.Redis.DB,       // 使用的数据库编号
	})
}

// func initClientPool() {

// 	clientPool = redis.NewClient(&redis.Options{
// 		Addr:         "localhost:6379",  // Redis 服务器地址
// 		Password:     "",                // Redis 服务器密码，没有则为空
// 		DB:           0,                 // 使用的数据库编号
// 		PoolSize:     100,               // 连接池最大连接数
// 		MinIdleConns: 10,                // 连接池最小空闲连接数
// 		IdleTimeout:  100 * time.Second, // 空闲连接的超时时间
// 	})
// }
