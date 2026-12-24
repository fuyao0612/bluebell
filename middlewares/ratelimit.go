package middlewares

import (
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimit 为一条路由创建共享的令牌桶。初始容量为 burst，之后每秒补 rate 个令牌。
func RateLimit(rate, burst int) gin.HandlerFunc {
	var mu sync.Mutex
	tokens := float64(burst)
	last := time.Now()
	return func(c *gin.Context) {
		// 只在更新令牌时持锁，放行后下游请求可以继续并发执行。
		mu.Lock()
		now := time.Now()
		tokens = math.Min(float64(burst), tokens+now.Sub(last).Seconds()*float64(rate))
		last = now
		allowed := tokens >= 1
		if allowed {
			tokens--
		}
		mu.Unlock()

		if !allowed {
			c.Header("Retry-After", "1")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code": 1429,
				"msg":  "请求过于频繁，请稍后再试",
			})
			return
		}
		c.Next()
	}
}
