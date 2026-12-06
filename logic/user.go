package logic

import (
	"bluebell/pkg/snowflake"
	"bluebell/dao/mysql"
	"bluebell/models"
)

func SignUp(p *models.ParamSignUp) {
	//判断用户名存不存在
	mysql.QueryUserByUsername()

	//生成UID
	snowflake.GenID()

	//密码加密

	//保存进数据库
	mysql.InsertUser()
}