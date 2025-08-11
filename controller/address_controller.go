package controller

import (
	"go-contact-rest-api/entity"
	error2 "go-contact-rest-api/helper/error"
	"go-contact-rest-api/middleware"
	"go-contact-rest-api/service"
	"go-contact-rest-api/web"
	"go-contact-rest-api/web/request"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type AddressController struct {
	Log            *logrus.Logger
	addressService *service.AddressService
}

func NewAddressController(logger *logrus.Logger, service *service.AddressService) *AddressController {
	return &AddressController{
		Log:            logger,
		addressService: service,
	}
}

func (controller *AddressController) Create(ctx *fiber.Ctx) error {
	auth := middleware.GetUser(ctx)

	addressRequest := new(request.CreateAddressRequest)
	err := ctx.BodyParser(&addressRequest)
	if err != nil {
		return error2.ResponseError(ctx, err, "error parsing request")
	}

	addressRequest.ContactID = ctx.Params("idContact")

	user := &entity.User{Username: auth.Username}

	address, err := controller.addressService.Create(ctx.UserContext(), user, addressRequest)
	if err != nil {
		statusResponse := web.StatusResponse{
			Errors: err.Error(),
		}
		return ctx.Status(fiber.StatusBadRequest).JSON(statusResponse)
	}
	response := web.ApiResponse{
		Data: address,
	}
	return ctx.Status(fiber.StatusOK).JSON(response)
}

func (controller *AddressController) Update(ctx *fiber.Ctx) error {

	auth := middleware.GetUser(ctx)

	addressRequest := new(request.UpdateAddressRequest)
	err := ctx.BodyParser(&addressRequest)
	if err != nil {
		return error2.ResponseError(ctx, err, "error parsing request")
	}

	user := &entity.User{Username: auth.Username}

	addressRequest.AddressID = ctx.Params("idAddress")
	addressRequest.ContactID = ctx.Params("idContact")

	address, err := controller.addressService.Update(ctx.UserContext(), user, addressRequest)
	if err != nil {
		statusResponse := web.StatusResponse{
			Errors: err.Error(),
		}
		return ctx.Status(fiber.StatusBadRequest).JSON(statusResponse)
	}
	response := web.ApiResponse{
		Data: address,
	}
	return ctx.Status(fiber.StatusOK).JSON(response)
}

func (controller *AddressController) Delete(ctx *fiber.Ctx) error {
	auth := middleware.GetUser(ctx)
	contactId := ctx.Params("idContact")
	addressId := ctx.Params("idAddress")

	user := &entity.User{Username: auth.Username}

	err := controller.addressService.Delete(ctx.UserContext(), user, contactId, addressId)
	statusResponse := web.StatusResponse{}
	if err != nil {
		statusResponse.Errors = err.Error()
		return ctx.Status(fiber.StatusBadRequest).JSON(statusResponse)
	}
	statusResponse.Data = "OK"
	return ctx.Status(fiber.StatusOK).JSON(statusResponse)
}

func (controller *AddressController) Get(ctx *fiber.Ctx) error {
	auth := middleware.GetUser(ctx)

	user := &entity.User{Username: auth.Username}
	contactId := ctx.Params("idContact")
	addressId := ctx.Params("idAddress")

	addressResponse, err := controller.addressService.Get(user, contactId, addressId)
	if err != nil {
		statusResponse := web.StatusResponse{
			Errors: err.Error(),
		}
		return ctx.Status(fiber.StatusBadRequest).JSON(statusResponse)
	}
	response := web.ApiResponse{
		Data: addressResponse,
	}
	return ctx.Status(fiber.StatusOK).JSON(response)
}

func (controller *AddressController) ListAll(ctx *fiber.Ctx) error {
	auth := middleware.GetUser(ctx)

	user := &entity.User{Username: auth.Username}

	addresses, err := controller.addressService.FindAll(user, ctx.Params("idContact"))
	if err != nil {
		statusResponse := web.StatusResponse{
			Errors: err.Error(),
		}
		return ctx.Status(fiber.StatusBadRequest).JSON(statusResponse)
	}
	response := web.ApiResponse{
		Data: addresses,
	}
	return ctx.Status(fiber.StatusOK).JSON(response)
}
