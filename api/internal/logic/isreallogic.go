package logic

import (
	"context"
	"net/http"
	"zgsi/ks/TXTV/user/user"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type IsRealLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewIsRealLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IsRealLogic {
	return &IsRealLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *IsRealLogic) IsReal(r *http.Request, req *types.IsRealReq) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line

	data, err := l.svcCtx.UserRpc.IsReal(l.ctx, &user.IsRealRequest{
		UserId: req.UserId,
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
