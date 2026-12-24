// Package controllers 将 HTTP 请求转换为业务调用，并负责返回 JSON 响应。
package controllers

import (
	"bluebell/dao/mysql"
	"bluebell/logic"
	"bluebell/models"
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// SignUpHandler 创建复用应用日志器的注册处理器。
// @Summary 注册账号
// @Tags 账号
// @Accept json
// @Produce json
// @Param account body models.ParamSignUp true "注册表单"
// @Success 200 {object} ResponseData
// @Router /signup [post]
func SignUpHandler(log *zap.Logger) gin.HandlerFunc {
	// 外层函数在注册路由时保存日志器，Gin 在每次请求到达时调用内层函数。
	return func(c *gin.Context) {
		// 将 JSON 请求体绑定到注册参数，并执行 binding 标签声明的规则。
		p := new(models.ParamSignUp)
		if err := c.ShouldBindJSON(p); err != nil {
			respondAuthBindingError(c, err)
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
// @Summary 登录并取得 JWT
// @Tags 账号
// @Accept json
// @Produce json
// @Param account body models.ParamLogin true "登录表单"
// @Success 200 {object} ResponseData{data=string}
// @Router /login [post]
func LoginHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1.获取参数请求及参数校验
		p := new(models.ParamLogin)
		if err := c.ShouldBindJSON(p); err != nil {
			respondAuthBindingError(c, err)
			return
		}
		// 2.业务逻辑处理
		token, err := logic.Login(c.Request.Context(), p)
		if errors.Is(err, mysql.ErrUserNotExist) || errors.Is(err, mysql.ErrUserInvalidPassword) {
			ResponseError(c, CodeInvalidPassword)
			return
		}
		if err != nil {
			zap.L().Error("登录失败", zap.Error(err))
			ResponseError(c, CodeServerBusy)
			return
		}
		// 3.返回响应
		ResponseSuccess(c, token)
	}
}

// respondAuthBindingError 将字段规则错误翻译为中文并保留字段名。
func respondAuthBindingError(c *gin.Context, err error) {
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) && trans != nil {
		ResponseErrorWithMsg(c, CodeInvalidParam, removeTopStruct(validationErrors.Translate(trans)))
		return
	}
	ResponseError(c, CodeInvalidParam)
}
