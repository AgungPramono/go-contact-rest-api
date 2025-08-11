package config

import (
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

func NewRedis(config *viper.Viper) *redis.Client {
	redisClient := redis.NewClient(&redis.Options{
		Addr: config.GetString("redis.host") + ":" + config.GetString("redis.port"),
		//Password: "",
		DB: config.GetInt("redis.db"),
	})

	return redisClient
}
