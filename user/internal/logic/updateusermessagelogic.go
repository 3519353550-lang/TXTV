package logic

import (
	"context"
	"errors"
	"zgsi/ks/TXTV/user/appconfig"
	"zgsi/ks/TXTV/user/model"

	"zgsi/ks/TXTV/user/internal/svc"
	"zgsi/ks/TXTV/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateUserMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserMessageLogic {
	return &UpdateUserMessageLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdateUserMessageLogic) UpdateUserMessage(in *user.UpdateUserMessageRequest) (*user.UpdateUserMessageResponse, error) {
	// todo: add your logic here and delete this line
	result, _ := appconfig.Rdb.Get(l.ctx, in.Mobile).Result()
	if result != in.Code {
		return nil, errors.New("验证码错误")
	}

	var users model.User

	if err := users.FindUserById(appconfig.DB, in.UserId); err != nil {
		return nil, err
	}
	if users.ID == 0 {
		return nil, errors.New("用户不存在")
	}

	users.Mobile = in.Mobile
	users.Username = in.Username

	if err := users.UpdateUserMessage(appconfig.DB); err != nil {
		return nil, errors.New("修改用户信息失败")
	}

	return &user.UpdateUserMessageResponse{
		Success: true,
	}, nil
}
