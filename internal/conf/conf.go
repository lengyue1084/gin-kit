package conf

import (
	"fmt"
	"strings"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"

	"github.com/lengyue1084/gin-kit/pkg/tool"
)

type Conf struct {
	Conf *viper.Viper
}

func NewConf(confFile string) *Conf {
	if ok, err := tool.FileExists(confFile); err != nil || !ok {
		panic("config path missing or inaccessible: " + confFile)
	}

	configViper := viper.New()
	configViper.SetConfigName("config")
	configViper.SetConfigType("yaml")
	configViper.AddConfigPath(confFile)
	configViper.AddConfigPath(".")

	configViper.SetEnvPrefix("GINAPI")
	configViper.AutomaticEnv()
	configViper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	err := configViper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("Fatal error config file: %w \n", err))
	}
	configViper.WatchConfig()
	configViper.OnConfigChange(func(e fsnotify.Event) {
		//todo
		// 记录变更日志
		//if logger != nil {
		//	logger.Info("Config file changed",
		//		zap.String("file", e.Name),
		//		zap.String("operation", e.Op.String()))
		//}

		// viper 会自动更新配置值，但你可能需要：
		// 1. 通知相关组件配置已变更
		// 2. 重新初始化依赖配置的服务
		// 3. 更新全局变量等

		// 示例：通知配置变更
		//notifyConfigChange()
		fmt.Println("Config file changed:", e.Name)
	})
	return &Conf{
		Conf: configViper,
	}
}
