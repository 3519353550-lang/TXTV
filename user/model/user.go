package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username string `gorm:"type:varchar(30);uniqueIndex;not null;comment:用户名"`
	Password string `gorm:"type:varchar(32);not null;comment:密码"`
	Mobile   string `gorm:"type:char(11);comment:手机号"`
	Status   int64  `gorm:"type:tinyint(1);not null;default:0;comment:实名状态 0:待审核 1:审核通过 2:审核拒绝"`
	Salt     string `gorm:"type:varchar(32);not null;comment:盐"`
}

func (u *User) Register(db *gorm.DB) error {
	return db.Create(&u).Error
}

func (u *User) FindUserByMobile(db *gorm.DB, mobile string) error {
	return db.Where("mobile = ?", mobile).Limit(1).Find(u).Error
}

func (u *User) UpdateUser(db *gorm.DB) error {
	return db.Save(u).Error
}

func (u *User) FindUserByUsername(db *gorm.DB, username string) error {
	return db.Where("username = ?", username).Limit(1).Find(u).Error
}

func (u *User) UpdateUsersStatus(db *gorm.DB) error {
	return db.Save(&u).Error
}

func (u *User) FindUserById(db *gorm.DB, id int64) error {
	return db.Where("id = ?", id).Limit(1).Find(u).Error
}

func (u *User) UpdateUserMessage(db *gorm.DB) error {
	return db.Save(&u).Error
}
