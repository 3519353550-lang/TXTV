package appconfig

import (
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

var (
	AddConf AddConfig
	Rdb     *redis.Client
	DB      *gorm.DB
)
