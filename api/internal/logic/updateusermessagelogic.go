package logic

import (
	"context"
	"zgsi/ks/TXTV/user/user"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserMessageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateUserMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserMessageLogic {
	return &UpdateUserMessageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateUserMessageLogic) UpdateUserMessage(req *types.UpdateUserMessageReq) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	data, err := l.svcCtx.UserRpc.UpdateUserMessage(l.ctx, &user.UpdateUserMessageRequest{
		UserId:   req.UserId,
		Username: req.Username,
		Mobile:   req.Mobile,
		Code:     req.Code,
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
