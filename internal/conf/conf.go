package conf

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Dubbo DubboConfig `yaml:"dubbo"`
}

type DubboConfig struct {
	Name     string         `yaml:"name"`
	Protocol ProtocolConfig `yaml:"protocol"`
	Registry RegistryConfig `yaml:"registry"`
}

type ProtocolConfig struct {
	Port int `yaml:"port"`
}

type RegistryConfig struct {
	Address   string `yaml:"address"`
	Namespace string `yaml:"namespace"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Allow env var override for Nacos address (Docker vs local)
	if addr := os.Getenv("NACOS_ADDR"); addr != "" {
		cfg.Dubbo.Registry.Address = fmt.Sprintf("%s:8848", addr)
	}

	return &cfg, nil
}
