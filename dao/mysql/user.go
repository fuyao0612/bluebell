package mysql

import (
	"context"
	"crypto/md5"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"bluebell/models"
	mysqlDriver "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

// 旧密码格式需要在已有账号下次登录时校验一次，然后升级为 bcrypt。
const legacyPasswordSalt = "fuyao0612"

// CheckUserExist 返回用户名占用结果，供注册流程提前提示。
func CheckUserExist(ctx context.Context, username string) error {
	const query = "SELECT COUNT(*) FROM `user` WHERE username = ?"
	var count int
	if err := db.GetContext(ctx, &count, query, username); err != nil {
		return err
	}
	if count > 0 {
		return ErrUserExists
	}
	return nil
}

// InsertUser 使用 bcrypt 保存密码，数据库唯一索引处理并发注册。
func InsertUser(ctx context.Context, user *models.User) error {
	password, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	const query = "INSERT INTO `user` (user_id, username, password) VALUES (?, ?, ?)"
	_, err = db.ExecContext(ctx, query, user.UserID, user.Username, string(password))

	var duplicate *mysqlDriver.MySQLError
	if errors.As(err, &duplicate) && duplicate.Number == 1062 {
		if existsErr := CheckUserExist(ctx, user.Username); errors.Is(existsErr, ErrUserExists) {
			return ErrUserExists
		}
	}
	return err
}

// Login 验证密码并将数据库查到的用户 ID 写回调用方传入的对象。
func Login(ctx context.Context, user *models.User) error {
	const query = "SELECT user_id, username, password FROM `user` WHERE username = ?"
	var record models.User
	err := db.GetContext(ctx, &record, query, user.Username)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotExist
	}
	if err != nil {
		return err
	}
	if err := verifyPassword(ctx, record, user.Password); err != nil {
		return err
	}
	user.UserID = record.UserID
	return nil
}

// verifyPassword 成功校验旧记录后立即升级，并通过旧值约束保护并发更新。
func verifyPassword(ctx context.Context, record models.User, password string) error {
	if len(password) > 72 {
		return ErrUserInvalidPassword
	}
	if len(record.Password) > 0 && record.Password[0] == '$' {
		if bcrypt.CompareHashAndPassword([]byte(record.Password), []byte(password)) != nil {
			return ErrUserInvalidPassword
		}
		return nil
	}

	legacy := md5.New()
	legacy.Write([]byte(legacyPasswordSalt))
	expected := hex.EncodeToString(legacy.Sum([]byte(password)))
	if subtle.ConstantTimeCompare([]byte(expected), []byte(record.Password)) != 1 {
		return ErrUserInvalidPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	const query = "UPDATE `user` SET password = ? WHERE user_id = ? AND BINARY password = ?"
	if _, err := db.ExecContext(ctx, query, string(hash), record.UserID, record.Password); err != nil {
		return fmt.Errorf("升级旧账号密码哈希: %w", err)
	}
	return nil
}
