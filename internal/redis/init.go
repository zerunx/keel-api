package redis

import (
	"context"
	"fmt"

	"nova-api/configs"

	goredis "github.com/redis/go-redis/v9"
)

var Redis *goredis.Client

func Init() error {

	client := goredis.NewClient(&goredis.Options{
		Addr: fmt.Sprintf(
			"%s:%d",
			configs.Redis.Host,
			configs.Redis.Port,
		),
		Password: configs.Redis.Password,
		DB:       configs.Redis.DB,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		_ = client.Close()
		return err
	}
	Redis, Client = client, client
	return nil
}
