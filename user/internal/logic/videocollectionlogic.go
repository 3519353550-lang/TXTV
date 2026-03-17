package logic

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"zgsi/ks/TXTV/user/appconfig"
	"zgsi/ks/TXTV/user/model"

	"zgsi/ks/TXTV/user/internal/svc"
	"zgsi/ks/TXTV/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type VideoCollectionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewVideoCollectionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VideoCollectionLogic {
	return &VideoCollectionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *VideoCollectionLogic) VideoCollection(in *user.VideoCollectionRequest) (*user.VideoCollectionResponse, error) {
	// todo: add your logic here and delete this line
	// 视频收藏
	var video model.Video
	// 检查视频是否存在
	if _, err := video.FindVideoById(appconfig.DB, in.VideoId); err != nil {
		return nil, errors.New("视频不存在")
	}
	videoCollection := model.Collection{
		//Model:   gorm.Model{},
		UserId:  in.UserId,
		VideoId: in.VideoId,
	}
	begin := appconfig.DB.Begin()
	if err := videoCollection.VideoCollection(begin); err != nil {
		begin.Rollback()
		return nil, err
	}

	err := begin.Model(&video).Update("collection_num", gorm.Expr("collection_num + ?", 1)).Error
	if err != nil {
		begin.Rollback()
		return nil, err
	}
	begin.Commit()
	return &user.VideoCollectionResponse{
		Success: true,
	}, nil
}
