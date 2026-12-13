package models

// ParamSignUp 描述注册请求的 JSON 字段和 Gin 校验规则。
type ParamSignUp struct {
	// json 指定客户端提交的字段名，required 拒绝缺失或空字符串。
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	// eqfield 使用 Go 字段名，要求确认密码与 Password 相同。
	RePassword string `json:"re_password" binding:"required,eqfield=Password"`
}

// ParamLogin 描述登录请求中的用户名和密码。
type ParamLogin struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
