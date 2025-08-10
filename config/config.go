package config

import (
	"github.com/spf13/viper"
)

// 定义一个结构体，对应config.yaml的结构
type Config struct {
	Sever SeverConfig `mapstructure: "server"`
	Redis RedisConfig `mapstructure: "redis"`
	MySQL MySQLConfig `mapstructure: "mysql"`
}

// 服务器结构体
type SeverConfig struct {
	Port int `mapstructure:"port"` // 对应 server.port
}

// redis配置结构体
type RedisConfig struct {
	Addr     string `mapstructure: "addr"`    // 对应 redis.addr
	Password string `mapstructure:"password"` // 对应 redis.password
	DB       int    `mapstructure:"db"`       // 对应 redis.db
}

// masql配置结构体
type MySQLConfig struct {
	DSN string `mapstructure:"dsn"` // 对应 mysql.dsn
}

// 全局变量，用来存解析后的配置
var Cfg Config

// 初始化配置，程序启动时调用
func Init() error {
	//告诉viper配置文件的名字，不需要加后缀
	viper.SetConfigName("config")
	//告诉viper配置文件的类型
	viper.SetConfigType("yaml")
	//告诉viper配置文件的位置
	viper.AddConfigPath("C:\\Users\\13095\\Desktop\\goproject\\src\\go_code\\tcp-net\\work02\\config")

	//读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return err //文件错误或者不存在，返回错误
	}

	//吧配置文件的内容解析到cfg结构体中
	if err := viper.Unmarshal(&Cfg); err != nil {
		return nil
	}
	return nil //成功加载配置到全局变量 Cfg中
}
