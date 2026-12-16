package mysql

import (
	"bluebell/models"
	"database/sql"
	"errors"
	"go.uber.org/zap"
)

// GetCommunityList 查询社区列表，Select 将多行结果写入切片。
func GetCommunityList() (communityList []*models.Community, err error) {
	sqlStr := "SELECT community_id,community_name from community"
	if err := db.Select(&communityList, sqlStr); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			zap.L().Warn("there is no community in db")
			err = nil
		}
	}
	return
}

// GetCommunityDetailByID 按业务字段 community_id 查询单条社区详情。
func GetCommunityDetailByID(id int64) (*models.CommunityDetail, error) {
	const query = `SELECT community_id, community_name, introduction, create_time
        FROM community
        WHERE community_id = ?`

	var community models.CommunityDetail
	// Get 将单行写入结构体，id 单独绑定到 SQL 的问号占位符。
	if err := db.Get(&community, query, id); err != nil {
		return nil, err
	}
	return &community, nil
}
