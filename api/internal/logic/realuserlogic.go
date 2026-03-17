package logic

import (
	"context"
	"zgsi/ks/TXTV/user/user"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RealUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRealUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RealUserLogic {
	return &RealUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RealUserLogic) RealUser(req *types.RealUserReq) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	data, err := l.svcCtx.UserRpc.RealUser(l.ctx, &user.RealUserRequest{
		Username: req.Username,
		RealName: req.RealName,
		IdCard:   req.IdCard,
	})

	if err != nil {
		return &types.Response{
			Code: 400,
			Msg:  err.Error(),
			Data: nil,
		}, nil

	}

	return &types.Response{
		Code: 200,
		Msg:  "success",
		Data: data,
	}, nil

}
