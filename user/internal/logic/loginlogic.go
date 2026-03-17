package logic

import (
	"context"
	"errors"
	"zgsi/ks/TXTV/user/appconfig"
	"zgsi/ks/TXTV/user/model"
	"zgsi/ks/TXTV/user/pkg"

	"zgsi/ks/TXTV/user/internal/svc"
	"zgsi/ks/TXTV/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LoginLogic) Login(in *user.LoginRequest) (*user.LoginResponse, error) {
	// todo: add your logic here and delete this line
	// 1. 校验用户名和密码是否为空
	if in.Password == "" || in.Username == "" {
		return nil, errors.New("用户名或密码为空")
	}

	var users model.User

	if err := users.FindUserByUsername(appconfig.DB, in.Username); err != nil {
		return nil, err
	}
	if users.ID == 0 {
		return nil, errors.New("用户不存在")
	}

	if pkg.MD5(in.Password+users.Salt) != users.Password {
		return nil, errors.New("密码错误")
	}
	return &user.LoginResponse{
		UserId: int64(users.ID),
	}, nil
}
