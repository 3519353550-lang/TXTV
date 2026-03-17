package logic

import (
	"context"
	"zgsi/ks/TXTV/user/user"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpPasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpPasswordLogic {
	return &UpPasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpPasswordLogic) UpPassword(req *types.UpPasswordReq) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	data, err := l.svcCtx.UserRpc.UpPassword(l.ctx, &user.UpPasswordRequest{
		Mobile:      req.Mobile,
		Code:        req.Code,
		Password:    req.Password,
		NewPassword: req.NewPassword,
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
