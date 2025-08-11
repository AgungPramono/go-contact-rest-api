package controller

import (
	"go-contact-rest-api/middleware"
	"go-contact-rest-api/web"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type HelloController struct {
	Log *logrus.Logger
}

func NewHelloController(logger *logrus.Logger) *HelloController {
	return &HelloController{
		Log: logger,
	}
}

func (c HelloController) SayHello(ctx *fiber.Ctx) error {
	auth := middleware.GetUser(ctx)
	return ctx.Status(fiber.StatusOK).JSON(web.ApiResponse{Data: "Hallo " + auth.Username, Status: true})
}
