package models

// User 描述注册时写入数据库的用户字段，db 标签对应 SQL 列名。
type User struct {
	// UserID 是业务层生成的用户 ID，表中的自增主键由 MySQL 管理。
	UserID   int64  `db:"user_id"`
	Username string `db:"username"`
	// Password 保存 bcrypt 哈希，供后续登录验证使用。
	Password string `db:"password"`
}
