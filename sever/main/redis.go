package main
import(
	"github.com/go-redis/redis/v8"  //引入redis包
	"time"
)

//定义一个全局连接池变量
var clientPool *redis.Client

func initClientPool(){

	clientPool = redis.NewClient(&redis.Options{
        Addr:         "111.42.148.3:6379", // Redis 服务器地址
        Password:     "",               // Redis 服务器密码，没有则为空
        DB:           0,                // 使用的数据库编号
        PoolSize:     100,              // 连接池最大连接数
        MinIdleConns: 10,               // 连接池最小空闲连接数
        IdleTimeout:  100 * time.Second,  // 空闲连接的超时时间
    })
}