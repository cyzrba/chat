package pool

import (
	"fmt"
	"chat/config"
	"chat/internal/model"

	"gorm.io/driver/postgres" 
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var _db *gorm.DB

func InitDB() {
	username := config.GetConfig().PostgreSQL.User     //账号
	password := config.GetConfig().PostgreSQL.Password //密码
	host := config.GetConfig().PostgreSQL.Host         //数据库地址，可以是Ip或者域名
	port := config.GetConfig().PostgreSQL.Port         //数据库端口
	dbname := config.GetConfig().PostgreSQL.Name       //数据库名
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Shanghai", 
		host, username, password, dbname, port)   
	
	var err error
	_db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		panic("连接数据库失败, error=" + err.Error())
	}
	sqlDB, _ := _db.DB() // 获取底层的 generic 数据库接口
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetMaxIdleConns(20)

	err = _db.AutoMigrate(&model.User{})
	if err != nil {
		panic("数据表迁移失败, error=" + err.Error())
	}

}

func GetDB() *gorm.DB {
	return _db
}