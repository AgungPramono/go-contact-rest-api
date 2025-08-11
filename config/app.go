package config

import (
	"go-contact-rest-api/controller"
	"go-contact-rest-api/helper/util"
	"go-contact-rest-api/middleware"
	"go-contact-rest-api/repository"
	route2 "go-contact-rest-api/route"
	"go-contact-rest-api/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB          *gorm.DB
	App         *fiber.App
	Log         *logrus.Logger
	Config      *viper.Viper
	Validate    *validator.Validate
	RedisClient *redis.Client
}

func Bootstrap(config *BootstrapConfig) {
	//setup repository
	userRepository := repository.NewUserRepository(config.Log)
	contactRepository := repository.NewContactRepository(config.Log)
	addressRepository := repository.NewAddressRepository(config.Log)

	tokenUtil := util.NewTokenUtil("9652ihsdify52079rq(*^&&(740Q09845KLHW0Q2", config.RedisClient)

	//setup service
	authService := service.NewAuthService(config.DB, config.Validate, config.Log, userRepository, tokenUtil)
	userService := service.NewUserService(config.DB, config.Log, config.Validate, userRepository)
	contactService := service.NewContactService(config.DB, config.Validate, config.Log, contactRepository)
	addressService := service.NewAddressService(config.DB, config.Validate, config.Log, addressRepository, contactRepository)

	//setup controller
	userController := controller.NewUserController(config.Log, userService)
	authController := controller.NewAuthController(config.Log, authService)
	contactController := controller.NewContactController(config.Log, contactService)
	addressController := controller.NewAddressController(config.Log, addressService)
	helloController := controller.NewHelloController(config.Log)

	//setup middleware
	authMiddleware := middleware.NewAuth(userService, tokenUtil)

	//setup route
	routeConfig := route2.RouterConfig{
		App:               config.App,
		UserController:    userController,
		AuthController:    authController,
		ContactController: contactController,
		AddressController: addressController,
		AuthMiddleware:    authMiddleware,
		HelloController:   helloController,
	}

	routeConfig.Setup()
}
