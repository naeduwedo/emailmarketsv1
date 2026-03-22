package config

import (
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
	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		JWT.SecretKey = secret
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
