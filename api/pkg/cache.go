package pkg

import (
	"context"
	"fmt"
	"time"
	"zgsi/ks/TXTV/user/appconfig"
)

var ctx = context.Background()

func AddToken(userId int64, token string) error {

	key := fmt.Sprintf("token:%d", userId)

	err := appconfig.Rdb.HSet(ctx, key, "token", token).Err()
	if err != nil {
		return nil
	}
	return appconfig.Rdb.Expire(ctx, key, time.Hour*2).Err()
}
