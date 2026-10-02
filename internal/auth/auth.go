// Package auth 本地账号认证：密码哈希与自签 JWT
package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strconv"
	"time"

	"jenken827.com/jenken827/money-tracker/internal/llog"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

// 默认 token 有效期（30 天）
const defaultExpireHours = 720

// Claims 自定义 JWT 声明
type Claims struct {
	UserID   uint32 `json:"uid"`
	Username string `json:"username"`
	// Ver 签发时的 users.token_version；与库中当前值不一致即视为失效
	Ver uint32 `json:"ver"`
	jwt.RegisteredClaims
}

var (
	signingKey []byte
	expire     = time.Duration(defaultExpireHours) * time.Hour
)

// Init 初始化签名密钥与 token 有效期
//
// secret 留空时随机生成：不会退化成弱默认密钥，但重启后旧 token 全部失效。
func Init(secret string, expireHours int) {
	if secret == "" {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			panic(err)
		}
		secret = base64.RawURLEncoding.EncodeToString(buf)
		llog.L().Warn("auth.jwt_secret 未配置，已随机生成；服务重启后旧 token 将失效")
	}
	signingKey = []byte(secret)

	expire = time.Duration(defaultExpireHours) * time.Hour
	if expireHours > 0 {
		expire = time.Duration(expireHours) * time.Hour
	}
}

// HashPassword 生成密码哈希（bcrypt）
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword 校验密码与哈希是否匹配
func VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// GenerateToken 签发 access token，同时返回过期时间（Unix 秒）
//
// tokenVersion 取自 users.token_version，用于在改密码/重置密码后让旧 token 失效。
func GenerateToken(userID uint32, username string, tokenVersion uint32) (string, int64, error) {
	now := time.Now()
	expiresAt := now.Add(expire)

	claims := &Claims{
		UserID:   userID,
		Username: username,
		Ver:      tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(userID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(signingKey)
	if err != nil {
		return "", 0, err
	}
	return signed, expiresAt.Unix(), nil
}

// ParseToken 解析并校验 access token
func ParseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return signingKey, nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	if claims.UserID == 0 {
		return nil, errors.New("invalid token claims")
	}
	return claims, nil
}
