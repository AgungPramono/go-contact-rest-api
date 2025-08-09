package config

import (
	"go-contact-rest-api/controller"
	"go-contact-rest-api/repository"
	"go-contact-rest-api/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB       *gorm.DB
	App      *fiber.App
	Log      *logrus.Logger
	Config   *viper.Viper
	Validate *validator.Validate
}

func Bootstrap(config *BootstrapConfig) {
	//setup repository
	userRepository := repository.NewUserRepository(config.Log)
	contactRepository := repository.NewContactRepository(config.Log)
	addressRepository := repository.NewAddressRepository(config.Log)

	//setup service
	userService := service.NewUserService(config.DB, config.Log, config.Validate, userRepository)
	contactService := service.NewContactService(config.DB, config.Validate, config.Log, contactRepository)
	addressService := service.NewAddressService(config.DB, config.Validate, config.Log, addressRepository, contactRepository)

	//setup controller
	controller.NewUserController(config.Log, userService)
	controller.NewContactController(config.Log, contactService)
	controller.NewAddressController(config.Log, addressService)

	//setup middleware

	//setup route
}
