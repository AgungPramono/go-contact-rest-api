package controller

import (
	"go-contact-rest-api/middleware"
	"go-contact-rest-api/service"
	"go-contact-rest-api/web"
	"go-contact-rest-api/web/request"
	response2 "go-contact-rest-api/web/response"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type UserController struct {
	Log         *logrus.Logger
	UserService *service.UserService
}

func NewUserController(logger *logrus.Logger, userService *service.UserService) *UserController {
	return &UserController{
		Log:         logger,
		UserService: userService,
	}
}

func (usrController *UserController) Register(ctx *fiber.Ctx) error {

	requestUser := new(request.RegisterUserRequest)
	if err := ctx.BodyParser(requestUser); err != nil {
		usrController.Log.Warnf("CreateUser failed: %v", err)
		response := web.ApiResponse{
			Status:  false,
			Message: "invalid requestUser",
			Errors:  err.Error(),
		}
		return ctx.Status(fiber.StatusBadRequest).JSON(response)
	}

	response, err := usrController.UserService.CreateUser(ctx.UserContext(), requestUser)
	if err != nil {
		usrController.Log.Warnf("CreateUser failed: %v", err)
		response := web.ApiResponse{
			Status:  false,
			Message: "CreateUser failed",
			Errors:  err.Error(),
		}
		return ctx.Status(fiber.StatusBadRequest).JSON(response)
	}
	return ctx.Status(fiber.StatusOK).JSON(response)
}

func (usrController *UserController) Update(ctx *fiber.Ctx) error {
	auth := middleware.GetUser(ctx)

	userUpdateRequest := new(request.UserUpdateRequest)
	if err := ctx.BodyParser(userUpdateRequest); err != nil {
		usrController.Log.Warnf("CreateUser failed: %v", err)
		response := web.ApiResponse{
			Status:  false,
			Message: "invalid request",
			Errors:  err.Error(),
		}
		return ctx.Status(fiber.StatusBadRequest).JSON(response)
	}

	data, err := usrController.UserService.Update(ctx.UserContext(), auth.Username, userUpdateRequest)
	if err != nil {
		response := web.ApiResponse{
			Status:  false,
			Message: "CreateUser failed",
			Errors:  err.Error(),
		}
		return ctx.Status(fiber.StatusBadRequest).JSON(response)
	}

	response := web.ApiResponse{
		Data: data,
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

func (usrController *UserController) Get(ctx *fiber.Ctx) error {
	currentUser := middleware.GetUser(ctx)
	response := web.ApiResponse{
		Data: response2.UserResponse{
			Name: currentUser.Username,
		},
		Status: true,
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}
