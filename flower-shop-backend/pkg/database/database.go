package database

import (
	"flower-shop-backend/configs"
	"flower-shop-backend/internal/model"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() error {
	cfg := configs.AppConfig.Database
	dsn := cfg.DSN()

	var dbLogger logger.Interface
	if configs.AppConfig.Server.Mode == "debug" {
		dbLogger = logger.Default.LogMode(logger.Info)
	} else {
		dbLogger = logger.Default.LogMode(logger.Silent)
	}

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: dbLogger,
	})
	if err != nil {
		return fmt.Errorf("connect database failed: %v", err)
	}

	// 获取底层 SQL DB 设置连接池
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("get sql db failed: %v", err)
	}
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)

	// 自动迁移数据表
	if err := AutoMigrate(); err != nil {
		return fmt.Errorf("auto migrate failed: %v", err)
	}

	return nil
}

func AutoMigrate() error {
	return DB.AutoMigrate(
		&model.User{},
		&model.Address{},
		&model.Category{},
		&model.Product{},
		&model.ProductImage{},
		&model.Cart{},
		&model.Order{},
		&model.OrderItem{},
		&model.OrderStatusHistory{},
		&model.Role{},
		&model.Permission{},
	)
}

func CloseDB() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
