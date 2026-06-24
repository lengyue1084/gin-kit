package service

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lengyue1084/gin-kit/internal/data/database"
	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/jwt"
	"github.com/lengyue1084/gin-kit/pkg/logger"
	"golang.org/x/crypto/bcrypt"
)

// AuthService 认证服务
type AuthService struct {
	data       *database.Data
	jwtService *jwt.Service
	log        *logger.Logger
}

// NewAuthService 创建认证服务
func NewAuthService(data *database.Data, jwtService *jwt.Service, log *logger.Logger) *AuthService {
	return &AuthService{
		data:       data,
		jwtService: jwtService,
		log:        log,
	}
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Username string `json:"username" binding:"required,min=2"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse 认证响应
type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn   int64  `json:"expires_in"`
	TokenType   string `json:"token_type"`
	User        *UserInfo `json:"user"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Role     string `json:"role"`
	SpaceID  int64  `json:"space_id"`
}

// Register 用户注册
func (s *AuthService) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	ctx := c.Request.Context()

	// 检查邮箱是否已存在
	var existing model.User
	if err := s.data.DB.WithContext(ctx).Where("email = ?", req.Email).First(&existing).Error; err == nil {
		c.JSON(400, gin.H{"code": 400, "message": "邮箱已被注册"})
		return
	}

	// 密码哈希
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "密码加密失败"})
		return
	}

	// 创建用户
	user := &model.User{
		Email:    req.Email,
		Password: string(hashedPassword),
		Name:     req.Username,
		Status:   model.UserStatusActive,
		Role:     "user",
		SpaceID:  1, // 默认工作空间
	}

	if err := s.data.DB.WithContext(ctx).Create(user).Error; err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "创建用户失败"})
		return
	}

	// 生成令牌
	token, err := s.jwtService.GenerateToken(user.ID, user.Email, user.Role, user.SpaceID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "生成令牌失败"})
		return
	}

	refreshToken, _ := s.jwtService.GenerateRefreshToken(user.ID)

	c.JSON(200, AuthResponse{
		AccessToken:  token,
		RefreshToken: refreshToken,
		ExpiresIn:   3600,
		TokenType:   "Bearer",
		User: &UserInfo{
			ID:       user.ID,
			Email:    user.Email,
			Username: user.Name,
			Role:     user.Role,
			SpaceID:  user.SpaceID,
		},
	})
}

// Login 用户登录
func (s *AuthService) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	ctx := c.Request.Context()

	// 查找用户
	var user model.User
	if err := s.data.DB.WithContext(ctx).Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(401, gin.H{"code": 401, "message": "邮箱或密码错误"})
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(401, gin.H{"code": 401, "message": "邮箱或密码错误"})
		return
	}

	// 检查用户状态
	if user.Status != model.UserStatusActive {
		c.JSON(403, gin.H{"code": 403, "message": "账户已被禁用"})
		return
	}

	// 更新最后登录时间
	s.data.DB.WithContext(ctx).Model(&user).Update("last_login_at", time.Now())

	// 生成令牌
	token, err := s.jwtService.GenerateToken(user.ID, user.Email, user.Role, user.SpaceID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "生成令牌失败"})
		return
	}

	refreshToken, _ := s.jwtService.GenerateRefreshToken(user.ID)

	c.JSON(200, AuthResponse{
		AccessToken:  token,
		RefreshToken: refreshToken,
		ExpiresIn:   3600,
		TokenType:   "Bearer",
		User: &UserInfo{
			ID:       user.ID,
			Email:    user.Email,
			Username: user.Name,
			Nickname: user.Nickname,
			Avatar:   user.Avatar,
			Role:     user.Role,
			SpaceID:  user.SpaceID,
		},
	})
}

// RefreshToken 刷新令牌
func (s *AuthService) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	accessToken, newRefreshToken, err := s.jwtService.RefreshToken(req.RefreshToken)
	if err != nil {
		c.JSON(401, gin.H{"code": 401, "message": "刷新令牌无效"})
		return
	}

	c.JSON(200, gin.H{
		"access_token":  accessToken,
		"refresh_token": newRefreshToken,
		"expires_in":   3600,
		"token_type":   "Bearer",
	})
}

// GetUserInfo 获取用户信息
func (s *AuthService) GetUserInfo(c *gin.Context) {
	userID, ok := c.Get("user_id")
	if !ok {
		c.JSON(401, gin.H{"code": 401, "message": "未登录"})
		return
	}

	ctx := c.Request.Context()
	var user model.User
	if err := s.data.DB.WithContext(ctx).First(&user, userID).Error; err != nil {
		c.JSON(404, gin.H{"code": 404, "message": "用户不存在"})
		return
	}

	c.JSON(200, UserInfo{
		ID:       user.ID,
		Email:    user.Email,
		Username: user.Name,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		Role:     user.Role,
		SpaceID:  user.SpaceID,
	})
}

// Logout 登出
func (s *AuthService) Logout(c *gin.Context) {
	// JWT无状态，客户端删除令牌即可
	// 可选：将令牌加入黑名单
	c.JSON(200, gin.H{"code": 200, "message": "登出成功"})
}

// UpdateProfile 更新用户资料
func (s *AuthService) UpdateProfile(c *gin.Context) {
	userID, ok := c.Get("user_id")
	if !ok {
		c.JSON(401, gin.H{"code": 401, "message": "未登录"})
		return
	}

	var req struct {
		Nickname string `json:"nickname"`
		Avatar   string `json:"avatar"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	ctx := c.Request.Context()
	updates := map[string]interface{}{}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}

	if len(updates) > 0 {
		if err := s.data.DB.WithContext(ctx).Model(&model.User{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
			c.JSON(500, gin.H{"code": 500, "message": "更新失败"})
			return
		}
	}

	c.JSON(200, gin.H{"code": 200, "message": "更新成功"})
}

// ChangePassword 修改密码
func (s *AuthService) ChangePassword(c *gin.Context) {
	userID, ok := c.Get("user_id")
	if !ok {
		c.JSON(401, gin.H{"code": 401, "message": "未登录"})
		return
	}

	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	ctx := c.Request.Context()
	var user model.User
	if err := s.data.DB.WithContext(ctx).First(&user, userID).Error; err != nil {
		c.JSON(404, gin.H{"code": 404, "message": "用户不存在"})
		return
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "原密码错误"})
		return
	}

	// 更新密码
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err := s.data.DB.WithContext(ctx).Model(&user).Update("password", string(hashedPassword)).Error; err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "修改密码失败"})
		return
	}

	c.JSON(200, gin.H{"code": 200, "message": "密码修改成功"})
}
