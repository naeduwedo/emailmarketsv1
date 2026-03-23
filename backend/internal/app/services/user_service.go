package services

import (
	"errors"
	"strconv"
	"time"

	"github.com/clarkzhu2020/aidecms/config"
	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"github.com/clarkzhu2020/aidecms/pkg/database"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserService 处理用户相关的业务逻辑
type UserService struct {
	DB *gorm.DB
}

// NewUserService 创建用户服务实例
func NewUserService() *UserService {
	return &UserService{
		DB: database.GetDB(),
	}
}

// ValidatePasswordStrength 验证密码强度
func (s *UserService) ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return errors.New("密码长度至少为8个字符")
	}
	var hasUpper, hasLower, hasNumber, hasSpecial bool
	for _, char := range password {
		switch {
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= 'a' && char <= 'z':
			hasLower = true
		case char >= '0' && char <= '9':
			hasNumber = true
		case char >= 33 && char <= 126:
			hasSpecial = true
		}
	}
	if !hasUpper {
		return errors.New("密码必须包含至少一个大写字母")
	}
	if !hasLower {
		return errors.New("密码必须包含至少一个小写字母")
	}
	if !hasNumber {
		return errors.New("密码必须包含至少一个数字")
	}
	if !hasSpecial {
		return errors.New("密码必须包含至少一个特殊字符")
	}
	return nil
}

// Register 注册新用户
func (s *UserService) Register(username, email, password, firstName, lastName string) (*models.User, error) {
	// 检查用户名是否已存在
	var existingUser models.User
	if result := s.DB.Where("username = ?", username).First(&existingUser); result.Error == nil {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在
	if result := s.DB.Where("email = ?", email).First(&existingUser); result.Error == nil {
		return nil, errors.New("邮箱已存在")
	}

	// 验证密码强度
	if err := s.ValidatePasswordStrength(password); err != nil {
		return nil, err
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 创建新用户
	user := &models.User{
		Username:  username,
		Email:     email,
		Password:  string(hashedPassword),
		FirstName: firstName,
		LastName:  lastName,
	}

	if err := s.DB.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// Login 用户登录
func (s *UserService) Login(usernameOrEmail, password string) (*models.User, string, error) {
	var user models.User

	// 查找用户（通过用户名或邮箱）并预加载角色
	result := s.DB.Preload("Roles").Where("username = ? OR email = ?", usernameOrEmail, usernameOrEmail).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, "", errors.New("用户不存在")
		}
		return nil, "", result.Error
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, "", errors.New("密码错误")
	}

	// 更新最后登录时间
	now := time.Now()
	user.LastLogin = &now
	s.DB.Save(&user)

	// 生成JWT令牌
	token, err := s.GenerateJWT(user.ID)
	if err != nil {
		return nil, "", err
	}

	return &user, token, nil
}

// GetUserByID 通过ID获取用户
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	if err := s.DB.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}
	return &user, nil
}

// UpdateProfile 更新用户资料
func (s *UserService) UpdateProfile(id uint, firstName, lastName, avatar string) (*models.User, error) {
	var user models.User
	if err := s.DB.First(&user, id).Error; err != nil {
		return nil, err
	}

	// 更新字段
	user.FirstName = firstName
	user.LastName = lastName
	if avatar != "" {
		user.Avatar = avatar
	}

	if err := s.DB.Save(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// UpdatePassword 更新密码
func (s *UserService) UpdatePassword(id uint, password string) error {
	return s.DB.Model(&models.User{}).Where("id = ?", id).Update("password", password).Error
}

// GenerateJWT 生成JWT令牌
func (s *UserService) GenerateJWT(userID uint) (string, error) {
	// 创建JWT声明
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * time.Duration(config.JWT.ExpiresIn)).Unix(),
		"iat":     time.Now().Unix(),
	}

	// 创建令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名令牌
	tokenString, err := token.SignedString([]byte(config.JWT.SecretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ParseJWT 解析JWT令牌
func (s *UserService) ParseJWT(tokenString string) (uint, error) {
	// 解析令牌
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.JWT.SecretKey), nil
	})

	if err != nil {
		return 0, err
	}

	if !token.Valid {
		return 0, errors.New("无效的令牌")
	}

	// 获取声明
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("无效的令牌声明")
	}

	// 获取用户ID
	userID, ok := claims["user_id"].(float64)
	if !ok {
		return 0, errors.New("无效的用户ID")
	}

	return uint(userID), nil
}

// GenerateRefreshToken 生成刷新令牌
func (s *UserService) GenerateRefreshToken(userID uint) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"type":    "refresh",
		"exp":     time.Now().Add(config.JWT.GetRefreshExpiresTime()).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(config.JWT.SecretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// RefreshToken 刷新访问令牌
func (s *UserService) RefreshToken(refreshToken string) (string, string, error) {
	token, err := jwt.Parse(refreshToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.JWT.SecretKey), nil
	})

	if err != nil || !token.Valid {
		return "", "", errors.New("无效的刷新令牌")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", errors.New("无效的令牌声明")
	}

	tokenType, _ := claims["type"].(string)
	if tokenType != "refresh" {
		return "", "", errors.New("无效的令牌类型")
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		return "", "", errors.New("无效的用户ID")
	}

	accessToken, err := s.GenerateJWT(uint(userID))
	if err != nil {
		return "", "", err
	}

	newRefreshToken, err := s.GenerateRefreshToken(uint(userID))
	if err != nil {
		return "", "", err
	}

	return accessToken, newRefreshToken, nil
}

// GetTokenExpiry 获取令牌过期时间
func (s *UserService) GetTokenExpiry(tokenString string) (time.Time, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.JWT.SecretKey), nil
	})

	if err != nil {
		return time.Time{}, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return time.Time{}, errors.New("无效的令牌声明")
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		return time.Time{}, errors.New("无效的过期时间")
	}

	return time.Unix(int64(exp), 0), nil
}

// ListUsers 获取用户列表
func (s *UserService) ListUsers(page, perPage int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	query := s.DB.Model(&models.User{})
	query.Count(&total)

	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// GetUserByIDString 通过字符串ID获取用户
func (s *UserService) GetUserByIDString(id string) (*models.User, error) {
	userID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		return nil, errors.New("Invalid user ID")
	}

	var user models.User
	if err := s.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(id, username, email, password, firstName, lastName, status string) (*models.User, error) {
	user, err := s.GetUserByIDString(id)
	if err != nil {
		return nil, err
	}

	if username != "" {
		user.Username = username
	}
	if email != "" {
		user.Email = email
	}
	if firstName != "" {
		user.FirstName = firstName
	}
	if lastName != "" {
		user.LastName = lastName
	}
	if status != "" {
		user.Status = status
	}
	if password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.Password = string(hashedPassword)
	}

	if err := s.DB.Save(&user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id string) error {
	user, err := s.GetUserByIDString(id)
	if err != nil {
		return err
	}

	if err := s.DB.Delete(&user).Error; err != nil {
		return err
	}

	return nil
}
