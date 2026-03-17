package model

import "gorm.io/gorm"

type Collection struct {
	gorm.Model
	UserId  int64 `gorm:"type:bigint(20);not null;comment:用户ID"` //name
	VideoId int64 `gorm:"type:bigint(20);not null;comment:视频ID"` //name
}

func (c *Collection) VideoCollection(db *gorm.DB) error {
	return db.Create(&c).Error
}
