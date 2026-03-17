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

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterLogic) Register(in *user.RegisterRequest) (*user.RegisterResponse, error) {
	// todo: add your logic here and delete this line
	//b := len(in.Password) >= 8 && regexp.MustCompile(`^(?=.*[0-9])(?=.*[a-zA-Z])`).MatchString(in.Password)
	//if !b {
	//	return nil, errors.New("密码长度≥8位，包含数字+字母")
	//}

	newString := uuid.NewString()
	Salt := newString[:8]
	users := model.User{
		Username: in.Username,
		Password: pkg.MD5(in.Password + Salt),
		Salt:     Salt,
	}
	db := appconfig.DB.Begin()
	if err := users.Register(db); err != nil {
		db.Rollback()
		return nil, errors.New("注册失败")
	}
	realMessage := model.RealMessage{
		//Model:      gorm.Model{},
		UserId: int64(users.ID),
	}

	if err := realMessage.AddRealMessage(db); err != nil {
		db.Rollback()
		return nil, errors.New("添加实名信息失败")
	}
	db.Commit()
	return &user.RegisterResponse{
		UserId: int64(users.ID),
	}, nil
}
