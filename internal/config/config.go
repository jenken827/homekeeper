package config

import (
	"fmt"

	"os"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
	"jenken827.com/jenken827/homekeeper/globals"
	"jenken827.com/jenken827/homekeeper/internal/models"
)

var cfg *models.Config

// Init 配置初始化
func Init() {
	initViper()
	cfg = defaultConfig()
	if err := viper.Unmarshal(cfg, func(dc *mapstructure.DecoderConfig) {
		dc.TagName = "yaml"
	}); err != nil {
		panic(fmt.Errorf("fatal error config file: %v", err))
	}

}

// GetConfig 获取配置
func GetConfig() *models.Config {
	return cfg
}

func initViper() {
	checkConfigFile()

	viper.SetConfigFile(globals.ConfigPath)

	if err := viper.ReadInConfig(); err != nil {
		panic(fmt.Errorf("read config file: %v, err: %v ", globals.ConfigPath, err))
	}

}

func checkConfigFile() {
	fmt.Printf("config path: %s\n", globals.ConfigPath)
	stat, err := os.Stat(globals.ConfigPath)
	if err != nil {
		panic(fmt.Errorf("parse config file: %v err: %v", globals.ConfigPath, err))
	}
	if stat.IsDir() {
		panic(fmt.Sprintf("config file: %v is a directory", globals.ConfigPath))
	}

}

func defaultConfig() *models.Config {
	return &models.Config{
		// 监听地址与端口
		Schema: models.Schema{
			Addr: "127.0.0.1",
			Port: 10980,
		},
		DB: models.DB{
			Type:     "sqlite3",
			Addr:     "",
			Port:     0,
			User:     "",
			Password: "",
			Name:     "ga.db",
		},

		Log: models.Log{
			Level:      "warning",
			Filename:   "logs/log.log",
			LocalTime:  true,
			MaxSize:    10,
			MaxAge:     7,
			MaxBackups: 10,
			Compress:   false,
		},

		Cors: models.Cors{
			AllowOrigins: []string{"*"},
			AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "HEAD"},
			AllowHeaders: []string{"*"},
		},

		Mcp: models.Mcp{
			Path:               "/mcp",
			AllowWrite:         false,
			CallTimeoutSeconds: 30,
			TokenRatePerMinute: 120,
		},

		Agent: models.Agent{
			MaxRounds:      4,
			TimeoutSeconds: 60,
		},

		Amap: models.Amap{
			BaseURL: "https://restapi.amap.com",
		},

		// OIDC 默认关闭；作用域与自动建号默认值写入默认配置，YAML 未写时沿用
		Auth: models.Auth{
			OIDC: models.OIDC{
				Scopes:                 []string{"openid", "profile", "email"},
				AutoCreateUsers:        boolPtr(true),
				LinkExistingByUsername: boolPtr(true),
			},
		},
	}

}

func boolPtr(v bool) *bool { return &v }
