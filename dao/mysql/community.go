package mysql

import (
	"context"
	"database/sql"
	"errors"

	"bluebell/models"
	"github.com/jmoiron/sqlx"
)

// GetCommunityList 按社区 ID 返回列表，方便前端稳定展示导航。
func GetCommunityList(ctx context.Context) ([]*models.Community, error) {
	const query = "SELECT community_id, community_name FROM community ORDER BY community_id"
	communities := make([]*models.Community, 0)
	err := db.SelectContext(ctx, &communities, query)
	return communities, err
}

// GetCommunityDetailByID 按业务字段 community_id 查询单条社区详情。
func GetCommunityDetailByID(ctx context.Context, id int64) (*models.CommunityDetail, error) {
	const query = communityDetailQuery + " WHERE community_id = ?"
	var community models.CommunityDetail
	err := db.GetContext(ctx, &community, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCommunityNotExist
	}
	if err != nil {
		return nil, err
	}
	return &community, nil
}

const communityDetailQuery = "SELECT community_id, community_name, introduction, create_time FROM community"

// GetCommunitiesByIDs 批量查询所属社区，调用方可直接按社区 ID 查找。
func GetCommunitiesByIDs(ctx context.Context, ids []int64) (map[int64]*models.CommunityDetail, error) {
	result := make(map[int64]*models.CommunityDetail, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	query, args, err := sqlx.In(communityDetailQuery+" WHERE community_id IN (?)", ids)
	if err != nil {
		return nil, err
	}
	var communities []*models.CommunityDetail
	if err := db.SelectContext(ctx, &communities, query, args...); err != nil {
		return nil, err
	}
	for _, community := range communities {
		result[community.ID] = community
	}
	return result, nil
}
