package common

import (
	"github.com/huangyin1122/IM-demo.git/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var Db *gorm.DB // 全局 MySQL 连接

// 初始化 MySQL 连接
func InitMySQL() (err error) {
	Db, err = gorm.Open(mysql.Open(config.Cfg.MySQL.DSN), &gorm.Config{}) //创建gorm连接
	if err != nil {
		return err
	}
	// 验证连接
	sqlDB, err := Db.DB() //底层mysql数据库连接
	if err != nil {
		return err
	}
	return sqlDB.Ping() //验证连接是否通畅
}
