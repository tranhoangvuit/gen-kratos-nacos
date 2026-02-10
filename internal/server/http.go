package server

import (
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/http"

	v1 "github.com/tranhoangvuit/gen-kratos-nacos/api/greeter/v1"
	"github.com/tranhoangvuit/gen-kratos-nacos/internal/conf"
	"github.com/tranhoangvuit/gen-kratos-nacos/internal/service"
)

func NewHTTPServer(cfg *conf.Config, greeter *service.GreeterService) *http.Server {
	srv := http.NewServer(
		http.Address(cfg.Server.HTTP.Addr),
		http.Middleware(
			recovery.Recovery(),
		),
	)
	v1.RegisterGreeterHTTPServer(srv, greeter)
	return srv
}
