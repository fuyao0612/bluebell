package logic

//投票功能
/*
当direction
=1
	1.之前没有投过票,现在投赞成
	2.之前投反对,现在改赞成
=0
	之前投过赞成/反对,现在取消投票
=-1
	1.之前没有,现在反对
	2.之前赞成,现在反对

投票限制
每个贴子只允许一个星期的投票时间
	到期后将redis保存的数据存储到mysql
	删除对应 KeyPostVotedZStPF
*/
import (
	"context"

	"bluebell/dao/redis"
)

// VoteForPost 把当次请求的上下文、登录用户和投票参数交给 Redis DAO。
func VoteForPost(ctx context.Context, userID, postID int64, direction int8) error {
	return redis.VoteForPost(ctx, userID, postID, direction)
}
