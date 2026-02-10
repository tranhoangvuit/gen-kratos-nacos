package main

import (
	"flag"
	"log"

	"dubbo.apache.org/dubbo-go/v3"
	"dubbo.apache.org/dubbo-go/v3/protocol"
	"dubbo.apache.org/dubbo-go/v3/registry"

	_ "dubbo.apache.org/dubbo-go/v3/imports"

	v1 "github.com/tranhoangvuit/gen-kratos-nacos/api/greeter/v1"
	"github.com/tranhoangvuit/gen-kratos-nacos/internal/conf"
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

	ins, err := dubbo.NewInstance(
		dubbo.WithName(cfg.Dubbo.Name),
		dubbo.WithRegistry(
			registry.WithNacos(),
			registry.WithAddress(cfg.Dubbo.Registry.Address),
			registry.WithNamespace(cfg.Dubbo.Registry.Namespace),
		),
		dubbo.WithProtocol(
			protocol.WithTriple(),
			protocol.WithPort(cfg.Dubbo.Protocol.Port),
		),
	)
	if err != nil {
		log.Fatalf("failed to create dubbo instance: %v", err)
	}

	srv, err := ins.NewServer()
	if err != nil {
		log.Fatalf("failed to create server: %v", err)
	}

	greeterSvc := service.NewGreeterService()
	if err := v1.RegisterGreeterHandler(srv, greeterSvc); err != nil {
		log.Fatalf("failed to register greeter handler: %v", err)
	}

	if err := srv.Serve(); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
