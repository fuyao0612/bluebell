package mysql

import (
	"context"
	"database/sql"
)

func CheckUserExist(ctx context.Context, db *sql.DB, username string) (bool, error) {
	const query = "SELECT COUNT(*) FROM `user` WHERE username = ?"

	var count int
	if err := db.QueryRowContext(ctx, query, username).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}
func InsertUser() {
	//执行sql语句入库
}
