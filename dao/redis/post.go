package redis

import (
	"context"
	"fmt"
	goredis "github.com/redis/go-redis/v9"
	"strconv"
	"time"
)

// RecordPost 将新帖登记到发布时间和热度俩个有序集合
func RecordPost(ctx context.Context, postID int64, publishedAt time.Time) error {
	entry := goredis.Z{
		//把int64的id转换成十进制字符串
		Member: strconv.FormatInt(postID, 10),
		Score:  float64(publishedAt.Unix()),
	}

	_, err := client.TxPipelined(ctx, func(pipe goredis.Pipeliner) error {
		pipe.ZAddNX(ctx, getRedisKey(KeyPostTimeZset), entry)
		pipe.ZAddNX(ctx, getRedisKey(KeyPostScoreZset), entry)
		return nil
	})
	return err
}

// GetPostIDs 从 Redis 取出指定页的帖子 ID，按发布时间或热度降序排列。
func GetPostIDs(ctx context.Context, page int64, pageSize int64, order string) ([]int64, error) {
	//1. 选集合。 time 选 KeyPostTimeZset，score 选 KeyPostScoreZset。用现成的 getRedisKey 加上 bluebell: 前缀。两种排序共用后面的流程。
	var key string
	switch order {
	case "time":
		key = getRedisKey(KeyPostTimeZset)
	case "score":
		key = getRedisKey(KeyPostScoreZset)
	default:
		return nil, fmt.Errorf("不支持的帖子排序方式 %q", order)
	}

	//2. 算起止下标。 start = (page - 1) * pageSize，stop = start + pageSize - 1。比如第二页、每页三条，start=3、stop=5。Redis 下标从 0 开始，而且 stop 也会被取到。
	start := (page - 1) * pageSize
	stop := start + pageSize - 1

	//3. 从高到低取成员。 Go 里可以用 ZRevRange 取这个区间。两个集合的成员都是帖子 ID。你发帖时用 FormatInt 把 int64 ID 存成字符串，这里可以逐个用 ParseInt 转回 int64，和 MySQL 查询及 models.Post.ID 的类型对齐。
	// 按排名下标取这一页的成员，分数越高越靠前。
	members, err := client.ZRangeArgs(ctx, goredis.ZRangeArgs{
		Key:   key,   // 时间榜或热度榜的 Redis key
		Start: start, // 起始下标，从 0 开始
		Stop:  stop,  // 结束下标，包含这一项
		Rev:   true,  // 从高分到低分取
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("从 Redis 集合 %q 查询帖子 ID: %w", key, err)
	}

	// RecordPost 写入时用 FormatInt 把 ID 转成字符串。
	// 这里用 ParseInt 转回 int64，供后续 MySQL 查询使用。
	ids := make([]int64, 0, len(members))
	for _, member := range members {
		id, err := strconv.ParseInt(member, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("解析 Redis 集合 %q 中的帖子 ID %q: %w", key, member, err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}
