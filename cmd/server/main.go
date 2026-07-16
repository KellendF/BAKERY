package main

import (
	"log"

	"bakery-backend/internal/config"
	"bakery-backend/internal/database"
	"bakery-backend/internal/models"
	"bakery-backend/internal/router"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func main() {
	// 本地开发读取 .env；生产环境由平台注入环境变量，.env 不存在也不会报错。
	_ = godotenv.Load()

	cfg := config.Load()

	db, err := database.InitDB(cfg.Database)
	if err != nil {
		log.Fatalf("[db] connect failed: %v", err)
	}

	// 开发期用代码模型自动建表；生产请改用 migrations/ 下的 SQL。
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("[db] migrate failed: %v", err)
	}

	seedAdmin(db)

	r := router.New(db, cfg)
	addr := cfg.App.Host + ":" + cfg.App.Port
	log.Printf("[server] listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("[server] start failed: %v", err)
	}
}

// seedAdmin 首次启动时若没有任何用户，则创建一个默认管理员，便于上手。
// 账号 admin / admin123，上线前务必修改密码或删除。
func seedAdmin(db *gorm.DB) {
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[seed] bcrypt error: %v", err)
		return
	}
	if err := db.Create(&models.User{
		Username: "admin",
		Name:     "管理员",
		Password: string(hash),
		Role:     "admin",
		Status:   1,
	}).Error; err != nil {
		log.Printf("[seed] create admin error: %v", err)
		return
	}
	log.Println("[seed] created default admin (username=admin, password=admin123) — please change it in production")
}
