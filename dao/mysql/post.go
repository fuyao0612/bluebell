package mysql

import (
	"context"
	"fmt"
	"time"

	"bluebell/models"
	"github.com/jmoiron/sqlx"
)

// CreatePost 将业务层准备好的帖子写入 MySQL。
func CreatePost(ctx context.Context, p *models.Post) error {
	const query = `INSERT INTO post
		(post_id, title, content, author_id, community_id, create_time)
		VALUES (?, ?, ?, ?, ?, ?)`
	_, err := db.ExecContext(ctx, query, p.ID, p.Title, p.Content, p.AuthorID, p.CommunityID, p.CreateTime)
	return err
}

// 详情和列表使用同一组字段，通过一次 JOIN 读出作者名。
const postDetailQuery = `
	SELECT p.post_id, p.author_id, p.community_id, p.status, p.title, p.content,
	       p.create_time, COALESCE(u.username, '') AS author_name
	FROM post AS p
	LEFT JOIN user AS u ON p.author_id = u.user_id`

// GetPostList 按发布时间降序读取指定页，同秒发布的帖子按 ID 降序。
func GetPostList(ctx context.Context, page, pageSize int64) ([]*models.PostDetail, error) {
	posts := make([]*models.PostDetail, 0)
	const query = postDetailQuery + ` ORDER BY p.create_time DESC, p.post_id DESC LIMIT ? OFFSET ?`
	err := db.SelectContext(ctx, &posts, query, pageSize, (page-1)*pageSize)
	return posts, err
}

// GetPostsByIDs 按一批帖子 ID 查询帖子和作者，排序交给业务层。
func GetPostsByIDs(ctx context.Context, ids []int64) ([]*models.PostDetail, error) {
	posts := make([]*models.PostDetail, 0, len(ids))
	if len(ids) == 0 {
		return posts, nil
	}

	// sqlx.In 按 ID 数量展开占位符，参数值单独绑定。
	query, args, err := sqlx.In(postDetailQuery+` WHERE p.post_id IN (?)`, ids)
	if err != nil {
		return nil, fmt.Errorf("构造帖子批量查询: %w", err)
	}
	if err := db.SelectContext(ctx, &posts, query, args...); err != nil {
		return nil, fmt.Errorf("按 ID 批量查询帖子: %w", err)
	}
	return posts, nil
}

// PostIndexRow 保存重建 Redis 索引需要的字段。
type PostIndexRow struct {
	RowID       int64     `db:"id"`
	PostID      int64     `db:"post_id"`
	CommunityID int64     `db:"community_id"`
	CreateTime  time.Time `db:"create_time"`
}

// GetPostIndexBatch 从上一批的最后一个主键之后继续读取。
func GetPostIndexBatch(ctx context.Context, lastRowID int64) ([]PostIndexRow, error) {
	const query = `SELECT id, post_id, community_id, create_time FROM post
		WHERE id > ? ORDER BY id LIMIT 200`
	var batch []PostIndexRow
	err := db.SelectContext(ctx, &batch, query, lastRowID)
	return batch, err
}
