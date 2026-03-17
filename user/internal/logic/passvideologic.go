package logic

import (
	"context"
	"zgsi/ks/TXTV/user/appconfig"
	"zgsi/ks/TXTV/user/model"

	"zgsi/ks/TXTV/user/internal/svc"
	"zgsi/ks/TXTV/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type PassVideoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPassVideoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PassVideoLogic {
	return &PassVideoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PassVideoLogic) PassVideo(in *user.PassVideoRequest) (*user.PassVideoResponse, error) {
	// todo: add your logic here and delete this line
	var video model.Video
	videos := video.FindVideoByStatus(appconfig.DB, in.Status)

	return &user.PassVideoResponse{
		Videos: videos,
	}, nil
}
