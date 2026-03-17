package logic

import (
	"context"
	"errors"
	"zgsi/ks/TXTV/user/appconfig"
	"zgsi/ks/TXTV/user/internal/svc"
	"zgsi/ks/TXTV/user/model"
	"zgsi/ks/TXTV/user/pkg"
	"zgsi/ks/TXTV/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type RealUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRealUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RealUserLogic {
	return &RealUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RealUserLogic) RealUser(in *user.RealUserRequest) (*user.RealUserResponse, error) {
	// todo: add your logic here and delete this line
	var users model.User

	if err := users.FindUserByUsername(appconfig.DB, in.Username); err != nil {
		return nil, err
	}
	if users.ID == 0 {
		return nil, errors.New("用户不存在")
	}

	var realMessage model.RealMessage

	if err := realMessage.FindRealMessageByUserId(appconfig.DB, users.ID); err != nil {
		return nil, err
	}
	if realMessage.ID == 0 {
		return nil, errors.New("用户不存在")
	}

	message := pkg.RealMessage(in.IdCard, in.RealName)
	if !message.Result.Isok {
		return nil, errors.New("实名认证失败")
	}

	realMessage.RealName = in.RealName
	realMessage.RealIDCard = in.IdCard
	db := appconfig.DB.Begin()
	if err := realMessage.UpdateRealMessage(db); err != nil {
		db.Rollback()
		return nil, err
	}

	users.Status = 1
	if err := users.UpdateUsersStatus(db); err != nil {
		db.Rollback()
		return nil, err
	}
	db.Commit()

	return &user.RealUserResponse{
		Success: true,
	}, nil
}
