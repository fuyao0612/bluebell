package redis

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// RecordPost 将帖子登记到全站时间榜、热度榜和所属社区集合。
func RecordPost(ctx context.Context, postID, communityID int64, publishedAt time.Time) error {
	member := strconv.FormatInt(postID, 10)
	entry := goredis.Z{Member: member, Score: float64(publishedAt.Unix())}
	communityKey := getRedisKey(KeyCommunitySetPrefix + strconv.FormatInt(communityID, 10))

	_, err := client.TxPipelined(ctx, func(pipe goredis.Pipeliner) error {
		// NX 保留已登记帖子的原始时间和当前热度，允许补建旧帖索引。
		pipe.ZAddNX(ctx, getRedisKey(KeyPostTimeZset), entry)
		pipe.ZAddNX(ctx, getRedisKey(KeyPostScoreZset), entry)
		pipe.SAdd(ctx, communityKey, member)
		return nil
	})
	return err
}

// GetPostIDs 先选榜和社区，再从高分到低分取出指定页的帖子 ID。
func GetPostIDs(ctx context.Context, page, pageSize int64, order string, communityID int64) ([]int64, error) {
	if page < 1 || pageSize < 1 || page > math.MaxInt64/pageSize || communityID < 0 {
		return nil, fmt.Errorf("无效的帖子列表查询范围")
	}

	orderKey := getRedisKey(KeyPostTimeZset)
	switch order {
	case "time":
	case "score":
		orderKey = getRedisKey(KeyPostScoreZset)
	default:
		return nil, fmt.Errorf("不支持的帖子排序方式 %q", order)
	}

	// Redis 的起止下标从 0 开始，结束下标包含在结果内。
	start := (page - 1) * pageSize
	args := goredis.ZRangeArgs{Key: orderKey, Start: start, Stop: start + (pageSize - 1), Rev: true}
	var members []string
	var err error
	if communityID == 0 {
		members, err = client.ZRangeArgs(ctx, args).Result()
	} else {
		members, err = getCommunityPostMembers(ctx, args, communityID)
	}
	if err != nil {
		return nil, fmt.Errorf("读取帖子排序索引: %w", err)
	}

	// Redis 返回字符串成员，按排名顺序转换成 MySQL 使用的 int64。
	ids := make([]int64, 0, len(members))
	for _, member := range members {
		id, err := strconv.ParseInt(member, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("解析帖子 ID %q: %w", member, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// getCommunityPostMembers 取社区索引与全站榜的交集，再在社区内分页。
func getCommunityPostMembers(ctx context.Context, args goredis.ZRangeArgs, communityID int64) ([]string, error) {
	community := strconv.FormatInt(communityID, 10)
	orderKey := args.Key
	communityKey := getRedisKey(KeyCommunitySetPrefix + community)
	args.Key = orderKey + ":community:" + community

	// 事务内依次覆盖交集、读取本页并删除临时结果，避免其他请求读到中间状态。
	// 社区集合权重为 0，因此交集中的分数完全来自时间榜或热度榜。
	var page *goredis.StringSliceCmd
	_, err := client.TxPipelined(ctx, func(pipe goredis.Pipeliner) error {
		pipe.ZInterStore(ctx, args.Key, &goredis.ZStore{
			Keys: []string{communityKey, orderKey}, Weights: []float64{0, 1},
		})
		page = pipe.ZRangeArgs(ctx, args)
		pipe.Del(ctx, args.Key)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return page.Result()
}

// GetPostVoteCounts 批量统计帖子赞成票数，结果以帖子 ID 为键。
func GetPostVoteCounts(ctx context.Context, ids []int64) (map[int64]int64, error) {
	counts := make(map[int64]int64, len(ids))
	if len(ids) == 0 {
		return counts, nil
	}

	// 每个用户在投票 ZSET 中只有一个成员，分数 1 代表当前投赞成。
	// Pipeline 将这一页的 ZCOUNT 一起发送，减少 Redis 往返。
	commands := make([]*goredis.IntCmd, len(ids))
	_, err := client.Pipelined(ctx, func(pipe goredis.Pipeliner) error {
		for i, id := range ids {
			key := getRedisKey(KeyPostVotedZStPF + strconv.FormatInt(id, 10))
			commands[i] = pipe.ZCount(ctx, key, "1", "1")
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("统计帖子赞成票: %w", err)
	}
	for i, id := range ids {
		counts[id] = commands[i].Val()
	}
	return counts, nil
}
