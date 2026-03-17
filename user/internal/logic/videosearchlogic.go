package logic

import (
	"context"
	"zgsi/ks/TXTV/user/appconfig"
	"zgsi/ks/TXTV/user/model"

	"zgsi/ks/TXTV/user/internal/svc"
	"zgsi/ks/TXTV/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type VideoSearchLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewVideoSearchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VideoSearchLogic {
	return &VideoSearchLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *VideoSearchLogic) VideoSearch(in *user.VideoSearchRequest) (*user.VideoSearchResponse, error) {
	// todo: add your logic here and delete this line

	var video model.Video
	list := video.VideoSearch(appconfig.DB, in)

	return &user.VideoSearchResponse{
		Videos: list,
	}, nil
}
