package config

import (
	"fmt"
	"syla/internal/infra/utils"

	"github.com/spf13/viper"
)

type Config struct {
	Model Model `yaml:"model"`
}



// LoadConfig 加载配置文件到 Config 结构体
func LoadConfig() (*Config, error) {
	configPath, err := utils.GetConfigPath()
	if err != nil {
		return nil, fmt.Errorf("获取配置文件路径失败: %w", err)
	}

	v := viper.New()
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &cfg, nil
}
