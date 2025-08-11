package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

func NewViper() *viper.Viper {
	config := viper.New()

	// Determine which config file to use
	configFile := "config.json"
	if appEnv := os.Getenv("APP_ENV"); appEnv == "docker" {
		configFile = "config.docker.json"
	}

	// Set config file name without extension
	configName := configFile[:len(configFile)-len(filepath.Ext(configFile))]
	config.SetConfigName(configName)
	config.SetConfigType("json")

	// Add config paths - check root directory first, then config directory
	config.AddConfigPath(".")
	config.AddConfigPath("./config/")

	// Enable reading from environment variables
	config.AutomaticEnv()

	// Map environment variables to config keys
	config.BindEnv("database.host", "DB_HOST")
	config.BindEnv("database.port", "DB_PORT")
	config.BindEnv("database.name", "DB_NAME")
	config.BindEnv("database.username", "DB_USERNAME")
	config.BindEnv("database.password", "DB_PASSWORD")
	config.BindEnv("web.port", "WEB_PORT")

	err := config.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("fatal error config file: %w", err))
	}

	fmt.Printf("Using config file: %s\n", config.ConfigFileUsed())
	return config
}
