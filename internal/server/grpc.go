package server

import (
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	v1 "github.com/tranhoangvuit/gen-kratos-nacos/api/greeter/v1"
	"github.com/tranhoangvuit/gen-kratos-nacos/internal/conf"
	"github.com/tranhoangvuit/gen-kratos-nacos/internal/service"
)

func NewGRPCServer(cfg *conf.Config, greeter *service.GreeterService) *grpc.Server {
	srv := grpc.NewServer(
		grpc.Address(cfg.Server.GRPC.Addr),
		grpc.Middleware(
			recovery.Recovery(),
		),
	)
	v1.RegisterGreeterServer(srv, greeter)
	return srv
}
