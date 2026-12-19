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

type ParamVoteData struct {
	// 保留 ,string，客户端用字符串传帖子 ID。
	PostID int64 `json:"post_id,string" binding:"required,gt=0"`

	// 用指针区分「没传 direction」和「传了 0」。
	// 没传时是 nil，传 "0" 时指针指向数值 0。
	// required 检查有没有值，oneof 检查值是否为 -1、0 或 1。
	Direction *int8 `json:"direction,string" binding:"required,oneof=-1 0 1"`
}
