// Package routes 创建 Gin 引擎并集中注册 HTTP 路由。
package routes

import (
	controller "bluebell/controllers"
	"bluebell/middlewares"
	"net/http"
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
	router.GET("/ping", middlewares.JWTAuthMiddleware(), func(c *gin.Context) {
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
