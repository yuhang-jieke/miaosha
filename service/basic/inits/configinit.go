package inits

import (
	"miaosha/service/basic/config"

	"github.com/spf13/viper"
)

func ConfigInit() {
	viper.SetConfigFile("C:\\Users\\35305\\Desktop\\yuekao\\miaosha\\config.yaml")
	viper.ReadInConfig()
	viper.Unmarshal(&config.GlobalConf)
}
