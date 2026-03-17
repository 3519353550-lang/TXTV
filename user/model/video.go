package model

import (
	"gorm.io/gorm"
	"zgsi/ks/TXTV/user/pkg"
	"zgsi/ks/TXTV/user/user"
)

type Video struct {
	gorm.Model
	Name          string `gorm:"type:varchar(50);uniqueIndex;not null;comment:视频名称"`
	UserId        int64  `gorm:"type:bigint(20);not null;comment:用户ID"`
	Introduction  string `gorm:"type:varchar(255);not null;comment:视频简介"`
	Url           string `gorm:"type:varchar(255);not null;comment:视频URL"`
	Type          int64  `gorm:"type:tinyint(1);not null;default:0;comment:视频类型 0:普通视频 1:广告视频"`
	CollectionNum int64  `gorm:"type:bigint(20);not null;default:0;comment:收藏数"`
	Status        int64  `gorm:"type:tinyint(1);not null;default:0;comment:视频状态 0:待审核 1:审核通过 2:审核拒绝"`
}

func (v *Video) VideoList(db *gorm.DB, in *user.VideoListRequest) (list []*user.Video) {

	/*
	 `videos`.`name`,
	  `videos`.`user_id`,
	  `videos`.`url`,
	  `videos`.`status`,
	  `videos`.`id` AS id,
	  `videos`.created_at AS CreateTime,
	  `videos`.`collection_num` AS CollectionNum
	  `videos`.`type` AS Type,
	*/
	tx := db.Debug().Model(&Video{}).Select("`videos`.`name`",
		"`videos`.`user_id`",
		"`videos`.`url`",
		"`videos`.`status`",
		"`videos`.`id` AS id",
		"`videos`.created_at AS CreateTime",
		"`videos`.`collection_num` AS CollectionNum",
		"`videos`.`type` AS Type").Scopes(pkg.Paginate(int(in.Page), int(in.Size)))
	if in.SortType == 0 {
		tx.Order("collection_num desc")
	} else {
		tx.Order("created_at desc")
	}
	tx.Find(&list)
	return
}

func (v *Video) VideoSearch(db *gorm.DB, in *user.VideoSearchRequest) (list []*user.Video) {

	db.Debug().Model(&Video{}).Select("`videos`.`name`",
		"`videos`.`user_id`",
		"`videos`.`url`",
		"`videos`.`status`",
		"`videos`.`id` AS id",
		"`videos`.created_at AS CreateTime",
		"`videos`.`collection_num` AS CollectionNum",
		"`videos`.`type` AS Type").
		Where("name like ? or introduction like ?", "%"+in.Name+"%", "%"+in.Introduction+"%").
		Find(&list)
	return
}

func (v *Video) FindVideoById(db *gorm.DB, id int64) (list *user.Video, err error) {
	err = db.Debug().Model(&Video{}).Select("`videos`.`name`",
		"`videos`.`user_id`",
		"`videos`.`url`",
		"`videos`.`status`",
		"`videos`.`id` AS id",
		"`videos`.created_at AS CreateTime",
		"`videos`.`collection_num` AS CollectionNum",
		"`videos`.`type` AS Type").Where("id = ?", id).First(&list).Error
	return
}

func (v *Video) VideoPublish(db *gorm.DB) error {
	return db.Debug().Create(v).Error
}

func (v *Video) FindVideoByStatus(db *gorm.DB, status int64) (list []*user.Video) {
	tx := db.Debug().Model(&Video{}).Select("`videos`.`name`",
		"`videos`.`user_id`",
		"`videos`.`url`",
		"`videos`.`status`",
		"`videos`.`id` AS id",
		"`videos`.created_at AS CreateTime",
		"`videos`.`collection_num` AS CollectionNum",
		"`videos`.`type` AS Type")
	if status == 0 {
		tx.Where("status = 1")
	} else {
		tx.Where("status = ?", status)
	}

	tx.Find(&list)
	return
}

func (v *Video) UpdateVideo(db *gorm.DB) error {
	return db.Save(v).Error
}
