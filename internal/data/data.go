package data

import (
	"aime/internal/conf"

	"github.com/google/wire"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewDB, NewData, NewUserRepo)

type Data struct {
	db *gorm.DB
}

func NewDB(conf *conf.Data) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(conf.Database.Source), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	// 自动迁移
	if err := db.AutoMigrate(&User{}); err != nil {
		return nil, err
	}

	return db, nil
}

func NewData(db *gorm.DB) (*Data, func(), error) {
	d := &Data{db: db}
	cleanup := func() {
		// 关闭数据库连接
		sqlDB, _ := db.DB()
		sqlDB.Close()
	}
	return d, cleanup, nil
}
