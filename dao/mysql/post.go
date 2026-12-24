package mysql

import (
	"bluebell/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

// CreatePost 将业务层准备好的帖子写入 MySQL。
func CreatePost(p *models.Post) error {
	const query = `INSERT INTO post
        (post_id, title, content, author_id, community_id, create_time)
        VALUES (?, ?, ?, ?, ?, ?)`

	_, err := db.Exec(
		query,
		p.ID,
		p.Title,
		p.Content,
		p.AuthorID,
		p.CommunityID,
		p.CreateTime,
	)

	return err
}

// GetPostDetail 根据帖子id获取帖子详情
func GetPostDetail(id int64) (models.Post, error) {
	sqlStr := `SELECT post_id, author_id, community_id, status, title, content, create_time
        FROM post
        WHERE post_id = ?`
	var data models.Post
	if err := db.Get(&data, sqlStr, id); errors.Is(err, sql.ErrNoRows) {
		zap.L().Warn("there is no post in db")
		return models.Post{}, err
	}
	return data, nil
}

// GetPostAuth 根据帖子里的作者id获取帖子作者名称
func GetPostAuth(id int64) (AuthName string, err error) {
	sqlStr := `SELECT username FROM user WHERE user_id=?`
	if err := db.Get(&AuthName, sqlStr, id); err != nil {
		return "", err
	}
	return
}

// GetPostList 查询帖子列表函数
func GetPostList(Page int64, PageSize int64) (posts []*models.PostDetail, err error) {
	sqlStr := `SELECT p.post_id,
       p.author_id,
       p.community_id,
       p.status,
       p.title,
       p.content,
       p.create_time,
       COALESCE(u.username, '') AS author_name
		FROM post AS p
		LEFT JOIN user AS u ON p.author_id = u.user_id
		ORDER BY p.create_time DESC, p.post_id DESC
		LIMIT ? OFFSET ?;`
	offset := (Page - 1) * PageSize
	if err := db.Select(&posts, sqlStr, PageSize, offset); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			zap.L().Warn("there is no post in db")
			err = nil
		}
	}
	return
}

// GetPostsByIDs 根据ids查询帖子详情
func GetPostsByIDs(ctx context.Context, ids []int64) ([]*models.PostDetail, error) {
	posts := make([]*models.PostDetail, 0)
	if len(ids) == 0 {
		return posts, nil
	}
	query := `SELECT p.post_id,
       p.author_id,
       p.community_id,
       p.status,
       p.title,
       p.content,
       p.create_time,
       COALESCE(u.username, '') AS author_name
		FROM post AS p
		LEFT JOIN user AS u ON p.author_id = u.user_id
		WHERE p.post_id IN(?);`
	// 把 IN (?) 展开成与 ids 等长的占位符，并生成对应的参数列表。
	queryWithArgs, args, err := sqlx.In(query, ids)
	if err != nil {
		return nil, fmt.Errorf("构造帖子批量查询: %w", err)
	}

	// &posts 是结果接收位置。SelectContext 会把查询到的每一行追加进切片。
	// args... 把参数切片展开，让每个 ID 对应一个 SQL 占位符。
	if err := db.SelectContext(ctx, &posts, queryWithArgs, args...); err != nil {
		return nil, fmt.Errorf("按 ID 批量查询帖子: %w", err)
	}

	return posts, nil
}
