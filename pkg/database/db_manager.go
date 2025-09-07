package database

import (
	"LittleLittleWeb/pkg/common/config"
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
	d := GetDb().Set("db:table_options", "ENGINE = InnoDB DEFAULT CHARSET = utf8")
	err := d.AutoMigrate(
		&Article{},
		&User{},
		&Category{},
	)
	if err != nil {
		log.Fatal("Can not register mysql tables", zap.Any("err", err))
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
	initDbTables()
}

type Result struct {
	Error        error
	RowsAffected int64
}

func Create(obj interface{}) *Result {
	res := db.Create(obj)
	if res.Error != nil {
		log.Fatalln("Failed to create object", zap.Error(res.Error), zap.Any("obj", obj))
	}
	return &Result{Error: res.Error, RowsAffected: res.RowsAffected}
}

func QueryFind(condition interface{}, results interface{}) *Result {
	res := db.Where(condition).Find(results)
	return &Result{Error: res.Error, RowsAffected: res.RowsAffected}
}

func QueryAll(condition interface{}, results interface{}, order string) *Result {
	res := db.Model(condition).Where(condition).Order(order).Find(results)
	return &Result{Error: res.Error, RowsAffected: res.RowsAffected}
}

func QueryAllDistinct(condition interface{}, results interface{}, distinct string) *Result {
	res := db.Distinct(distinct).Where(condition).Find(results)
	return &Result{Error: res.Error, RowsAffected: res.RowsAffected}
}

func QueryByID(cond interface{}, results interface{}, id uint) *Result {
	res := db.Model(cond).Where(cond).Where("id = ?", id).Take(results)
	return &Result{Error: res.Error, RowsAffected: res.RowsAffected}
}

func QueryAllInIDs(cond interface{}, results interface{}, ids []string) *Result {
	res := db.Model(cond).Where(cond).Where("id IN ?", ids).Find(results)
	return &Result{Error: res.Error, RowsAffected: res.RowsAffected}
}

func QueryFirst(condition interface{}, result interface{}) *Result {
	res := db.Model(result).Where(condition).First(result)
	return &Result{Error: res.Error, RowsAffected: res.RowsAffected}
}

func Update(condition interface{}, delta interface{}) *Result {
	res := db.Model(condition).Where(condition).Updates(delta)
	return &Result{Error: res.Error, RowsAffected: res.RowsAffected}
}

func Delete(condition interface{}) *Result {
	res := db.Model(condition).Where(condition).Delete(condition)
	return &Result{Error: res.Error, RowsAffected: res.RowsAffected}
}

func QueryLimit(condition interface{}, result interface{}, num int) *Result {
	res := db.Model(result).Where(condition).Limit(num).Find(result)
	if res.Error == nil && res.RowsAffected == 0 {
		res.Error = gorm.ErrRecordNotFound
	}
	return &Result{Error: res.Error, RowsAffected: res.RowsAffected}
}

func QueryOrder(condition interface{}, result interface{}, column string) *Result {
	res := db.Model(result).Where(condition).Order(column).First(result)
	return &Result{Error: res.Error, RowsAffected: res.RowsAffected}
}

func DeleteAllInIDs(model interface{}, ids []string) *Result {
	res := db.Model(model).Delete(model, ids)
	return &Result{Error: res.Error, RowsAffected: res.RowsAffected}
}
