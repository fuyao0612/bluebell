package mysql

import (
	"context"
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"errors"

	"bluebell/models"

	"github.com/jmoiron/sqlx"
)

var secret = "fuyao0612"

// ErrUserExists 表示查询到了同名用户。
var (
	ErrUserExists          = errors.New("用户已存在")
	ErrUserNotExist        = errors.New("用户不存在")
	ErrUserInvalidPassword = errors.New("用户名或密码错误")
)

// CheckUserExist 通过统计匹配行数判断用户名是否已存在。
func CheckUserExist(ctx context.Context, db *sqlx.DB, username string) (err error) {
	const query = "SELECT COUNT(*) FROM `user` WHERE username = ?"
	// COUNT(*) 总会返回一行。没有匹配记录时，count 为 0。
	var count int
	// 单独传入 username 绑定问号，GetContext 将查询结果写入 count。
	if err := db.GetContext(ctx, &count, query, username); err != nil {
		return err
	}
	if count > 0 {
		return ErrUserExists
	}
	return
}

// InsertUser 使用请求上下文执行用户记录的插入，并返回执行错误。
func InsertUser(ctx context.Context, db *sqlx.DB, user *models.User) error {
	// 对密码进行加密
	password := encryptPassword(user.Password)
	// 命名参数对应 User 结构体的 db 标签。
	const query = "INSERT INTO `user` (user_id, username, password) VALUES (?,?,?)"
	// 用户 ID 已由调用方生成，因此这里只使用写入操作的错误结果。
	_, err := db.ExecContext(ctx, query, user.UserID, user.Username, password)
	return err
}

// encryptPassword 对密码进行加密
func encryptPassword(oPassword string) string {
	h := md5.New()
	h.Write([]byte(secret))
	return hex.EncodeToString(h.Sum([]byte(oPassword)))
}

func Login(ctx context.Context, db *sqlx.DB, user *models.User) (err error) {
	const query = "SELECT user_id,username,password FROM `user` WHERE username=?"
	var dbUser models.User
	err = db.GetContext(ctx, &dbUser, query, user.Username)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotExist
	}

	// 数据库查询失败
	if err != nil {
		return err
	}

	// 判断密码是否正确
	password := encryptPassword(user.Password)
	if password != dbUser.Password {
		return ErrUserInvalidPassword
	}
	user.UserID = dbUser.UserID
	return
}
