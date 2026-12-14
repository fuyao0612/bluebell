// Package logic 组织用户注册等业务流程。
package logic

import (
	"bluebell/pkg/jwt"
	"context"
	"fmt"

	"bluebell/dao/mysql"
	"bluebell/models"
	"bluebell/pkg/snowflake"

	"github.com/jmoiron/sqlx"
)

// SignUp 检查用户名、生成用户 ID、计算密码哈希并保存用户。
func SignUp(ctx context.Context, db *sqlx.DB, p *models.ParamSignUp) error {
	// 查询失败和用户名已占用是两种结果，先检查查询错误。
	if err := mysql.CheckUserExist(ctx, db, p.Username); err != nil {
		return err
	}

	// 提前生成业务 ID，供后续构造用户记录时使用。
	userID, err := snowflake.GenID()
	if err != nil {
		return fmt.Errorf("生成用户 ID: %w", err)
	}

	// 从请求参数构造入库记录，确认密码只用于请求校验。
	user := &models.User{
		UserID:   userID,
		Username: p.Username,
		Password: p.Password,
	}

	// 使用 %w 保留底层错误，控制器仍可用 errors.Is 判断错误原因。
	if err := mysql.InsertUser(ctx, db, user); err != nil {
		return fmt.Errorf("写入用户: %w", err)
	}
	return nil
}

// Login 用户登录
func Login(ctx context.Context, db *sqlx.DB, p *models.ParamLogin) (token string, err error) {
	// 从请求参数构造入库记录
	user := &models.User{
		Username: p.Username,
		Password: p.Password,
	}
	if err := mysql.Login(ctx, db, user); err != nil {
		return "", err
	}
	//生成jwt
	return jwt.GenToken(int64(user.UserID), user.Username)
}
