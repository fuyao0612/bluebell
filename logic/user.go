// Package logic 组织用户注册等业务流程。
package logic

import (
	"bluebell/pkg/jwt"
	"context"
	"fmt"

	"bluebell/dao/mysql"
	"bluebell/models"
	"bluebell/pkg/snowflake"
)

// SignUp 检查用户名、生成用户 ID、计算密码哈希并保存用户。
func SignUp(ctx context.Context, p *models.ParamSignUp) error {
	// 查询失败和用户名已占用是两种结果，先检查查询错误。
	if err := mysql.CheckUserExist(ctx, p.Username); err != nil {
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
	if err := mysql.InsertUser(ctx, user); err != nil {
		return fmt.Errorf("写入用户: %w", err)
	}
	return nil
}

// Login 验证登录凭据，成功后用数据库中的用户 ID 签发 JWT。
func Login(ctx context.Context, p *models.ParamLogin) (token string, err error) {
	// 保存本次请求提交的用户名和密码，供 DAO 查询和验证。
	user := &models.User{
		Username: p.Username,
		Password: p.Password,
	}
	if err := mysql.Login(ctx, user); err != nil {
		return "", err
	}
	// DAO 在验证成功后写回 UserID，签发时使用这个 ID。
	return jwt.GenToken(user.UserID)
}
