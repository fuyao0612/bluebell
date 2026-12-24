package models

import "time"

// ParamCreatePost 只允许客户端提交帖子内容和所属社区。
type ParamCreatePost struct {
	CommunityID int64  `json:"community_id" binding:"required,gt=0"`
	Title       string `json:"title" binding:"required,max=128"`
	Content     string `json:"content" binding:"required,max=8192"`
}

// Post 保存帖子基础字段。JSON 用字符串传递 ID，避免浏览器丢失大整数精度。
type Post struct {
	ID          int64     `json:"id,string" db:"post_id"`
	AuthorID    int64     `json:"author_id,string" db:"author_id"`
	CommunityID int64     `json:"community_id" db:"community_id"`
	Status      int32     `json:"status" db:"status"`
	Title       string    `json:"title" db:"title"`
	Content     string    `json:"content" db:"content"`
	CreateTime  time.Time `json:"create_time" db:"create_time"`
}

// PostDetail 将帖子、作者名、赞成票数和所属社区一起返回。
type PostDetail struct {
	Post
	AuthorName string           `json:"author_name" db:"author_name"`
	VoteNum    int64            `json:"vote_num" db:"-"`
	Community  *CommunityDetail `json:"community,omitempty" db:"-"`
}
