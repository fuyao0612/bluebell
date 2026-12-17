package controllers

import (
	"bluebell/logic"
	"bluebell/models"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func CreatePostHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1.获取参数和参数校验
		p := new(models.Post)
		if err := c.ShouldBindJSON(p); err != nil {
			ResponseError(c, CodeInvalidParam)
			return
		}

		//从c中获取用户id
		userID, err := GetCurrentUser(c)
		if err != nil {
			ResponseError(c, CodeNeedLogin)
		}
		p.AuthorID = userID

		// 2.创建帖子
		if err := logic.CreatePost(p); err != nil {
			zap.L().Error("logic.CreatePost(p) failed", zap.Error(err))
			ResponseError(c, CodeServerBusy)
			return
		}
		//3.返回响应
		ResponseSuccess(c, nil)
	}
}
