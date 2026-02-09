package main

import (
	"flag"
	"log"

	"github.com/go-kratos/kratos/v2"

	"github.com/tranhoangvuit/gen-kratos-nacos/internal/conf"
	"github.com/tranhoangvuit/gen-kratos-nacos/internal/registry"
	"github.com/tranhoangvuit/gen-kratos-nacos/internal/server"
	"github.com/tranhoangvuit/gen-kratos-nacos/internal/service"
)

var configPath string

func init() {
	flag.StringVar(&configPath, "conf", "configs/config.yaml", "config path")
}

func main() {
	flag.Parse()

	cfg, err := conf.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	reg, err := registry.NewRegistry(cfg)
	if err != nil {
		log.Fatalf("failed to create registry: %v", err)
	}

	greeterSvc := service.NewGreeterService()
	grpcSrv := server.NewGRPCServer(cfg, greeterSvc)

	app := kratos.New(
		kratos.Name(cfg.Nacos.ServiceName),
		kratos.Server(grpcSrv),
		kratos.Registrar(reg),
	)

	if err := app.Run(); err != nil {
		log.Fatalf("failed to run app: %v", err)
	}
}
