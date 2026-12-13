// Package controllers 将 HTTP 请求转换为业务调用，并负责返回 JSON 响应。
package controllers

import (
	"errors"
	"net/http"

	"bluebell/logic"
	"bluebell/models"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// SignUpHandler 将共享连接池绑定到注册处理器。
func SignUpHandler(db *sqlx.DB, log *zap.Logger) gin.HandlerFunc {
	// 外层函数在注册路由时接收连接池，内层函数在每次请求到达时由 Gin 调用。
	return func(c *gin.Context) {
		// 将 JSON 请求体绑定到注册参数，并执行 binding 标签声明的规则。
		p := new(models.ParamSignUp)
		if err := c.ShouldBindJSON(p); err != nil {
			zap.L().Error("SignUp with invalid param", zap.Error(err))
			// 格式错误返回通用提示，字段校验失败返回按字段组织的中文提示。
			c.JSON(http.StatusOK, gin.H{
				"msg": bindingErrorMessage(err),
			})
			return
		}
		// 将本次请求的上下文传给数据库操作，以便请求取消时终止等待。
		if err := logic.SignUp(c.Request.Context(), db, p); err != nil {
			switch {
			case errors.Is(err, logic.ErrUserExists):
				c.JSON(http.StatusConflict, gin.H{"msg": "用户已存在"})
			case errors.Is(err, bcrypt.ErrPasswordTooLong):
				c.JSON(http.StatusBadRequest, gin.H{"msg": "密码不能超过 72 字节"})
			default:
				log.Error("注册失败",
					zap.String("path", c.FullPath()),
					zap.Error(err),
				)
				c.JSON(http.StatusInternalServerError, gin.H{"msg": "注册失败"})
			}
			return
		}
		// 只有业务层确认写入成功后，才向客户端返回 success。
		c.JSON(http.StatusOK, gin.H{
			"msg": "success",
		})
	}
}

// LoginHandler 读取并绑定登录参数。登录认证仍待实现。
func LoginHandler(db *sqlx.DB, log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1.获取参数请求及参数校验
		p := new(models.ParamLogin)
		if err := c.ShouldBindJSON(p); err != nil {
			// 参数有误,直接返回响应
			zap.L().Error("Login with invalid param", zap.Error(err))
			// 格式错误返回通用提示，字段校验失败返回按字段组织的中文提示。
			c.JSON(http.StatusOK, gin.H{
				"msg": bindingErrorMessage(err),
			})
			return
		}
		// 2.业务逻辑处理
		if err := logic.Login(c.Request.Context(), db, p); err != nil {
			zap.L().Error("Login with invalid param", zap.Error(err))
			c.JSON(http.StatusOK, gin.H{
				"msg": "用户名或密码错误",
			})
			return
		}
		// 3.返回响应
		c.JSON(http.StatusOK, gin.H{
			"msg": "登陆成功",
		})
		return
	}
}
