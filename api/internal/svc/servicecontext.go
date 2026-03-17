package svc

import (
	"api/internal/config"
	"api/internal/middleware"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"zgsi/ks/TXTV/user/userclient"
)

type ServiceContext struct {
	Config   config.Config
	AuthType rest.Middleware
	UserRpc  userclient.User
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:   c,
		AuthType: middleware.NewAuthTypeMiddleware().Handle,
		UserRpc:  userclient.NewUser(zrpc.MustNewClient(c.UserRpc)),
	}
}
