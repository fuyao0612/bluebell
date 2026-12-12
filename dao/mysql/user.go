package mysql

import (
	"context"

	"bluebell/models"

	"github.com/jmoiron/sqlx"
)

// CheckUserExist 通过统计匹配行数判断用户名是否已存在。
func CheckUserExist(ctx context.Context, db *sqlx.DB, username string) (bool, error) {
	const query = "SELECT COUNT(*) FROM `user` WHERE username = ?"
	// COUNT(*) 总会返回一行。没有匹配记录时，count 为 0。
	var count int
	// 单独传入 username 绑定问号，GetContext 将查询结果写入 count。
	if err := db.GetContext(ctx, &count, query, username); err != nil {
		return false, err
	}
	return count > 0, nil
}

// InsertUser 使用请求上下文执行用户记录的插入，并返回执行错误。
func InsertUser(ctx context.Context, db *sqlx.DB, user *models.User) error {
	// 命名参数对应 User 结构体的 db 标签。
	const query = "INSERT INTO `user` (user_id, username, password) VALUES (:user_id, :username, :password)"
	// 用户 ID 已由调用方生成，因此这里只使用写入操作的错误结果。
	_, err := db.NamedExecContext(ctx, query, user)
	return err
}
