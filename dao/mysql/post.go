package mysql

import (
	"bluebell/models"
	"database/sql"
	"errors"
	"go.uber.org/zap"
)

func CreatePost(p *models.Post) (err error) {
	sqlStr := "INSERT INTO post (post_id,title,content,author_id,community_id)values (?,?,?,?,?)"

	_, err = db.Exec(sqlStr, p.ID, p.Title, p.Content, p.AuthorID, p.CommunityID)
	return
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
