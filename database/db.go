package database

import (
	"LittleLittleWeb/common/config"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gorm_log "gorm.io/gorm/logger"
	"log"
	"time"
)

var db *gorm.DB

func GetDb() *gorm.DB {
	return db
}

func initDbTables() {
	db := GetDb().Set("db:table_options", "ENGINE = InnoDB DEFAULT CHARSET = utf8")
	err := db.AutoMigrate(
		&Article{},
	)
	if err != nil {
		log.Fatal("Can not register direct connect mysql tables", zap.Any("err", err))
		panic(err)
	}
}

func InitDb() {
	usr := config.GetConfig().Mysql.User
	pwd := config.GetConfig().Mysql.Password
	database := config.GetConfig().Mysql.Database
	//log.Printf("user: %s, pwd: %s, db: %s", usr, pwd, database)
	dsn := usr + ":" + pwd + "@tcp(127.0.0.1:3306)/" + database + "?charset=utf8mb4&parseTime=True&loc=Local"
	mysqlConfig := mysql.Config{
		DSN:                       dsn,
		DontSupportRenameIndex:    true,
		DontSupportRenameColumn:   true,
		SkipInitializeWithVersion: false,
	}
	gormConfig := &gorm.Config{
		Logger:                                   gorm_log.Default,
		DisableForeignKeyConstraintWhenMigrating: true,
	}
	d, err := gorm.Open(mysql.New(mysqlConfig), gormConfig)
	if err != nil {
		log.Panicln("连接数据库失败：", err)
		return
	}
	sqlDb, _ := d.DB()
	sqlDb.SetMaxIdleConns(10)
	sqlDb.SetMaxOpenConns(20)
	sqlDb.SetConnMaxLifetime(time.Duration(10) * time.Minute)
	db = d
}
