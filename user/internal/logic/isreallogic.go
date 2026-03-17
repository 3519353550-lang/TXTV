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

type IsRealLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewIsRealLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IsRealLogic {
	return &IsRealLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *IsRealLogic) IsReal(in *user.IsRealRequest) (*user.IsRealResponse, error) {
	// todo: add your logic here and delete this line

	var users model.User

	if err := users.FindUserById(appconfig.DB, in.UserId); err != nil {
		return nil, err
	}
	if users.ID == 0 {
		return nil, errors.New("用户不存在")
	}
	if users.Status != 1 {
		return nil, errors.New("用户未认证")
	}
	return &user.IsRealResponse{
		Success: true,
	}, nil
}
