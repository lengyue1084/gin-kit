package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lengyue1084/gin-kit/pkg/jwt"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

const (
	// AuthorizationHeader Authorization header key
	AuthorizationHeader = "Authorization"
	// BearerPrefix Bearer token prefix
	BearerPrefix = "Bearer "
	// UserIDKey context key for user ID
	UserIDKey = "user_id"
	// UserEmailKey context key for user email
	UserEmailKey = "user_email"
	// UserRoleKey context key for user role
	UserRoleKey = "user_role"
	// SpaceIDKey context key for space ID
	SpaceIDKey = "space_id"
)

// JWTAuth JWT认证中间件
type JWTAuth struct {
	jwtService *jwt.Service
	log        *logger.Logger
	excludes    map[string]bool // 不需要认证的路径
}

// NewJWTAuth 创建JWT认证中间件
func NewJWTAuth(jwtService *jwt.Service, log *logger.Logger) *JWTAuth {
	return &JWTAuth{
		jwtService: jwtService,
		log:        log,
		excludes: map[string]bool{
			"/health":               true,
			"/ping":                 true,
			"/passport/web/email/register": true,
			"/passport/web/email/login":    true,
		},
	}
}

// AddExcludes 添加不需要认证的路径
func (m *JWTAuth) AddExcludes(paths ...string) {
	for _, p := range paths {
		m.excludes[p] = true
	}
}

// Handler 返回gin中间件处理函数
func (m *JWTAuth) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查是否在排除列表中
		if m.excludes[c.Request.URL.Path] {
			c.Next()
			return
		}

		// 从请求头获取token
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "未登录，请先登录",
			})
			return
		}

		// 检查Bearer前缀
		if !strings.HasPrefix(authHeader, BearerPrefix) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "token格式错误",
			})
			return
		}

		tokenString := strings.TrimPrefix(authHeader, BearerPrefix)

		// 验证token
		claims, err := m.jwtService.ValidateToken(tokenString)
		if err != nil {
			m.log.Warnf("JWT validation failed: %v", err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "token已过期或无效",
			})
			return
		}

		// 将用户信息存入context
		c.Set(UserIDKey, claims.UserID)
		c.Set(UserEmailKey, claims.Email)
		c.Set(UserRoleKey, claims.Role)
		c.Set(SpaceIDKey, claims.SpaceID)

		c.Next()
	}
}

// OptionalAuth 可选认证中间件（不强制要求登录）
type OptionalAuth struct {
	jwtService *jwt.Service
	log        *logger.Logger
}

// NewOptionalAuth 创建可选认证中间件
func NewOptionalAuth(jwtService *jwt.Service, log *logger.Logger) *OptionalAuth {
	return &OptionalAuth{
		jwtService: jwtService,
		log:        log,
	}
}

// Handler 返回gin中间件处理函数
func (m *OptionalAuth) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			c.Next()
			return
		}

		if !strings.HasPrefix(authHeader, BearerPrefix) {
			c.Next()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, BearerPrefix)
		claims, err := m.jwtService.ValidateToken(tokenString)
		if err != nil {
			c.Next()
			return
		}

		c.Set(UserIDKey, claims.UserID)
		c.Set(UserEmailKey, claims.Email)
		c.Set(UserRoleKey, claims.Role)
		c.Set(SpaceIDKey, claims.SpaceID)

		c.Next()
	}
}

// AdminAuth 管理员权限中间件
func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get(UserRoleKey)
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "未登录",
			})
			return
		}

		if role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "需要管理员权限",
			})
			return
		}

		c.Next()
	}
}

// GetUserID 获取当前用户ID
func GetUserID(c *gin.Context) int64 {
	if id, exists := c.Get(UserIDKey); exists {
		return id.(int64)
	}
	return 0
}

// GetUserEmail 获取当前用户邮箱
func GetUserEmail(c *gin.Context) string {
	if email, exists := c.Get(UserEmailKey); exists {
		return email.(string)
	}
	return ""
}

// GetUserRole 获取当前用户角色
func GetUserRole(c *gin.Context) string {
	if role, exists := c.Get(UserRoleKey); exists {
		return role.(string)
	}
	return ""
}

// GetSpaceID 获取当前工作空间ID
func GetSpaceID(c *gin.Context) int64 {
	if id, exists := c.Get(SpaceIDKey); exists {
		return id.(int64)
	}
	return 0
}
