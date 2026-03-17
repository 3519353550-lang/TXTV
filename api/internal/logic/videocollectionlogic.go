package logic

import (
	"context"
	"zgsi/ks/TXTV/user/user"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type VideoCollectionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewVideoCollectionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VideoCollectionLogic {
	return &VideoCollectionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *VideoCollectionLogic) VideoCollection(req *types.VideoCollectionReq) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	data, err := l.svcCtx.UserRpc.VideoCollection(l.ctx, &user.VideoCollectionRequest{
		VideoId: req.VideoId,
		UserId:  req.UserId,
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
