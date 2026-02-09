package registry

import (
	"github.com/go-kratos/kratos/contrib/registry/nacos/v2"
	"github.com/go-kratos/kratos/v2/registry"
	nacosClients "github.com/nacos-group/nacos-sdk-go/clients"
	nacosConstant "github.com/nacos-group/nacos-sdk-go/common/constant"
	nacosVo "github.com/nacos-group/nacos-sdk-go/vo"

	"github.com/tranhoangvuit/gen-kratos-nacos/internal/conf"
)

func NewRegistry(cfg *conf.Config) (registry.Registrar, error) {
	sc := []nacosConstant.ServerConfig{
		*nacosConstant.NewServerConfig(cfg.Nacos.Addr, cfg.Nacos.Port),
	}

	cc := nacosConstant.ClientConfig{
		NamespaceId:         cfg.Nacos.Namespace,
		TimeoutMs:           5000,
		NotLoadCacheAtStart: true,
		LogLevel:            "warn",
	}

	client, err := nacosClients.NewNamingClient(
		nacosVo.NacosClientParam{
			ClientConfig:  &cc,
			ServerConfigs: sc,
		},
	)
	if err != nil {
		return nil, err
	}

	return nacos.New(client), nil
}
