package controllers

import (
	"bluebell/logic"
	"bluebell/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 处理注册请求的函数
func SignUpHandler(c *gin.Context) {
	//1.获取参数和参数校验
	p := new(models.ParamSignUp)
	if err := c.ShouldBindJSON(p); err != nil {
		zap.L().Error("SignUp with inbalid param", zap.Error(err))
		c.JSON(http.StatusOK, gin.H{
			"msg": bindingErrorMessage(err),
		})
		return
	}
	// //详细业务规则校验
	// if len(p.Username) == 0 || len(p.Password) == 0 || len(p.RePassword) == 0 || p.RePassword != p.Password {
	// 	zap.L().Error("SignUp with inbalid param")
	// 	c.JSON(http.StatusOK, gin.H{
	// 		"msg": "请求参数有误",
	// 	})
	// 	return
	// }
	//2.业务处理
	logic.SignUp(p)
	//3.返回响应
	c.JSON(http.StatusOK, gin.H{
		"msg": "success",
	})
}

// 处理登录请求函数
func LoginHandler(c *gin.Context) {
	//1.获取请求参数校验
	p := new(models.ParamLogin)
	if err := c.ShouldBindJSON(p); err != nil {
		zap.L().Error("Login with inbalid param", zap.Error(err))
		c.JSON(http.StatusOK, gin.H{
			"msg": bindingErrorMessage(err),
		})
		return
	}
	//2.业务逻辑处理
	//3.返回响应
}
