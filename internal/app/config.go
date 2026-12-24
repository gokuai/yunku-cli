package app

import (
	"os"
	"path/filepath"

	"github.com/gokuai/yunku-cli/pkg/configmeta"
	"github.com/gokuai/yunku-cli/pkg/edition"
)

func init() {
	configmeta.Register(configmeta.ConfigItem{
		Name:         "YKC_CONFIG_DIR",
		Category:     configmeta.CategoryCore,
		Description:  "覆盖默认配置目录 (~/.ykc)",
		DefaultValue: "~/.ykc",
		Example:      "/opt/ykc/config",
	})
	configmeta.Register(configmeta.ConfigItem{
		Name:         "YKC_KEYCHAIN_SERVICE",
		Category:     configmeta.CategoryCore,
		Description:  "覆盖 token 存储使用的 keychain 服务名 (默认 ykc-cli)，主要用于测试隔离",
		DefaultValue: "ykc-cli",
		Example:      "ykc-cli-test",
	})
}

// Build-time variables injected via ldflags when available.
var (
	buildTime = "unknown"
	gitCommit = "unknown"

	// 编译期注入的默认凭证（release 构建由 CI 通过 ldflags 提供），
	// 优先级低于环境变量、高于本地缓存。
	defaultUserClientID     string
	defaultUserClientSecret string
	defaultOAuthClientID    string
)

// envOrDefault 读取环境变量，为空时回退到编译期注入的默认值。
func envOrDefault(name, defaultValue string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return defaultValue
}

func defaultConfigDir() string {
	if envDir := os.Getenv("YKC_CONFIG_DIR"); envDir != "" {
		return envDir
	}
	if fn := edition.Get().ConfigDir; fn != nil {
		return fn()
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return exeRelativeConfigDir()
	}
	return filepath.Join(homeDir, ".ykc")
}

func exeRelativeConfigDir() string {
	exePath, err := os.Executable()
	if err != nil {
		return ".ykc"
	}
	realPath, err := filepath.EvalSymlinks(exePath)
	if err != nil {
		realPath = exePath
	}
	return filepath.Join(filepath.Dir(realPath), ".ykc")
}
