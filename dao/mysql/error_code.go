package mysql

import "errors"

// 共享错误值可以由调用方通过 errors.Is 区分不同失败原因。
var (
	ErrUserExists          = errors.New("用户已存在")
	ErrUserNotExist        = errors.New("用户不存在")
	ErrUserInvalidPassword = errors.New("用户名或密码错误")
	ErrorInvalidID         = errors.New("无效的ID")
)
