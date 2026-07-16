package config

import (
	"os"
	"strconv"
)

// Config 是应用的全局配置，从环境变量加载（12-factor 风格）。
// 团队约定：所有配置通过环境变量注入，不把密钥写进代码仓库。
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Web      WebConfig
}

type AppConfig struct {
	Name string
	Host string
	Port string
	Mode string // debug / release
}

// DatabaseConfig 统一封装数据库配置。当前使用 SQLite 文件数据库（单文件、零依赖、便于打包）。
// SQLITE_PATH 指向 .db 文件路径；不填则默认 ./bakery.db。
type DatabaseConfig struct {
	Path string
}

type JWTConfig struct {
	Secret string
	Expire int // 小时
}

// WebConfig 前端静态资源托管配置（生产由 Go 直接托管 SPA）。
// Root 指向构建后的前端目录（默认 ./web/dist）；为空则不托管前端。
type WebConfig struct {
	Root string
}

func Load() *Config {
	return &Config{
		App: AppConfig{
			Name: getEnv("APP_NAME", "bakery-backend"),
			Host: getEnv("APP_HOST", "0.0.0.0"),
			Port: getEnv("APP_PORT", "8080"),
			Mode: getEnv("APP_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Path: getEnv("SQLITE_PATH", "bakery.db"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "change-me-in-production"),
			Expire: getEnvInt("JWT_EXPIRE_HOURS", 72),
		},
		Web: WebConfig{
			Root: getEnv("WEB_ROOT", "web/dist"),
		},
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
