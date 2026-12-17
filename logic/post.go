package logic

import (
	"bluebell/dao/mysql"
	"bluebell/models"
	"bluebell/pkg/snowflake"
)

func CreatePost(p *models.Post) (err error) {
	//1.生成 postid
	p.ID, err = snowflake.GenID()
	if err != nil {
		return err
	}
	//2.保存到数据库
	err = mysql.CreatePost(p)
	if err != nil {
		return err
	}
	return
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
