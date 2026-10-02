package globals

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
)

var (
	// DataDir 数据目录
	DataDir string
	// ConfigPath 配置文件路径
	ConfigPath string
	// Version 版本号（编译时通过 -ldflags -X 注入）
	Version string
)

// ValidateConfig 校验必需的全局参数
func ValidateConfig() error {
	if DataDir == "" && ConfigPath == "" {
		return fmt.Errorf("error: at least one of -dir or -config must be specified")
	}
	return nil
}

// NormalizePath 规范化路径：相对路径按当前工作目录展开，并在需要时创建数据目录
func NormalizePath() {
	if !filepath.IsAbs(DataDir) {
		wd, err := os.Getwd()
		if err != nil {
			panic(err)
		}
		DataDir = path.Join(wd, DataDir)
		if _, err := os.Stat(DataDir); os.IsNotExist(err) {
			er := os.MkdirAll(DataDir, 0755)
			if er != nil {
				panic(er)
			}
		}
	}
	if !filepath.IsAbs(ConfigPath) {
		ConfigPath = path.Join(DataDir, "config.yaml")
	}
}
