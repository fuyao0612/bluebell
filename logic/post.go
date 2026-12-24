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

// GetPostDetail 获取帖子详情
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

func GetPostList2(ctx context.Context, page, pageSize int64, order string) ([]*models.PostDetail, error) {
	// Redis 决定这一页有哪些帖子，以及它们的先后顺序。
	ids, err := redis.GetPostIDs(ctx, page, pageSize, order)
	if err != nil {
		return nil, err
	}

	// MySQL 按这一批 ID 一次查出帖子详情和作者名。
	posts, err := mysql.GetPostsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	// 用帖子 ID 做 key，方便后面按 Redis 的排序逐个取出详情。
	postsByID := make(map[int64]*models.PostDetail, len(posts))
	for _, post := range posts {
		postsByID[post.ID] = post
	}

	// 遍历 ids 保留 Redis 的顺序。某个 ID 在 MySQL 查不到时，跳过它。
	// 空页时返回空切片，前端收到的 data 是 []。
	result := make([]*models.PostDetail, 0, len(posts))
	for _, id := range ids {
		if post, ok := postsByID[id]; ok {
			result = append(result, post)
		}
	}

	return result, nil
}
