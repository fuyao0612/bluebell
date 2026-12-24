package controllers

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"bluebell/dao/mysql"
	"bluebell/logic"
	"bluebell/models"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CreatePostHandler 读取发帖参数，使用当前登录用户作为作者。
// @Summary 创建帖子
// @Tags 帖子
// @Accept json
// @Produce json
// @Param post body models.ParamCreatePost true "帖子"
// @Security BearerAuth
// @Success 200 {object} ResponseData{data=string}
// @Router /post [post]
func CreatePostHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input models.ParamCreatePost
		if err := c.ShouldBindJSON(&input); err != nil {
			ResponseError(c, CodeInvalidParam)
			return
		}
		input.Title = strings.TrimSpace(input.Title)
		input.Content = strings.TrimSpace(input.Content)
		if input.Title == "" || input.Content == "" {
			ResponseErrorWithMsg(c, CodeInvalidParam, "标题和正文不能为空")
			return
		}
		userID, err := GetCurrentUser(c)
		if err != nil {
			ResponseError(c, CodeNeedLogin)
			return
		}

		post := &models.Post{
			AuthorID: userID, CommunityID: input.CommunityID, Title: input.Title, Content: input.Content,
		}
		err = logic.CreatePost(c.Request.Context(), post)
		if errors.Is(err, mysql.ErrCommunityNotExist) {
			ResponseError(c, CodeCommunityNotExist)
			return
		}
		if err != nil {
			zap.L().Error("创建帖子失败", zap.Error(err))
			ResponseError(c, CodeServerBusy)
			return
		}
		// 返回字符串形式的帖子 ID，前端可以直接跳转至详情页。
		ResponseSuccess(c, strconv.FormatInt(post.ID, 10))
	}
}

// GetPostDetailHandler 返回正文、作者、社区与赞成票数。
// @Summary 查询帖子详情
// @Tags 帖子
// @Produce json
// @Param id path string true "帖子 ID"
// @Success 200 {object} ResponseData{data=models.PostDetail}
// @Router /post/{id} [get]
func GetPostDetailHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id < 1 {
			ResponseError(c, CodeInvalidParam)
			return
		}
		data, err := logic.GetPostDetail(c.Request.Context(), id)
		if errors.Is(err, mysql.ErrPostNotExist) {
			ResponseError(c, CodePostNotExist)
			return
		}
		if err != nil {
			zap.L().Error("查询帖子详情失败", zap.Int64("post_id", id), zap.Error(err))
			ResponseError(c, CodeServerBusy)
			return
		}
		ResponseSuccess(c, data)
	}
}

// GetPostListHandler 保留按 MySQL 发布时间分页的列表接口。
// @Summary 查询发布时间列表
// @Tags 帖子
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页条数" default(10)
// @Success 200 {object} ResponseData{data=[]models.PostDetail}
// @Router /posts [get]
func GetPostListHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		page, pageSize, ok := getPostPage(c)
		if !ok {
			return
		}
		data, err := logic.GetPostList(c.Request.Context(), page, pageSize)
		if err != nil {
			zap.L().Error("查询发布时间列表失败", zap.Error(err))
			ResponseError(c, CodeServerBusy)
			return
		}
		ResponseSuccess(c, data)
	}
}

// GetPostListHandler2 按社区筛选，并从 Redis 选择时间榜或热度榜。
// @Summary 查询排序帖子列表
// @Description 可选社区筛选，按发布时间或热度降序分页
// @Tags 帖子
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页条数" default(10)
// @Param community_id query int false "所属社区 ID，省略时查询全站"
// @Param order query string false "排序方式" Enums(time, score) default(time)
// @Success 200 {object} ResponseData{data=[]models.PostDetail}
// @Router /posts2 [get]
func GetPostListHandler2() gin.HandlerFunc {
	return func(c *gin.Context) {
		page, pageSize, ok := getPostPage(c)
		if !ok {
			return
		}
		order := c.DefaultQuery("order", "time")
		if order != "time" && order != "score" {
			ResponseErrorWithMsg(c, CodeInvalidParam, "order 只能是 time 或 score")
			return
		}

		// 省略社区时查全站。显式提供的 ID 必须是正整数。
		var communityID int64
		if rawID, provided := c.GetQuery("community_id"); provided {
			id, err := strconv.ParseInt(rawID, 10, 64)
			if err != nil || id < 1 {
				ResponseErrorWithMsg(c, CodeInvalidParam, "community_id 必须是正整数")
				return
			}
			communityID = id
		}

		data, err := logic.GetPostList2(c.Request.Context(), page, pageSize, order, communityID)
		if err != nil {
			zap.L().Error("查询排序帖子列表失败", zap.Error(err))
			ResponseError(c, CodeServerBusy)
			return
		}
		ResponseSuccess(c, data)
	}
}

// getPostPage 校验两个列表共用的分页参数，避免无效下标和无界查询。
func getPostPage(c *gin.Context) (int64, int64, bool) {
	page, pageErr := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	// 保留当前的 page_size 命名，同时兼容课件使用的 size。
	size, sizeErr := strconv.ParseInt(c.DefaultQuery("page_size", c.DefaultQuery("size", "10")), 10, 64)
	if pageErr != nil || sizeErr != nil || page < 1 || size < 1 || size > 50 || page > math.MaxInt64/size {
		ResponseErrorWithMsg(c, CodeInvalidParam, "page 必须为正整数，page_size 必须在 1 至 50 之间，且分页范围不能溢出")
		return 0, 0, false
	}
	return page, size, true
}
