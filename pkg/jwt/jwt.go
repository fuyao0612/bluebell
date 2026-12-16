package jwt

import (
	"errors"
	"github.com/dgrijalva/jwt-go"
	"time"
)

var mySecret = []byte("fuyao0612")

type MyClaims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	jwt.StandardClaims
}

// tokenExpireDuration 由应用启动时注入，签发时用它计算过期时间。
var tokenExpireDuration time.Duration

// Init 保存配置提供的 JWT 有效期，并拒绝非正值。
func Init(expire time.Duration) error {
	if expire <= 0 {
		return errors.New("JWT 有效期必须大于 0")
	}
	tokenExpireDuration = expire
	return nil
}

// GenToken 为已通过凭据验证的用户签发 JWT。
func GenToken(userID int64) (string, error) {
	// 创建一个我们自声明的数据
	c := MyClaims{
		userID,
		"username",
		jwt.StandardClaims{
			ExpiresAt: time.Now().Add(tokenExpireDuration).Unix(), //过期时间
			Issuer:    "fuyao",                                    //签发人
		},
	}
	//使用指定的签名方法创建签名对象
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	//使用指定的secret签名并获得完整的编码后的字符串token
	return token.SignedString(mySecret)
}

// ParseToken 解析jwt
func ParseToken(tokenString string) (*MyClaims, error) {
	var mc = new(MyClaims)
	token, err := jwt.ParseWithClaims(tokenString, mc, func(token *jwt.Token) (interface{}, error) {
		return mySecret, nil
	})
	if err != nil {
		return nil, err
	}
	//校验token
	if token.Valid {
		return mc, nil
	}
	return nil, errors.New("invalid token")
}
