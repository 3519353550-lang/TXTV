package logic

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"zgsi/ks/TXTV/user/appconfig"
	"zgsi/ks/TXTV/user/model"
	"zgsi/ks/TXTV/user/pkg"

	"zgsi/ks/TXTV/user/internal/svc"
	"zgsi/ks/TXTV/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpPasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpPasswordLogic {
	return &UpPasswordLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpPasswordLogic) UpPassword(in *user.UpPasswordRequest) (*user.UpPasswordResponse, error) {
	// todo: add your logic here and delete this line
	result, _ := appconfig.Rdb.Get(l.ctx, in.Mobile).Result()
	if result != in.Code {
		return nil, errors.New("验证码错误")
	}

	var users model.User

	if err := users.FindUserByMobile(appconfig.DB, in.Mobile); err != nil {
		return nil, err
	}

	if users.ID == 0 {
		return nil, errors.New("用户不存在")
	}

	if in.Password != in.NewPassword {
		return nil, errors.New("两次密码不一致")
	}
	newString := uuid.NewString()
	users.Password = pkg.MD5(in.NewPassword)
	users.Salt = newString[:8]
	if err := users.UpdateUser(appconfig.DB); err != nil {
		return nil, errors.New("密码修改失败")
	}

	return &user.UpPasswordResponse{
		Success: true,
	}, nil
}
