package middlewares

import (
	controller "bluebell/controllers"
	"bluebell/pkg/jwt"
	"github.com/gin-gonic/gin"
	"strings"
)

func JWTAuthMiddleware() func(c *gin.Context) {
	return func(c *gin.Context) {
		// 暂定Token放在Header的Authorization中,并使用Bearer开头
		//Authorization: Bearer xxxx.xxx.xxx
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			controller.ResponseError(c, controller.CodeNeedLogin)
			c.Abort()
			return
		}
		//按空格分割
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			controller.ResponseError(c, controller.CodeInvalidToken)
			c.Abort()
			return
		}
		//parts[1]是获取到的tokenString,使用定义好的JWT解析
		mc, err := jwt.ParseToken(parts[1])
		if err != nil {
			controller.ResponseError(c, controller.CodeInvalidToken)
			c.Abort()
			return
		}
		// 将用户 ID 放入请求上下文，后续处理器可通过 GetCurrentUser 读取。
		c.Set(controller.CtxUserIDKey, mc.UserID)
		c.Next()
	}
}
