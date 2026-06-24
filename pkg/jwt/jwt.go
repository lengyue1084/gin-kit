package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// JWT配置
type Config struct {
	SecretKey     string // 密钥
	Issuer        string // 发行者
	Audience      string // 受众
	Expiration    int64  // 过期时间(秒)
	RefreshExpiry int64  // 刷新令牌过期时间(秒)
}

// Claims JWT声明
type Claims struct {
	UserID    int64  `json:"user_id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	SpaceID   int64  `json:"space_id"`
	jwt.RegisteredClaims
}

// Service JWT服务
type Service struct {
	config *Config
	log    *logger.Logger
}

// NewService 创建JWT服务
func NewService(config *Config, log *logger.Logger) *Service {
	if config.Expiration == 0 {
		config.Expiration = 3600 // 默认1小时
	}
	if config.RefreshExpiry == 0 {
		config.RefreshExpiry = 86400 * 7 // 默认7天
	}
	return &Service{config: config, log: log}
}

// GenerateToken 生成JWT令牌
func (s *Service) GenerateToken(userID int64, email, role string, spaceID int64) (string, error) {
	expirationTime := time.Now().Add(time.Duration(s.config.Expiration) * time.Second)

	claims := &Claims{
		UserID:  userID,
		Email:   email,
		Role:    role,
		SpaceID: spaceID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    s.config.Issuer,
			Audience:  jwt.ClaimStrings{s.config.Audience},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.config.SecretKey))
	if err != nil {
		s.log.Errorf("failed to sign token: %v", err)
		return "", err
	}

	return tokenString, nil
}

// GenerateRefreshToken 生成刷新令牌
func (s *Service) GenerateRefreshToken(userID int64) (string, error) {
	expirationTime := time.Now().Add(time.Duration(s.config.RefreshExpiry) * time.Second)

	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    s.config.Issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.config.SecretKey))
	if err != nil {
		s.log.Errorf("failed to sign refresh token: %v", err)
		return "", err
	}

	return tokenString, nil
}

// ValidateToken 验证JWT令牌
func (s *Service) ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.config.SecretKey), nil
	})

	if err != nil {
		s.log.Errorf("failed to parse token: %v", err)
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// RefreshToken 刷新令牌
func (s *Service) RefreshToken(refreshToken string) (string, string, error) {
	claims, err := s.ValidateToken(refreshToken)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}

	// 生成新的访问令牌和刷新令牌
	accessToken, err := s.GenerateToken(claims.UserID, claims.Email, claims.Role, claims.SpaceID)
	if err != nil {
		return "", "", err
	}

	newRefreshToken, err := s.GenerateRefreshToken(claims.UserID)
	if err != nil {
		return "", "", err
	}

	return accessToken, newRefreshToken, nil
}

// GetUserIDFromToken 从令牌中获取用户ID
func (s *Service) GetUserIDFromToken(tokenString string) (int64, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return 0, err
	}
	return claims.UserID, nil
}
