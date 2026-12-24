package controllers

type ResCode int64

// 定义错误码
const (
	CodeSuccess ResCode = 1000 + iota
	CodeInvalidParam
	CodeUserExist
	CodeUserNotExist
	CodeInvalidPassword
	CodeServerBusy

	CodeNeedLogin
	CodeInvalidToken
	CodeCommunityNotExist
	CodePostNotExist
)

// 定义错误参数
var codeMsgMap = map[ResCode]string{
	CodeSuccess:           "success",
	CodeInvalidParam:      "请求参数错误",
	CodeUserExist:         "用户名已存在",
	CodeUserNotExist:      "用户不存在",
	CodeInvalidPassword:   "用户名或密码错误",
	CodeServerBusy:        "服务繁忙",
	CodeNeedLogin:         "需要登录",
	CodeInvalidToken:      "无效的token",
	CodeCommunityNotExist: "社区不存在",
	CodePostNotExist:      "帖子不存在",
}

// Msg 根据错误码返回错误参数
func (c ResCode) Msg() string {
	msg, ok := codeMsgMap[c]
	if !ok {
		msg = codeMsgMap[CodeServerBusy]
	}
	return msg
}
