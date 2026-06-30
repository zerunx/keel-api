package bootstrap

import (
	"log"

	"nova-api/internal/redis"
)

func InitRedis() {

	if err := redis.Init(); err != nil {
		log.Fatal(err)
	}
}
