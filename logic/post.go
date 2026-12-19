package logic

import (
	"bluebell/dao/mysql"
	"bluebell/dao/redis"
	"bluebell/models"
	"bluebell/pkg/snowflake"
	"context"
	"time"
)

// CreatePost 生成帖子 ID，将帖子保存到 MySQL，再登记到 Redis。
func CreatePost(ctx context.Context, p *models.Post) error {
	// 帖子 ID 由服务端生成。
	postID, err := snowflake.GenID()
	if err != nil {
		return err
	}
	p.ID = postID

	// 由服务端确定发布时间，并统一到秒。
	// MySQL 和 Redis 都使用这个值，两边就能对应到同一篇帖子的发布时间
	p.CreateTime = time.Now().Truncate(time.Second)

	// 先保存帖子正文、作者 ID、社区 ID 等数据。
	if err := mysql.CreatePost(p); err != nil {
		return err
	}

	// 用已经写入 MySQL 的帖子 ID 和发布时间登记 Redis。
	return redis.RecordPost(ctx, p.ID, p.CreateTime)
}

func GetPostDetail(id int64) (data models.PostDetail, err error) {
	post, err := mysql.GetPostDetail(id)
	if err != nil {
		return models.PostDetail{}, err
	}
	authorName, err := mysql.GetPostAuth(post.AuthorID)
	if err != nil {
		return models.PostDetail{}, err
	}

	return models.PostDetail{
		Post:       post,
		AuthorName: authorName,
	}, nil
}

func GetPostList(Page int64, PageSize int64) (data []*models.PostDetail, err error) {

	data, err = mysql.GetPostList(Page, PageSize)

	return
}
