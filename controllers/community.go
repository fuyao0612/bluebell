package controllers

import (
	"errors"
	"strconv"

	"bluebell/dao/mysql"
	"bluebell/logic"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CommunityHandler 返回社区列表，每条记录包含社区 ID 和名称。
// @Summary 查询社区列表
// @Tags 社区
// @Produce json
// @Success 200 {object} ResponseData{data=[]models.Community}
// @Router /community [get]
func CommunityHandler(c *gin.Context) {
	data, err := logic.GetCommunityList(c.Request.Context())
	if err != nil {
		zap.L().Error("查询社区列表失败", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, data)
}

// CommunityDetailHandler 根据 URL 路径中的社区 ID 返回一条详情。
// @Summary 查询社区详情
// @Tags 社区
// @Produce json
// @Param id path int true "社区 ID"
// @Success 200 {object} ResponseData{data=models.CommunityDetail}
// @Router /community/{id} [get]
func CommunityDetailHandler(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		ResponseError(c, CodeInvalidParam)
		return
	}
	data, err := logic.CommunityDetailList(c.Request.Context(), id)
	if errors.Is(err, mysql.ErrCommunityNotExist) {
		ResponseError(c, CodeCommunityNotExist)
		return
	}
	if err != nil {
		zap.L().Error("查询社区详情失败", zap.Int64("community_id", id), zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, data)
}
