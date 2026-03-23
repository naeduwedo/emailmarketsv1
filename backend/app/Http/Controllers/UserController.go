package controllers

import (
	"context"
	"strconv"

	"github.com/clarkzhu2020/aidecms/internal/app/services"
	"github.com/clarkzhu2020/aidecms/pkg/framework"
	"golang.org/x/crypto/bcrypt"
)

type UserController struct {
	App         *framework.Application
	UserService *services.UserService
}

func NewUserController(app *framework.Application) *UserController {
	return &UserController{
		App:         app,
		UserService: services.NewUserService(),
	}
}

// 用户注册请求
type RegisterRequest struct {
	Username  string `json:"username" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=6"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// 用户登录请求
type LoginRequest struct {
	UsernameOrEmail string `json:"username_or_email" binding:"required"`
	Password        string `json:"password" binding:"required"`
}

// 更新用户资料请求
type UpdateProfileRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Avatar    string `json:"avatar"`
}

// 创建管理员用户请求
type CreateUserRequest struct {
	Username  string `json:"username" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=6"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// 更新管理员用户请求
type UpdateUserRequest struct {
	Username  string `json:"username"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Status    string `json:"status"`
}

// 修改密码请求
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

// Register 用户注册
func (c *UserController) Register(ctx context.Context, reqCtx *framework.RequestContext) {
	var req RegisterRequest
	if err := reqCtx.BindJSON(&req); err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": "无效的请求数据",
		})
		return
	}

	// 调用用户服务注册用户
	user, err := c.UserService.Register(req.Username, req.Email, req.Password, req.FirstName, req.LastName)
	if err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	// 生成JWT令牌
	token, err := c.UserService.GenerateJWT(user.ID)
	if err != nil {
		reqCtx.JSON(500, map[string]interface{}{
			"error": "生成令牌失败",
		})
		return
	}

	// 返回用户信息和令牌
	reqCtx.JSON(201, map[string]interface{}{
		"user":  user.ToProfile(),
		"token": token,
	})
}

// Login 用户登录
func (c *UserController) Login(ctx context.Context, reqCtx *framework.RequestContext) {
	var req LoginRequest
	if err := reqCtx.BindJSON(&req); err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": "无效的请求数据",
		})
		return
	}

	// 调用用户服务登录
	user, token, err := c.UserService.Login(req.UsernameOrEmail, req.Password)
	if err != nil {
		reqCtx.JSON(401, map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	// 返回用户信息和令牌
	reqCtx.JSON(200, map[string]interface{}{
		"user":  user.ToProfile(),
		"token": token,
	})
}

// Profile 获取用户资料
func (c *UserController) Profile(ctx context.Context, reqCtx *framework.RequestContext) {
	// 从上下文中获取用户ID
	userID, exists := reqCtx.Get("user_id")
	if !exists {
		reqCtx.JSON(401, map[string]interface{}{
			"error": "未授权",
		})
		return
	}
	uid, ok := userID.(uint)
	if !ok {
		reqCtx.JSON(401, map[string]interface{}{
			"error": "无效的用户ID",
		})
		return
	}

	// 获取用户信息
	user, err := c.UserService.GetUserByID(uid)
	if err != nil {
		reqCtx.JSON(404, map[string]interface{}{
			"error": "用户不存在",
		})
		return
	}

	// 返回用户资料
	reqCtx.JSON(200, map[string]interface{}{
		"user": user.ToProfile(),
	})
}

// UpdateProfile 更新用户资料
func (c *UserController) UpdateProfile(ctx context.Context, reqCtx *framework.RequestContext) {
	// 从上下文中获取用户ID
	userID, exists := reqCtx.Get("user_id")
	if !exists {
		reqCtx.JSON(401, map[string]interface{}{
			"error": "未授权",
		})
		return
	}
	uid, ok := userID.(uint)
	if !ok {
		reqCtx.JSON(401, map[string]interface{}{
			"error": "无效的用户ID",
		})
		return
	}

	var req UpdateProfileRequest
	if err := reqCtx.BindJSON(&req); err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": "无效的请求数据",
		})
		return
	}

	// 更新用户资料
	user, err := c.UserService.UpdateProfile(uid, req.FirstName, req.LastName, req.Avatar)
	if err != nil {
		reqCtx.JSON(500, map[string]interface{}{
			"error": "更新资料失败",
		})
		return
	}

	// 返回更新后的用户资料
	reqCtx.JSON(200, map[string]interface{}{
		"user": user.ToProfile(),
	})
}

// List 获取用户列表
func (c *UserController) List(ctx context.Context, reqCtx *framework.RequestContext) {
	page, _ := strconv.Atoi(string(reqCtx.Query("page")))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(string(reqCtx.Query("per_page")))
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	users, total, err := c.UserService.ListUsers(page, perPage)
	if err != nil {
		reqCtx.JSON(500, map[string]interface{}{
			"error": "Failed to fetch users",
		})
		return
	}

	meta := map[string]interface{}{
		"current_page": page,
		"per_page":     perPage,
		"total":        total,
		"total_pages":  (total + int64(perPage) - 1) / int64(perPage),
	}

	reqCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    users,
		"meta":    meta,
	})
}

// Get 获取单个用户
func (c *UserController) Get(ctx context.Context, reqCtx *framework.RequestContext) {
	id := reqCtx.Param("id")

	user, err := c.UserService.GetUserByIDString(id)
	if err != nil {
		reqCtx.JSON(404, map[string]interface{}{
			"error": "User not found",
		})
		return
	}

	reqCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    user,
	})
}

// Create 创建用户
func (c *UserController) Create(ctx context.Context, reqCtx *framework.RequestContext) {
	var req CreateUserRequest
	if err := reqCtx.BindJSON(&req); err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": "Invalid request data",
		})
		return
	}

	user, err := c.UserService.Register(req.Username, req.Email, req.Password, req.FirstName, req.LastName)
	if err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	reqCtx.JSON(201, map[string]interface{}{
		"success": true,
		"data":    user,
	})
}

// Update 更新用户
func (c *UserController) Update(ctx context.Context, reqCtx *framework.RequestContext) {
	id := reqCtx.Param("id")

	var req UpdateUserRequest
	if err := reqCtx.BindJSON(&req); err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": "Invalid request data",
		})
		return
	}

	user, err := c.UserService.UpdateUser(id, req.Username, req.Email, req.Password, req.FirstName, req.LastName, req.Status)
	if err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	reqCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    user,
	})
}

// Delete 删除用户
func (c *UserController) Delete(ctx context.Context, reqCtx *framework.RequestContext) {
	id := reqCtx.Param("id")

	err := c.UserService.DeleteUser(id)
	if err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	reqCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "User deleted successfully",
	})
}

// ChangePassword 修改密码
func (c *UserController) ChangePassword(ctx context.Context, reqCtx *framework.RequestContext) {
	userID, exists := reqCtx.Get("user_id")
	if !exists {
		reqCtx.JSON(401, map[string]interface{}{
			"error": "未授权",
		})
		return
	}
	uid, ok := userID.(uint)
	if !ok {
		reqCtx.JSON(401, map[string]interface{}{
			"error": "无效的用户ID",
		})
		return
	}

	var req ChangePasswordRequest
	if err := reqCtx.BindJSON(&req); err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": "无效的请求数据",
		})
		return
	}

	user, err := c.UserService.GetUserByID(uid)
	if err != nil {
		reqCtx.JSON(404, map[string]interface{}{
			"error": "用户不存在",
		})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword)); err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": "当前密码错误",
		})
		return
	}

	if err := c.UserService.ValidatePasswordStrength(req.NewPassword); err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		reqCtx.JSON(500, map[string]interface{}{
			"error": "密码加密失败",
		})
		return
	}

	if err := c.UserService.UpdatePassword(uid, string(newHash)); err != nil {
		reqCtx.JSON(500, map[string]interface{}{
			"error": "密码更新失败",
		})
		return
	}

	reqCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "密码修改成功",
	})
}

// RefreshToken 刷新访问令牌
func (c *UserController) RefreshToken(ctx context.Context, reqCtx *framework.RequestContext) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := reqCtx.BindJSON(&req); err != nil {
		reqCtx.JSON(400, map[string]interface{}{
			"error": "无效的请求数据",
		})
		return
	}

	accessToken, newRefreshToken, err := c.UserService.RefreshToken(req.RefreshToken)
	if err != nil {
		reqCtx.JSON(401, map[string]interface{}{
			"error": "刷新令牌无效: " + err.Error(),
		})
		return
	}

	reqCtx.JSON(200, map[string]interface{}{
		"success":       true,
		"token":         accessToken,
		"refresh_token": newRefreshToken,
	})
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}
