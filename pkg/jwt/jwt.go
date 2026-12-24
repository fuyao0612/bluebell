package jwt

import (
	"crypto/rand"
	"errors"
	"time"

	"github.com/dgrijalva/jwt-go"
)

const issuer = "bluebell"

// MyClaims 记录认证通过的应用用户 ID 和标准 JWT 字段。
type MyClaims struct {
	UserID int64 `json:"user_id,string"`
	jwt.StandardClaims
}

var (
	signingKey          []byte
	tokenExpireDuration time.Duration
)

// Init 读取签名密钥。开发环境未配置时，为本次进程生成随机密钥。
func Init(expire time.Duration, secret string, production bool) error {
	if expire <= 0 {
		return errors.New("JWT 有效期必须大于 0")
	}
	if secret == "" && !production {
		signingKey = make([]byte, 32)
		if _, err := rand.Read(signingKey); err != nil {
			return err
		}
	} else {
		if len(secret) < 32 {
			return errors.New("APP_JWT_SECRET 至少需要 32 字节")
		}
		signingKey = []byte(secret)
	}
	tokenExpireDuration = expire
	return nil
}

// GenToken 为凭据有效的用户签发带有有效期的令牌。
func GenToken(userID int64) (string, error) {
	claims := MyClaims{
		UserID: userID,
		StandardClaims: jwt.StandardClaims{
			Issuer: issuer, ExpiresAt: time.Now().Add(tokenExpireDuration).Unix(),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(signingKey)
}

// ParseToken 验证签名、过期时间和签发者后，返回当前用户身份。
func ParseToken(tokenString string) (*MyClaims, error) {
	claims := new(MyClaims)
	parser := jwt.Parser{ValidMethods: []string{jwt.SigningMethodHS256.Alg()}}
	token, err := parser.ParseWithClaims(tokenString, claims, func(*jwt.Token) (interface{}, error) {
		return signingKey, nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid || claims.UserID <= 0 || claims.ExpiresAt == 0 || claims.Issuer != issuer {
		return nil, errors.New("令牌声明无效")
	}
	return claims, nil
}
