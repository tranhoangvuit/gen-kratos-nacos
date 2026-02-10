package conf

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ServerConfig `yaml:"server"`
	Nacos  NacosConfig  `yaml:"nacos"`
}

type ServerConfig struct {
	HTTP HTTPConfig `yaml:"http"`
}

type HTTPConfig struct {
	Addr string `yaml:"addr"`
}

type NacosConfig struct {
	Addr        string `yaml:"addr"`
	Port        uint64 `yaml:"port"`
	Namespace   string `yaml:"namespace"`
	ServiceName string `yaml:"service_name"`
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
		cfg.Nacos.Addr = addr
	}

	return &cfg, nil
}
