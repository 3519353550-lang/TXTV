package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"zgsi/ks/TXTV/user/RabbitMQ"
	"zgsi/ks/TXTV/user/appconfig"
	"zgsi/ks/TXTV/user/model"
	"zgsi/ks/TXTV/user/request"

	"zgsi/ks/TXTV/user/internal/svc"
	"zgsi/ks/TXTV/user/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type VideoPublishLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewVideoPublishLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VideoPublishLogic {
	return &VideoPublishLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *VideoPublishLogic) VideoPublish(in *user.VideoPublishRequest) (*user.VideoPublishResponse, error) {
	// todo: add your logic here and delete this line

	video := model.Video{
		//Model:         gorm.Model{},
		Name:         in.Name,
		UserId:       in.UserId,
		Introduction: in.Introduction,
		Url:          in.Url,
		Type:         in.Type,
	}

	if err := video.VideoPublish(appconfig.DB); err != nil {
		return nil, errors.New("视频添加失败")
	}

	publishRequest := request.VideoPublishRequest{
		VideoId: int64(video.ID),
		Status:  in.Status,
	}
	marshal, err := json.Marshal(publishRequest)
	if err != nil {
		return nil, err
	}
	rabbitmq := RabbitMQ.NewRabbitMQSimple(RabbitMQ.VideoPublish)
	rabbitmq.PublishSimple(string(marshal))
	fmt.Println("发送成功！")
	return &user.VideoPublishResponse{
		Success: true,
	}, nil
}
