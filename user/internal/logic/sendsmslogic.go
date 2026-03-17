package logic

import (
	"context"
	"errors"
	"math/rand"
	"strconv"
	"time"
	"zgsi/ks/TXTV/user/appconfig"
	"zgsi/ks/TXTV/user/pkg"

	"zgsi/ks/TXTV/user/internal/svc"
	"zgsi/ks/TXTV/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendSmsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSendSmsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendSmsLogic {
	return &SendSmsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SendSmsLogic) SendSms(in *user.SendSmsRequest) (*user.SendSmsResponse, error) {
	// todo: add your logic here and delete this line

	ints, _ := appconfig.Rdb.Get(l.ctx, "sms"+in.Mobile).Int()
	if ints >= 1 {
		return nil, errors.New("1分钟之内只能发送一次")
	}
	code := rand.Intn(900000) + 100000

	sms, err := pkg.SendSms(in.Mobile, strconv.Itoa(code))
	if err != nil {
		return nil, err
	}
	if sms.Code != 2 {
		return nil, errors.New(sms.Msg)
	}

	appconfig.Rdb.Set(l.ctx, in.Mobile, code, time.Minute*5)

	appconfig.Rdb.Set(l.ctx, "sms"+in.Mobile, 1, time.Minute*1)
	return &user.SendSmsResponse{
		Success: true,
	}, nil
}
