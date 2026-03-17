package logic

import (
	"context"
	"zgsi/ks/TXTV/user/appconfig"
	"zgsi/ks/TXTV/user/model"

	"zgsi/ks/TXTV/user/internal/svc"
	"zgsi/ks/TXTV/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type VideoPreciseSearchLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewVideoPreciseSearchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VideoPreciseSearchLogic {
	return &VideoPreciseSearchLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *VideoPreciseSearchLogic) VideoPreciseSearch(in *user.VideoPreciseSearchRequest) (*user.VideoPreciseSearchResponse, error) {
	// todo: add your logic here and delete this line

	// 视频精准搜索
	var video model.Video
	list, _ := video.FindVideoById(appconfig.DB, in.VideoId)
	return &user.VideoPreciseSearchResponse{
		Video: list,
	}, nil
}
