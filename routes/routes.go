// Package routes 创建 Gin 引擎并集中注册 HTTP 路由。
package routes

import (
	controller "bluebell/controllers"
	"bluebell/pkg/jwt"
	"net/http"
	"strings"
	"time"

	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

// Setup 使用调用方提供的日志器和 MySQL 连接池创建 HTTP 路由。
func Setup(log *zap.Logger, db *sqlx.DB) *gin.Engine {
	// 在处理请求前注册中文翻译，初始化失败时由处理函数返回通用提示。
	if err := controller.InitValidator(); err != nil {
		log.Error("初始化参数校验翻译器失败", zap.Error(err))
	}
	router := gin.New()

	// 当前服务直接接收请求。部署在反向代理后，应配置实际可信的代理地址。
	// nil 让 Gin 使用连接的对端地址，避免错误信任客户端自带的转发头。
	// nil 表示不信任任何代理，当前参数无需解析 CIDR，因此这里忽略返回错误。
	_ = router.SetTrustedProxies(nil)

	// 请求日志包在恢复中间件外层，以便在恢复 panic 后记录最终响应状态。
	// RFC3339 和 UTC 参数用于请求附带的时间字段。
	// Use 将中间件挂到引擎，在注册的路由上按传入顺序执行。
	router.Use(
		// 第一个中间件记录请求结果。RFC3339 控制附加时间字段的格式，true 表示用 UTC。
		ginzap.Ginzap(log, time.RFC3339, true),
		// 第二个中间件捕获处理器的 panic 并记录错误。true 表示在恢复日志中附上堆栈。
		ginzap.RecoveryWithZap(log, true),
	)

	// 健康检查验证 HTTP 服务可以响应，测试也通过该路由检查在途请求。
	router.GET("/ping", JWTAuthMiddleware(), func(c *gin.Context) {
		// 判断请求头是否有 有效的jwt
		c.String(http.StatusOK, "pong")
	})

	// 路由注册时将连接池交给注册处理器，请求到达后再执行业务逻辑。
	router.POST("/signup", controller.SignUpHandler(db, log))

	// 登录
	router.POST("/login", controller.LoginHandler(db))

	// 404
	router.NoRoute(func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{
			"msg": "404",
		})
	})

	return router
}

func JWTAuthMiddleware() func(c *gin.Context) {
	return func(c *gin.Context) {
		// 暂定Token放在Header的Authorization中,并使用Bearer开头
		//Authorization: Bearer xxxx.xxx.xxx
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusOK, gin.H{
				"code": 2003,
				"msg":  "请求头中auth为空",
			})
			c.Abort()
			return
		}
		//按空格分割
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusOK, gin.H{
				"code": 2004,
				"msg":  "请求头中auth格式有误",
			})
			c.Abort()
			return
		}
		//parts[1]是获取到的tokenString,使用定义好的JWT解析
		mc, err := jwt.ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"code": 2005,
				"msg":  "无效的Token",
			})
			c.Abort()
			return
		}
		//把当前请求的userID保存在上下文c上
		c.Set("userID", mc.UserID)
		c.Next() //后续的处理函数可以通过用c.Get("username")获取当前用户信息
	}
}
