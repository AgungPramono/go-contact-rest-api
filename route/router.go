package route

import (
	"go-contact-rest-api/controller"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

type RouterConfig struct {
	App               *fiber.App
	UserController    *controller.UserController
	AuthController    *controller.AuthController
	ContactController *controller.ContactController
	AddressController *controller.AddressController
	HelloController   *controller.HelloController
	AuthMiddleware    fiber.Handler
}

func setupHeader(app *fiber.App) fiber.Router {
	return app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:8081",
		AllowHeaders: "X-Api-Token, Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, PATCH",
	}))
}

func (h *RouterConfig) Setup() {
	setupHeader(h.App)
	h.setupGuestRoute()
	h.setupAuthRoute()
}

func (h *RouterConfig) setupGuestRoute() {
	h.App.Post("/api/auth/login", h.AuthController.Login)
	h.App.Post("/api/users", h.UserController.Register)
}

func (h *RouterConfig) setupAuthRoute() {

	api := h.App.Group("/api", h.AuthMiddleware)
	api.Patch("/users/current", h.UserController.Update)
	api.Get("/users/current", h.UserController.Get)
	api.Get("/hello", h.HelloController.SayHello)

	api.Delete("/auth/logout", h.AuthController.Logout)

	api.Post("/contacts", h.ContactController.Create)
	api.Get("/contacts/:id", h.ContactController.GetContact)
	api.Put("/contacts/:id", h.ContactController.Update)
	api.Delete("/contacts/:id", h.ContactController.Delete)
	api.Get("/contacts", h.ContactController.SearchContact)

	api.Get("/contacts/:idContact/addresses", h.AddressController.ListAll)
	api.Post("/contacts/:idContact/addresses", h.AddressController.Create)
	api.Put("/contacts/:idContact/addresses/:idAddress", h.AddressController.Update)
	api.Delete("/contacts/:idContact/addresses/:idAddress", h.AddressController.Delete)
	api.Get("/contacts/:idContact/addresses/:idAddress", h.AddressController.Get)
}
