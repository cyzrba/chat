package config

import (
	"fmt"
	"github.com/spf13/viper"
)

type TomlConfig struct {
	AppName		string
	PostgreSQL PostgreSQLConfig
	Log 		LogConfig
	StaticPath  PathConfig
	MsgChannelType MsgChannelType
}

// PostgreSQL相关配置
type PostgreSQLConfig struct {
	Host        string
	User        string
	Name        string
	Password    string
	Port        int
	TablePrefix string
}

// 日志保存地址
type LogConfig struct {
	Path 		string
	Level 		string
}

// 相关地址信息，例如静态文件地址
type PathConfig struct {
	FilePath 		string
}

type MsgChannelType struct {
	ChannelType string
	KafkaHosts  string
	KafkaTopic  string
}

var config TomlConfig

func init() {
	// 设置文件名
	viper.SetConfigName("config")
	// 设置文件类型
	viper.SetConfigType("toml")
	// 设置文件路径，可以多个viper会根据设置顺序依次查找
	viper.AddConfigPath(".")
	viper.AutomaticEnv()
	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("fatal error config file: %s", err))
	}
	viper.Unmarshal(&config)
}

func GetConfig() TomlConfig {
	return config
}