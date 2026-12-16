// Package controllers 将 HTTP 请求转换为业务调用，并负责返回 JSON 响应。
package controllers

import (
	"bluebell/dao/mysql"
	"bluebell/logic"
	"bluebell/models"
	"errors"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// SignUpHandler 创建复用应用日志器的注册处理器。
func SignUpHandler(log *zap.Logger) gin.HandlerFunc {
	// 外层函数在注册路由时保存日志器，Gin 在每次请求到达时调用内层函数。
	return func(c *gin.Context) {
		// 将 JSON 请求体绑定到注册参数，并执行 binding 标签声明的规则。
		p := new(models.ParamSignUp)
		if err := c.ShouldBindJSON(p); err != nil {
			zap.L().Error("SignUp with invalid param", zap.Error(err))
			// 格式错误返回通用提示，字段校验失败返回按字段组织的中文提示。
			ResponseError(c, CodeInvalidParam)
			return
		}
		// 将本次请求的上下文传给数据库操作，以便请求取消时终止等待。
		if err := logic.SignUp(c.Request.Context(), p); err != nil {
			switch {
			//用户名已存在
			case errors.Is(err, mysql.ErrUserExists):
				ResponseError(c, CodeUserExist)
			//密码格式错误
			case errors.Is(err, bcrypt.ErrPasswordTooLong):
				ResponseErrorWithMsg(c, CodeInvalidParam, "密码不能超过 72 字节")
			default:
				log.Error("注册失败",
					zap.String("path", c.FullPath()),
					zap.Error(err),
				)
				ResponseError(c, CodeServerBusy)
			}
			return
		}
		// 只有业务层确认写入成功后，才向客户端返回 success。
		ResponseSuccess(c, CodeSuccess)
	}
}

// LoginHandler 创建用于校验登录参数并返回 JWT 的处理器。
func LoginHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1.获取参数请求及参数校验
		p := new(models.ParamLogin)
		if err := c.ShouldBindJSON(p); err != nil {
			// 参数有误,直接返回响应
			zap.L().Error("Login with invalid param", zap.Error(err))
			// 格式错误返回通用提示，字段校验失败返回按字段组织的中文提示。
			ResponseError(c, CodeUserExist)
			return
		}
		// 2.业务逻辑处理
		token, err := logic.Login(c.Request.Context(), p)
		if err != nil {
			zap.L().Error("Login with invalid param", zap.Error(err))
			ResponseError(c, CodeInvalidPassword)
			return
		}
		// 3.返回响应
		ResponseSuccess(c, token)
		return
	}
}
