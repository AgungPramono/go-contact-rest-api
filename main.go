package main

import (
	"fmt"
	"go-contact-rest-api/config"
)

func main() {

	viperConfig := config.NewViper()
	log := config.NewLogger(viperConfig)
	db := config.NewDatabase(viperConfig, log)
	validate := config.NewValidator(viperConfig)
	app := config.NewFiber(viperConfig)
	redis := config.NewRedis(viperConfig)

	config.Bootstrap(&config.BootstrapConfig{
		Config:      viperConfig,
		Log:         log,
		DB:          db,
		Validate:    validate,
		App:         app,
		RedisClient: redis,
	})

	webPort := viperConfig.GetInt("web.port")
	err := app.Listen(fmt.Sprintf(":%d", webPort))
	if err != nil {
		log.Fatal("failed start server %v", err)
	}
}
