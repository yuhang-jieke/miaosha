package inits

import (
	"context"
	"fmt"
	"miaosha/service/basic/config"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

func RedisInit() {
	conf := config.GlobalConf.Redis
	Addr := fmt.Sprintf("%s:%d", conf.Host, conf.Port)
	config.Rdb = redis.NewClient(&redis.Options{
		Addr:     Addr,
		Password: conf.Password, // no password set
		DB:       0,             // use default DB
	})

	err := config.Rdb.Ping(ctx).Err()
	if err != nil {
		panic("redis连接失败")
	}
	fmt.Println("redis连接成功")

}
