package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

// JWTConfig JWT配置
type JWTConfig struct {
	SecretKey        string // 密钥
	ExpiresIn        int    // 过期时间(小时)
	RefreshExpiresIn int    // 刷新令牌过期时间(天)
}

var JWT = &JWTConfig{
	SecretKey:        "default_secret_key",
	ExpiresIn:        24, // 24小时
	RefreshExpiresIn: 7,  // 7天
}

// InitJWT 初始化JWT配置
func InitJWT() {
	// 在生产环境中，必须设置 JWT_SECRET
	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		JWT.SecretKey = secret
	} else if os.Getenv("APP_ENV") == "production" {
		log.Fatal("FATAL: JWT_SECRET environment variable must be set in production")
	}

	// 如果使用默认密钥，在非生产环境发出警告
	if JWT.SecretKey == "default_secret_key" {
		log.Println("WARNING: Using default JWT secret. Set JWT_SECRET environment variable for security.")
	}

	if expires := os.Getenv("JWT_EXPIRES"); expires != "" {
		if exp, err := strconv.Atoi(expires); err == nil {
			JWT.ExpiresIn = exp
		}
	}
	if refreshExpires := os.Getenv("JWT_REFRESH_EXPIRES"); refreshExpires != "" {
		if exp, err := strconv.Atoi(refreshExpires); err == nil {
			JWT.RefreshExpiresIn = exp
		}
	}
}

// GetExpiresTime 获取过期时间
func (j *JWTConfig) GetExpiresTime() time.Duration {
	return time.Duration(j.ExpiresIn) * time.Hour
}

// GetRefreshExpiresTime 获取刷新令牌过期时间
func (j *JWTConfig) GetRefreshExpiresTime() time.Duration {
	return time.Duration(j.RefreshExpiresIn) * 24 * time.Hour
}
