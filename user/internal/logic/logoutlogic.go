package logic

import (
	"context"
	"errors"
	"zgsi/ks/TXTV/user/pkg"

	"zgsi/ks/TXTV/user/internal/svc"
	"zgsi/ks/TXTV/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type LogoutLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LogoutLogic) Logout(in *user.LogoutRequest) (*user.LogoutResponse, error) {
	// todo: add your logic here and delete this line

	if pkg.IsLogin(in.UserId) {
		return nil, errors.New("用户未登录")
	}

	if pkg.DelToken(in.UserId) != nil {
		return nil, errors.New("退出登录失败")
	}

	return &user.LogoutResponse{
		Success: true,
	}, nil
}
