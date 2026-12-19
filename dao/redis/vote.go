package redis

import (
	"context"
	"errors"
	"fmt"
	goredis "github.com/redis/go-redis/v9"
	"strconv"
	"time"
)

const voteWindowSeconds = 7 * 24 * 60 * 60

var (
	ErrPostTimeMissing = errors.New("未找到帖子发布时间")
	ErrVoteTimeExpired = errors.New("投票时间已过")
)

// CheckPostVoteTime 读取发布时间，判断帖子是否还在投票期限内。
func CheckPostVoteTime(ctx context.Context, postID int64) error {
	// 发帖时用 FormatInt 把帖子 ID 转成字符串。
	//接收postid
	member := strconv.FormatInt(postID, 10)
	//设置key
	key := getRedisKey(KeyPostTimeZset)

	// ZScore 读取指定成员的分数。对 post:time 来说，
	// 这个分数就是发布时间。Result 同时返回分数和执行错误。
	score, err := client.ZScore(ctx, key, member).Result()
	if errors.Is(err, goredis.Nil) {
		// 成员或集合不存在时，Redis 没有这篇帖子的时间记录。
		return ErrPostTimeMissing
	}
	if err != nil {
		return fmt.Errorf("读取帖子 %d 的发布时间: %w", postID, err)
	}

	// 写入时存的是整秒，因此可以转换回 int64。
	publishedAt := int64(score)

	// 当前时间减去发布时间，得到帖子已经发布了多少秒。
	elapsedSeconds := time.Now().Unix() - publishedAt
	if elapsedSeconds >= voteWindowSeconds {
		// 这里把刚满七天也视为到期。
		return ErrVoteTimeExpired
	}

	// nil 表示时间检查通过，可以进入下一步投票处理。
	return nil
}

// 200票可以增加一天的热度
const scorePerVote = voteWindowSeconds / 7 / 200

// ErrVoteRepeated 表示用户提交的方向和当前记录相同。
var ErrVoteRepeated = errors.New("不允许重复投票")

// VoteForPost 检查投票期限，再更新帖子热度和当前用户的投票记录。
func VoteForPost(ctx context.Context, userID, postID int64, direction int8) error {
	// 热度集合用帖子 ID 找到一篇帖子。
	postMember := strconv.FormatInt(postID, 10)
	scoreKey := getRedisKey(KeyPostScoreZset)

	// 每篇帖子有自己的投票集合。
	// 例如在 bluebell:post:voted:10001 中，成员 "42" 代表用户 42。
	votedKey := getRedisKey(KeyPostVotedZStPF + postMember)
	//用户编号
	userMember := strconv.FormatInt(userID, 10)
	//投票操作数
	newVote := float64(direction)

	// 如果另一个请求在本次读取旧票后修改了投票记录，
	// Redis 会拒绝本次提交。最多尝试三次，每次都重新读取旧票。
	const maxAttempts = 3
	for attempt := 0; attempt < maxAttempts; attempt++ {
		// 复用上一轮的期限检查。重试时也重新检查是否到期。
		if err := CheckPostVoteTime(ctx, postID); err != nil {
			return err
		}

		err := client.Watch(ctx, func(tx *goredis.Tx) error {
			// 读取这个用户在这篇帖子上的旧票。
			// 找不到成员表示当前没有票，按 0 计算。
			oldVote, err := tx.ZScore(ctx, votedKey, userMember).Result()
			switch {
			case errors.Is(err, goredis.Nil):
				oldVote = 0
			case err != nil:
				return fmt.Errorf("读取用户旧票: %w", err)
			}

			// 方向相同，直接返回重复投票。
			// 因此从未投票的用户发送取消，也不会改动热度。
			if oldVote == newVote {
				return ErrVoteRepeated
			}

			// 只加上新旧票的差值。
			// 例如从赞成 1 改成反对 -1，变化是 (-1 - 1) * 432。
			scoreChange := (newVote - oldVote) * scorePerVote

			// 在同一次 Redis 事务中提交热度变化和用户票记录。
			_, err = tx.TxPipelined(ctx, func(pipe goredis.Pipeliner) error {
				pipe.ZIncrBy(ctx, scoreKey, scoreChange, postMember)

				if direction == 0 {
					// 取消投票时移除用户成员，之后查旧票会按 0 处理。
					pipe.ZRem(ctx, votedKey, userMember)
				} else {
					// 保存的是最新方向。改票时，ZAdd 会更新同一个成员的分数。
					pipe.ZAdd(ctx, votedKey, goredis.Z{
						Member: userMember,
						Score:  newVote,
					})
				}

				// 两条命令已经排队，执行结果由外层 TxPipelined 返回。
				return nil
			})
			return err
		}, votedKey)

		// 只有并发冲突才重试。成功、重复投票和其他错误都直接返回。
		if !errors.Is(err, goredis.TxFailedErr) {
			return err
		}
	}

	return fmt.Errorf("投票提交冲突，请重试: %w", goredis.TxFailedErr)
}
