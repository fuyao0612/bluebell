package logic

import (
	"context"

	"bluebell/dao/mysql"
	"bluebell/models"
)

// GetCommunityList 将社区列表查询交给 MySQL 数据访问层。
func GetCommunityList(ctx context.Context) ([]*models.Community, error) {
	return mysql.GetCommunityList(ctx)
}

// CommunityDetailList 根据社区 ID 读取社区详情。
func CommunityDetailList(ctx context.Context, id int64) (*models.CommunityDetail, error) {
	return mysql.GetCommunityDetailByID(ctx, id)
}
