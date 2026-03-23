package middleware

import (
	"context"
	"strings"

	"github.com/clarkzhu2020/aidecms/internal/app/services"
	"github.com/clarkzhu2020/aidecms/pkg/database"
	"github.com/clarkzhu2020/aidecms/pkg/framework"
)

// JWTMiddleware JWT认证中间件
func JWTMiddleware() framework.HandlerFunc {
	userService := services.NewUserService()

	return func(ctx context.Context, reqCtx *framework.RequestContext) {
		// 获取Authorization头
		authHeader := reqCtx.GetHeader("Authorization")
		if authHeader == "" {
			reqCtx.JSON(401, map[string]interface{}{
				"error": "未提供授权令牌",
			})
			reqCtx.Abort()
			return
		}

		// 检查Bearer前缀
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			reqCtx.JSON(401, map[string]interface{}{
				"error": "无效的授权格式，应为'Bearer {token}'",
			})
			reqCtx.Abort()
			return
		}

		// 提取令牌
		tokenString := tokenParts[1]

		// 解析令牌
		userID, err := userService.ParseJWT(tokenString)
		if err != nil {
			reqCtx.JSON(401, map[string]interface{}{
				"error": "无效的令牌: " + err.Error(),
			})
			reqCtx.Abort()
			return
		}

		// 将用户ID添加到上下文
		reqCtx.Set("user_id", userID)

		// 继续处理请求
		reqCtx.Next(ctx)
	}
}

// AdminRequired 中间件 - 要求用户具有管理员角色
func AdminRequired() framework.HandlerFunc {
	return func(ctx context.Context, reqCtx *framework.RequestContext) {
		userID, exists := reqCtx.Get("user_id")
		if !exists {
			reqCtx.JSON(401, map[string]interface{}{
				"error": "未授权",
			})
			reqCtx.Abort()
			return
		}

		uid, ok := userID.(uint)
		if !ok {
			reqCtx.JSON(401, map[string]interface{}{
				"error": "无效的用户ID",
			})
			reqCtx.Abort()
			return
		}

		db := database.GetDB()
		var user struct {
			ID uint
		}

		if err := db.Table("users").Select("id").Where("id = ?", uid).First(&user).Error; err != nil {
			reqCtx.JSON(401, map[string]interface{}{
				"error": "用户不存在",
			})
			reqCtx.Abort()
			return
		}

		// 检查用户是否有admin或super_admin角色
		var count int64
		db.Table("users").
			Joins("JOIN user_roles ur ON users.id = ur.user_id").
			Joins("JOIN roles r ON ur.role_id = r.id").
			Where("users.id = ? AND r.name IN ('admin', 'super_admin')", uid).
			Count(&count)

		if count == 0 {
			reqCtx.JSON(403, map[string]interface{}{
				"error": "需要管理员权限",
			})
			reqCtx.Abort()
			return
		}

		reqCtx.Next(ctx)
	}
}
