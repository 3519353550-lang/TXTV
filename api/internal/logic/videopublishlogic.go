package logic

import (
	"context"
	"zgsi/ks/TXTV/user/user"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type VideoPublishLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewVideoPublishLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VideoPublishLogic {
	return &VideoPublishLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *VideoPublishLogic) VideoPublish(req *types.VideoPublishReq) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	data, err := l.svcCtx.UserRpc.VideoPublish(l.ctx, &user.VideoPublishRequest{
		Name:         req.Name,
		UserId:       req.UserId,
		Introduction: req.Introduction,
		Url:          req.Url,
		Type:         req.Type,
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
