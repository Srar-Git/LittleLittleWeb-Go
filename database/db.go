package database

import (
	"LittleLittleWeb/common/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
)

func InitDB() *gorm.DB {
	usr := config.GetConfig().Mysql.User
	pwd := config.GetConfig().Mysql.Password
	database := config.GetConfig().Mysql.Database
	//log.Printf("user: %s, pwd: %s, db: %s", usr, pwd, database)
	dsn := usr + ":" + pwd + "@tcp(127.0.0.1:3306)/" + database + "?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("连接数据库失败：", err)
	}

	// 自动创建或更新数据表结构
	if err := db.AutoMigrate(&Article{}); err != nil {
		log.Fatal("数据表迁移失败：", err)
	}
	return db
}
