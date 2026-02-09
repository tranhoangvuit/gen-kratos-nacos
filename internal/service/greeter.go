package service

import (
	"context"
	"fmt"

	v1 "github.com/tranhoangvuit/gen-kratos-nacos/api/greeter/v1"
)

type GreeterService struct {
	v1.UnimplementedGreeterServer
}

func NewGreeterService() *GreeterService {
	return &GreeterService{}
}

func (s *GreeterService) SayHello(ctx context.Context, req *v1.HelloRequest) (*v1.HelloReply, error) {
	return &v1.HelloReply{
		Message: fmt.Sprintf("Hello %s from Kratos + Nacos!", req.Name),
	}, nil
}
