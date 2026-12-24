package redis

const (
	KeyCommunitySetPrefix = "community:"  // set 保存某个社区内的帖子 ID。
	Prefix                = "bluebell:"   //项目key前缀
	KeyPostTimeZset       = "post:time"   // zset;帖子及发帖时间 判断是否还在七天投票期内
	KeyPostScoreZset      = "post:score"  // zset;帖子及投票分数 给帖子按热度排序
	KeyPostVotedZStPF     = "post:voted:" // zset;记录用户及投票类型;参数是post id 记住这个用户上一次怎么投
)

// getRedisKey 给redis key加上前缀
func getRedisKey(key string) string {
	return Prefix + key
}
