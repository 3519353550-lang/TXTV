package pkg

import (
	"crypto/md5"
	"fmt"
	"gorm.io/gorm"
	"regexp"
)

func MD5(str string) string {
	data := []byte(str)
	has := md5.Sum(data)
	return fmt.Sprintf("%x", has) //将[]byte转成16进制
}
func Paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {

		if page <= 0 {
			page = 1
		}

		switch {
		case pageSize > 100:
			pageSize = 100
		case pageSize <= 0:
			pageSize = 12
		}

		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}

func Regular(password string) bool {
	matchString := regexp.MustCompile(`^[0-9a-zA-Z]{8,}$`).MatchString(password)
	return matchString
}
