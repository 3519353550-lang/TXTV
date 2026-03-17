package inits

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"sync"
	"time"
	"zgsi/ks/TXTV/user/appconfig"
	"zgsi/ks/TXTV/user/model"
)

var (
	err  error
	Once sync.Once
)

func InitDB() {
	CM := appconfig.AddConf.Mysql
	// 参考 https://github.com/go-sql-driver/mysql#dsn-data-source-name 获取详情
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		CM.User, CM.Password, CM.Host, CM.Port, CM.Database)
	Once.Do(func() {
		appconfig.DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	})

	if err != nil {
		fmt.Println("MySQL连接失败:", err)
		return
	}
	fmt.Println("MySQL连接成功")

	if err = appconfig.DB.AutoMigrate(&model.User{},
		&model.Video{},
		&model.Collection{},
		&model.RealMessage{}); err != nil {
		fmt.Println("MySQL数据表失败:", err)
		return
	}
	fmt.Println("MySQL数据表成功")
	sqlDB, _ := appconfig.DB.DB()

	// SetMaxIdleConns 设置空闲连接池中连接的最大数量。
	sqlDB.SetMaxIdleConns(10)

	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(100)

	// SetConnMaxLifetime 设置了可以重新使用连接的最大时间。
	sqlDB.SetConnMaxLifetime(time.Hour)
}
