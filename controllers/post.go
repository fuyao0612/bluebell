package controllers

import (
	"bluebell/logic"
	"bluebell/models"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"strconv"
)

// CreatePostHandler 创建帖子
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
			return
		}
		p.AuthorID = userID

		// 2.创建帖子
		// 从 Gin 的 c 取出这次 HTTP 请求的标准库 context。
		// 业务层会把它继续交给 Redis DAO，用于这一次登记操作。
		ctx := c.Request.Context()

		// 调用业务层生成帖子 ID，并依次写入 MySQL 和 Redis。
		if err := logic.CreatePost(ctx, p); err != nil {
			zap.L().Error("创建帖子失败", zap.Error(err))
			ResponseError(c, CodeServerBusy)
			return
		}
		//3.返回响应
		ResponseSuccess(c, nil)
	}
}

// GetPostDetailHandler 获取帖子详情
func GetPostDetailHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		//1.获取参数和参数校验
		postID := c.Param("id")
		id, err := strconv.ParseInt(postID, 10, 64)
		if err != nil {
			ResponseError(c, CodeInvalidParam)
			return
		}

		//2.查询帖子
		data, err := logic.GetPostDetail(id)
		if err != nil {
			zap.L().Error("logic.GetPostDetail(id)  failed", zap.Error(err))
			ResponseError(c, CodeServerBusy)
			return
		}

		//3.返回响应
		ResponseSuccess(c, data)
	}
}

// GetPostListHandler 获取帖子列表接口
func GetPostListHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		//获取数据
		page, err := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
		if err != nil {
			ResponseError(c, CodeInvalidParam)
			return
		}

		pageSize, err := strconv.ParseInt(c.DefaultQuery("page_size", "10"), 10, 64)
		if err != nil {
			ResponseError(c, CodeInvalidParam)
			return
		}

		data, err := logic.GetPostList(page, pageSize)
		if err != nil {
			zap.L().Error("logic.GetPostDetail(id)  failed", zap.Error(err))
			ResponseError(c, CodeServerBusy)
			return
		}
		//返回响应
		ResponseSuccess(c, data)
	}
}

// GetPostListHandler2 升级版获取帖子列表接口
// 根据前端传来的参数(时间或者分数排序)动态获取帖子列表
// 1.获取参数
// 2.去redis查询id列表
// 3.根据id去数据库获取帖子详细信息
func GetPostListHandler2() gin.HandlerFunc {
	//GET请求参数:/api/v1/post2?page=1&size=10&order=time
	return func(c *gin.Context) {
		//获取数据
		page, err := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
		if err != nil {
			ResponseError(c, CodeInvalidParam)
			return
		}
		pageSize, err := strconv.ParseInt(c.DefaultQuery("page_size", "10"), 10, 64)
		if err != nil {
			ResponseError(c, CodeInvalidParam)
			return
		}
		order := c.DefaultQuery("order", "time")
		// 只允许按发布时间或热度排序。
		if order != "time" && order != "score" {
			ResponseErrorWithMsg(c, CodeInvalidParam, "order 只能是 time 或 score")
			return
		}

		data, err := logic.GetPostList2(c, page, pageSize, order)
		if err != nil {
			zap.L().Error("logic.GetPostDetail(id)  failed", zap.Error(err))
			ResponseError(c, CodeServerBusy)
			return
		}
		//返回响应
		ResponseSuccess(c, data)
	}
}
