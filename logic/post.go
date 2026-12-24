package logic

import (
	"context"
	"time"

	"bluebell/dao/mysql"
	"bluebell/dao/redis"
	"bluebell/models"
	"bluebell/pkg/snowflake"
)

// CreatePost 生成帖子 ID，先保存帖子正文，再登记 Redis 排序和社区索引。
func CreatePost(ctx context.Context, p *models.Post) error {
	// 社区必须存在，避免写入前端无法浏览的帖子。
	if _, err := mysql.GetCommunityDetailByID(ctx, p.CommunityID); err != nil {
		return err
	}
	postID, err := snowflake.GenID()
	if err != nil {
		return err
	}
	p.ID = postID
	// MySQL 和 Redis 共用同一个发布时间，统一精确到秒。
	p.CreateTime = time.Now().Truncate(time.Second)
	if err := mysql.CreatePost(ctx, p); err != nil {
		return err
	}
	return redis.RecordPost(ctx, p.ID, p.CommunityID, p.CreateTime)
}

// GetPostDetail 读取一条帖子，并补齐赞成票数和社区信息。
func GetPostDetail(ctx context.Context, id int64) (*models.PostDetail, error) {
	posts, err := mysql.GetPostsByIDs(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	if len(posts) == 0 {
		return nil, mysql.ErrPostNotExist
	}
	if err := fillPostDetails(ctx, posts); err != nil {
		return nil, err
	}
	return posts[0], nil
}

// GetPostList 保留旧的 MySQL 时间分页入口。
func GetPostList(ctx context.Context, page, pageSize int64) ([]*models.PostDetail, error) {
	posts, err := mysql.GetPostList(ctx, page, pageSize)
	if err != nil {
		return nil, err
	}
	return posts, fillPostDetails(ctx, posts)
}

// GetPostList2 用 Redis 选出一页 ID，再按榜单顺序返回 MySQL 详情。
func GetPostList2(ctx context.Context, page, pageSize int64, order string, communityID int64) ([]*models.PostDetail, error) {
	ids, err := redis.GetPostIDs(ctx, page, pageSize, order, communityID)
	if err != nil {
		return nil, err
	}
	posts, err := mysql.GetPostsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	postsByID := make(map[int64]*models.PostDetail, len(posts))
	for _, post := range posts {
		postsByID[post.ID] = post
	}

	// IN 查询负责找出帖子，遍历 Redis 的 ID 恢复时间或热度排名。
	result := make([]*models.PostDetail, 0, len(posts))
	for _, id := range ids {
		if post, ok := postsByID[id]; ok {
			result = append(result, post)
		}
	}
	return result, fillPostDetails(ctx, result)
}

// fillPostDetails 以批量查询补齐各条记录，避免逐帖查询。
func fillPostDetails(ctx context.Context, posts []*models.PostDetail) error {
	if len(posts) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(posts))
	communityIDs := make([]int64, 0, len(posts))
	seen := make(map[int64]struct{}, len(posts))
	for _, post := range posts {
		ids = append(ids, post.ID)
		if _, ok := seen[post.CommunityID]; !ok {
			communityIDs = append(communityIDs, post.CommunityID)
			seen[post.CommunityID] = struct{}{}
		}
	}

	communities, err := mysql.GetCommunitiesByIDs(ctx, communityIDs)
	if err != nil {
		return err
	}
	votes, err := redis.GetPostVoteCounts(ctx, ids)
	if err != nil {
		return err
	}
	for _, post := range posts {
		post.Community = communities[post.CommunityID]
		post.VoteNum = votes[post.ID]
	}
	return nil
}

// ReindexPosts 为已有帖子补建 Redis 索引，按 MySQL 主键分批扫描。
func ReindexPosts(ctx context.Context) (int64, error) {
	var lastRowID, count int64
	for {
		batch, err := mysql.GetPostIndexBatch(ctx, lastRowID)
		if err != nil {
			return count, err
		}
		if len(batch) == 0 {
			return count, nil
		}
		for _, post := range batch {
			if err := redis.RecordPost(ctx, post.PostID, post.CommunityID, post.CreateTime); err != nil {
				return count, err
			}
			lastRowID = post.RowID
			count++
		}
	}
}
