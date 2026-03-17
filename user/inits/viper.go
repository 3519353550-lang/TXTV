package inits

import (
	"fmt"
	"github.com/spf13/viper"
	"zgsi/ks/TXTV/user/appconfig"
)

func InitVip() {
	viper.SetConfigFile("../user/appconfig/dev.yaml")
	viper.ReadInConfig()
	viper.Unmarshal(&appconfig.AddConf)
	fmt.Println("动态配置加载成功", appconfig.AddConf)
}
