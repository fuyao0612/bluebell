// Package logic 组织用户注册等业务流程。
package logic

import (
	"context"
	"errors"
	"fmt"

	"bluebell/dao/mysql"
	"bluebell/models"
	"bluebell/pkg/snowflake"

	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
)

// ErrUserExists 表示用户名已被占用，控制器据此返回冲突响应。
var ErrUserExists = errors.New("用户已存在")

// SignUp 检查用户名、生成用户 ID、计算密码哈希并保存用户。
func SignUp(ctx context.Context, db *sqlx.DB, p *models.ParamSignUp) error {
	// 查询失败和用户名已占用是两种结果，先检查查询错误。
	exist, err := mysql.CheckUserExist(ctx, db, p.Username)
	if err != nil {
		return fmt.Errorf("查询用户名: %w", err)
	}
	if exist {
		return ErrUserExists
	}

	// 提前生成业务 ID，供后续构造用户记录时使用。
	userID, err := snowflake.GenID()
	if err != nil {
		return fmt.Errorf("生成用户 ID: %w", err)
	}

	// bcrypt 接收字节切片，返回保存到数据库的密码哈希。
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("生成密码哈希: %w", err)
	}

	// 从请求参数构造入库记录，确认密码只用于请求校验。
	user := &models.User{
		UserID:   userID,
		Username: p.Username,
		Password: string(passwordHash),
	}

	// 使用 %w 保留底层错误，控制器仍可用 errors.Is 判断错误原因。
	if err := mysql.InsertUser(ctx, db, user); err != nil {
		return fmt.Errorf("写入用户: %w", err)
	}
	return nil
}
