package bootstrap

import (
	"log"

	"keel-api/internal/redis"
)

func InitRedis() {

	if err := redis.Init(); err != nil {
		log.Fatal(err)
	}
}
