package logic

import (
	"context"
	"zgsi/ks/TXTV/user/user"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type VideoPreciseSearchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewVideoPreciseSearchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VideoPreciseSearchLogic {
	return &VideoPreciseSearchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *VideoPreciseSearchLogic) VideoPreciseSearch(req *types.VideoPreciseSearchReq) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	data, err := l.svcCtx.UserRpc.VideoPreciseSearch(l.ctx, &user.VideoPreciseSearchRequest{
		VideoId: req.VideoId,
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
