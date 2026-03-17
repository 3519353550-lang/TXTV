package logic

import (
	"context"
	"zgsi/ks/TXTV/user/user"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PassVideoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPassVideoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PassVideoLogic {
	return &PassVideoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PassVideoLogic) PassVideo(req *types.PassVideoReq) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line

	data, err := l.svcCtx.UserRpc.PassVideo(l.ctx, &user.PassVideoRequest{
		Status: req.Status,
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
