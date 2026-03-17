package pkg

import (
	"context"
	"fmt"
	"zgsi/ks/TXTV/user/appconfig"
)

var ctx = context.Background()

func IsLogin(userId int64) bool {
	key := fmt.Sprintf("token:%d", userId)

	return appconfig.Rdb.HGet(ctx, key, "token").Val() == ""

}

func DelToken(userId int64) error {
	key := fmt.Sprintf("token:%d", userId)
	return appconfig.Rdb.Del(ctx, key).Err()
}
