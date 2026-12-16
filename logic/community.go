package logic

import (
	"bluebell/dao/mysql"
	"bluebell/models"
)

// GetCommunityList 将社区列表查询交给 MySQL 数据访问层。
func GetCommunityList() ([]*models.Community, error) {
	return mysql.GetCommunityList()
}

// CommunityDetailList 将控制器解析的社区 ID 传给详情查询。
func CommunityDetailList(id int64) (*models.CommunityDetail, error) {
	return mysql.GetCommunityDetailByID(id)
}
