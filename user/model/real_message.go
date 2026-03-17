package model

import "gorm.io/gorm"

type RealMessage struct {
	gorm.Model
	UserId     int64  `gorm:"type:bigint(20);not null;comment:用户ID"`
	RealName   string `gorm:"type:varchar(30);not null;comment:真实姓名"`
	RealIDCard string `gorm:"type:varchar(30);not null;comment:真实身份证号"`
}

func (m *RealMessage) FindRealMessageByUserId(db *gorm.DB, id uint) error {
	return db.Where("user_id = ?", id).Limit(1).Find(&m).Error
}

func (m *RealMessage) AddRealMessage(db *gorm.DB) error {
	return db.Save(&m).Error
}

func (m *RealMessage) UpdateRealMessage(db *gorm.DB) error {
	return db.Save(&m).Error
}
