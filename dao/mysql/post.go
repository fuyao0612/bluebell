package mysql

import (
	"bluebell/models"
	"database/sql"
	"errors"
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

func GetPostAuth(id int64) (AuthName string, err error) {
	sqlStr := `SELECT username FROM user WHERE user_id=?`
	if err := db.Get(&AuthName, sqlStr, id); err != nil {
		return "", err
	}
	return
}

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
