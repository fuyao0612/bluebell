package redis

import (
	"context"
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
