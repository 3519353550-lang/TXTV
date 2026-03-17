package logic

import (
	"api/pkg"
	"context"
	"net/http"
	"path/filepath"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type VideoUploadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewVideoUploadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VideoUploadLogic {
	return &VideoUploadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *VideoUploadLogic) VideoUpload(req *http.Request) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	file, m, err := req.FormFile("file")
	if err != nil {
		return &types.Response{
			Code: 400,
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	if m.Size > 1024*1024*1024*8 {
		return &types.Response{
			Code: 400,
			Msg:  "要求上传的视频文件大小不得超过8GB。",
			Data: nil,
		}, nil
	}
	ext := filepath.Ext(m.Filename)
	if ext != ".mp4" {
		return &types.Response{
			Code: 400,
			Msg:  "限定仅允许上传mp4格式的视频文件",
			Data: nil,
		}, nil
	}
	upload, err := pkg.VideoUpload(file, m)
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
		Data: upload,
	}, nil
}
