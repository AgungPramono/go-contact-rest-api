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

	config.Bootstrap(&config.BootstrapConfig{
		Config:   viperConfig,
		Log:      log,
		DB:       db,
		Validate: validate,
		App:      app,
	})

	webPort := viperConfig.GetInt("web.port")
	err := app.Listen(fmt.Sprintf(":%d", webPort))
	if err != nil {
		log.Fatal("failed start server %v", err)
	}
	//
	//app := fiber.New()
	//db, _ := config.ConnectDB()
	//
	//userRepository := repository.NewUserRepository()
	//contactRepository := repository.NewContactRepositoryImpl()
	//addressRepository := repository.NewAddressRepositoryImpl()
	//
	//userService := service.NewUserService(userRepository, db, validate)
	//authService := service.NewAuthService(userRepository, db, validate)
	//addressService := service.NewAddressService(addressRepository, contactRepository, db, validate)
	//contactService := service.NewContactService(contactRepository, db, validate)
	//
	//userController := controller.NewUserController(userService)
	//authController := controller.NewAuthController(authService)
	//contactController := controller.NewContactController(contactService)
	//addressController := controller.NewAddressController(addressService)
	//
	//handler := helper.Handler{
	//	UserController:    *userController,
	//	AuthController:    *authController,
	//	ContactController: *contactController,
	//	AddressController: *addressController,
	//}
	//
	//helper.SetupRouter(app, &handler, userService)
	//
	//app.Listen(":8080")
}
