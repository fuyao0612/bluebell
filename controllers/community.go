package controllers

import (
	"bluebell/logic"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"strconv"
)

// CommunityHandler 返回社区列表，每条记录只包含社区 ID 和名称。
func CommunityHandler(c *gin.Context) {
	data, err := logic.GetCommunityList()
	if err != nil {
		zap.L().Error("logic.GetCommunityList() failed", zap.Error(err))
		// 底层错误记入日志，客户端收到统一的服务错误。
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, data)
}

// CommunityDetailHandler 根据 URL 路径中的社区 ID 返回一条详情。
func CommunityDetailHandler(c *gin.Context) {
	// 路由 /community/:id 匹配到的 id 是字符串，例如 /community/1 中的 "1"。
	communityID := c.Param("id")
	// 转为十进制 int64，解析失败时直接返回参数错误。
	id, err := strconv.ParseInt(communityID, 10, 64)
	if err != nil {
		ResponseError(c, CodeInvalidParam)
		return
	}
	// 业务层使用解析出来的 ID 查询单条记录。
	data, err := logic.CommunityDetailList(id)
	if err != nil {
		zap.L().Error("logic.GetCommunityList() failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, data)
}
