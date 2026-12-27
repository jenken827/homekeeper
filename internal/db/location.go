package db

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
)

// LocationPointFilter 轨迹点查询条件
type LocationPointFilter struct {
	UserId   string
	DeviceId string
	Start    *time.Time
	End      *time.Time
	Page     int
	PageSize int
}

// LocationPointCreateBatch 批量写入轨迹点，按 (user_id, client_point_id) 幂等。
//
// 返回 accepted/skipped；重复的 client_point_id 不计入 accepted。
func LocationPointCreateBatch(rows []*entity.LocationPointORM) (accepted int32, skipped int32, err error) {
	if len(rows) == 0 {
		return 0, 0, nil
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		for _, row := range rows {
			res := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "user_id"}, {Name: "client_point_id"}},
				DoNothing: true,
			}).Create(row)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				skipped++
				continue
			}
			accepted++
		}
		return nil
	})
	return accepted, skipped, err
}

// LocationPointGet 按用户与 id 取一条轨迹点
func LocationPointGet(id uint32, userId string) (*entity.LocationPointORM, error) {
	var row entity.LocationPointORM
	if err := db.Where("id = ? AND user_id = ?", id, userId).First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// LocationPointList 按用户/设备/时间区间列出轨迹点（最新在前，避免截断时丢掉最近的点）
func LocationPointList(f LocationPointFilter) ([]entity.LocationPointORM, int64, error) {
	q := db.Model(&entity.LocationPointORM{}).Where("user_id = ?", f.UserId)
	if f.DeviceId != "" {
		q = q.Where("device_id = ?", f.DeviceId)
	}
	if f.Start != nil {
		q = q.Where("captured_at >= ?", *f.Start)
	}
	if f.End != nil {
		q = q.Where("captured_at <= ?", *f.End)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []entity.LocationPointORM
	offset := (f.Page - 1) * f.PageSize
	if err := q.Order("captured_at DESC, id DESC").Offset(offset).Limit(f.PageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// LocationPointUpdateGeocode 回填逆地理编码结果
func LocationPointUpdateGeocode(id uint32, userId, address, source string, at time.Time) error {
	return db.Model(&entity.LocationPointORM{}).
		Where("id = ? AND user_id = ?", id, userId).
		Updates(map[string]any{
			"address":        address,
			"address_source": source,
			"geocoded_at":    at,
			"updated_at":     time.Now(),
		}).Error
}
