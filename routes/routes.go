// Package routes 创建 Gin 引擎并集中注册 HTTP 路由。
package routes

import (
	controller "bluebell/controllers"
	"bluebell/middlewares"
	"bluebell/settings"
	"bluebell/web"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"net/http"
	"time"

	_ "bluebell/docs"
	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Setup 使用调用方提供的日志器注册 HTTP 路由和中间件。
func Setup(log *zap.Logger, limits settings.LimitsConfig) *gin.Engine {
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
	// 首页和静态资源随程序打包，和 Swagger 共用根路由。
	web.Register(router)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	v1 := router.Group("/api/v1")

	// 给每条可写路由创建独立令牌桶，读请求不消耗令牌。
	limit := func(handler gin.HandlerFunc) []gin.HandlerFunc {
		if !limits.Enabled {
			return []gin.HandlerFunc{handler}
		}
		return []gin.HandlerFunc{middlewares.RateLimit(limits.Rate, limits.Burst), handler}
	}
	// 注册和登录先加入路由组，允许尚未取得 JWT 的客户端访问。
	//注册
	v1.POST("/signup", limit(controller.SignUpHandler(log))...)
	//登录
	v1.POST("/login", limit(controller.LoginHandler())...)

	// 社区和帖子允许游客浏览，写入操作需要 JWT。
	v1.GET("/community", controller.CommunityHandler)
	v1.GET("/community/:id", controller.CommunityDetailHandler)
	v1.GET("/post/:id", controller.GetPostDetailHandler())
	v1.GET("/posts", controller.GetPostListHandler())
	v1.GET("/posts2", controller.GetPostListHandler2())

	// 从这里开始注册的 v1 路由会先校验 JWT。
	v1.Use(middlewares.JWTAuthMiddleware())

	{
		//创建帖子
		v1.POST("/post", limit(controller.CreatePostHandler())...)
		//投票
		v1.POST("/vote", limit(controller.PostVoteController())...)
	}

	// 健康检查验证 HTTP 服务可以响应，测试也通过该路由检查在途请求。
	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})
	// 404
	router.NoRoute(func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{
			"msg": "404",
		})
	})

	return router
}
