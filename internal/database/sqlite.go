package database

import (
	"log"

	"bakery-backend/internal/config"
	"bakery-backend/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB 打开 SQLite 文件数据库（纯 Go 驱动，无 CGO，可交叉编译到 Windows）。
// path 为 .db 文件路径；若父目录不存在会返回错误（请保证目录已创建或由 .env 指定到合法路径）。
func InitDB(cfg config.DatabaseConfig) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(cfg.Path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	// SQLite 并发写建议：单写连接 + WAL + 忙等待，最大程度避免 "database is locked"。
	sqlDB.SetMaxOpenConns(1)
	if _, err := sqlDB.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		log.Printf("[db] warn set journal_mode=WAL: %v", err)
	}
	if _, err := sqlDB.Exec("PRAGMA busy_timeout=5000;"); err != nil {
		log.Printf("[db] warn set busy_timeout: %v", err)
	}
	return db, nil
}

// AutoMigrate 以代码模型为单一事实来源，自动建表/加字段。
// 团队约定：开发期用 AutoMigrate 快速迭代；生产环境请改用 migrations/ 下的 SQL 迁移脚本，
// 因为 AutoMigrate 不会处理字段删除、索引改名等破坏性变更。
func AutoMigrate(db *gorm.DB) error {
	log.Println("[db] auto migrating schemas...")
	return db.AutoMigrate(
		&models.User{},
		&models.Material{},
		&models.Product{},
		&models.Inventory{},
		&models.StockIn{},
		&models.StockOut{},
		&models.StockCheck{},
		&models.Recipe{},
		&models.RecipeMaterial{},
		&models.ProductionPlan{},
		&models.POSData{},
		&models.NotificationConfig{},
		&models.SystemSetting{},
	)
}
