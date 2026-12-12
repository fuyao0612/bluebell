package logic

import (
	"bluebell/dao/mysql"
	"bluebell/models"
	"bluebell/pkg/snowflake"
	"context"
	"database/sql"
	"errors"
)

func SignUp(ctx context.Context, db *sql.DB, p *models.ParamSignUp) (err error) {
	//判断用户名存不存在
	var exist bool
	exist, err = mysql.CheckUserExist(p.Username)
	if err != nil {
		//数据库查询出错
		return err
	}
	if exist {
		//用户已存在
		return errors.New("用户已存在")
	}

	//生成UID
	userID := snowflake.GenID()

	//密码加密

	//保存进数据库
	mysql.InsertUser()
}
