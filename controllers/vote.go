package controllers

import (
	"bluebell/dao/redis"
	"bluebell/logic"
	"bluebell/models"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

func PostVoteController() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 先把请求体解析到 p，拿到帖子 ID 和投票方向。
		p := new(models.ParamVoteData)
		if err := c.ShouldBindJSON(p); err != nil {
			validationErrors, ok := err.(validator.ValidationErrors)
			if !ok || trans == nil {
				// JSON 格式不对时直接结束，避免继续翻译或执行查询。
				ResponseError(c, CodeInvalidParam)
				return
			}

			messages := removeTopStruct(validationErrors.Translate(trans))
			ResponseErrorWithMsg(c, CodeInvalidParam, messages)
			return
		}

		// 作者身份来自 JWT 中间件保存的用户 ID。
		userID, err := GetCurrentUser(c)
		if err != nil {
			ResponseError(c, CodeNeedLogin)
			return
		}

		// 参数校验通过后，Direction 一定有值，可以用 * 取出投票方向。
		err = logic.VoteForPost(c.Request.Context(), userID, p.PostID, *p.Direction)
		switch {
		case errors.Is(err, redis.ErrPostTimeMissing):
			ResponseErrorWithMsg(c, CodeInvalidParam, "未找到帖子发布时间")
		case errors.Is(err, redis.ErrVoteTimeExpired):
			ResponseErrorWithMsg(c, CodeInvalidParam, "投票时间已过")
		case errors.Is(err, redis.ErrVoteRepeated):
			ResponseErrorWithMsg(c, CodeInvalidParam, "不允许重复投票")
		case err != nil:
			// Redis 的执行错误留在服务端日志中，便于定位失败原因。
			zap.L().Error("帖子投票失败", zap.Error(err))
			ResponseError(c, CodeServerBusy)
		default:
			// Redis 提交成功后，再向客户端返回成功。
			ResponseSuccess(c, nil)
		}
	}
}
