package controller

import (
	"go-contact-rest-api/entity"
	"go-contact-rest-api/middleware"
	"go-contact-rest-api/service"
	"go-contact-rest-api/web"
	"go-contact-rest-api/web/request"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type ContactController struct {
	Log            *logrus.Logger
	ContactService *service.ContactService
}

func NewContactController(logger *logrus.Logger, contactService *service.ContactService) *ContactController {
	return &ContactController{
		Log:            logger,
		ContactService: contactService,
	}
}

func (controller *ContactController) Create(c *fiber.Ctx) error {
	create := &request.CreateContactRequest{}
	if err := c.BodyParser(&create); err != nil {
		controller.Log.WithError(err).Warn("Error parsing request body")
		return GetResponse(c, err)
	}

	auth := middleware.GetUser(c)
	user := &entity.User{
		Username: auth.Username,
	}

	contactResponse, err := controller.ContactService.Create(c.UserContext(), user, create)
	if err != nil {
		apiResponse := web.ApiResponse{
			Errors: err.Error(),
			Status: false,
		}
		return c.Status(fiber.StatusBadRequest).JSON(apiResponse)
	}

	response := web.ApiResponse{
		Data: contactResponse,
	}
	return c.Status(fiber.StatusOK).JSON(response)
}

func GetResponse(c *fiber.Ctx, err error) error {
	apiResponse := web.ApiResponse{
		Status: false,
		Errors: err.Error(),
	}
	return c.Status(fiber.StatusBadRequest).JSON(apiResponse)
}

func (controller *ContactController) GetContact(c *fiber.Ctx) error {
	auth := middleware.GetUser(c)

	contactRequest := &request.GetContactRequest{
		Id:       c.Params("id"),
		Username: auth.Username,
	}

	contactResponse, err := controller.ContactService.Get(c.UserContext(), contactRequest)
	if err != nil {
		statusResponse := web.StatusResponse{
			Errors: err.Error(),
		}
		return c.Status(fiber.StatusNotFound).JSON(statusResponse)
	}

	response := web.ApiResponse{
		Data: contactResponse,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

func (controller *ContactController) Update(c *fiber.Ctx) error {
	auth := middleware.GetUser(c)

	updateRequest := &request.UpdateContactRequest{}
	if err := c.BodyParser(&updateRequest); err != nil {
		controller.Log.WithError(err).Warn("Error parsing request body")
		statusResponse := web.StatusResponse{
			Errors: err.Error(),
		}
		return c.Status(fiber.StatusBadRequest).JSON(statusResponse)
	}

	updateRequest.Id = c.Params("id")

	user := &entity.User{Username: auth.Username}

	contactResponse, err := controller.ContactService.Update(c.UserContext(), user, updateRequest)
	if err != nil {
		controller.Log.WithError(err).Warn("Error updating contact")
		statusResponse := web.StatusResponse{
			Errors: err.Error(),
		}
		return c.Status(fiber.StatusBadRequest).JSON(statusResponse)
	}

	response := web.ApiResponse{
		Data: contactResponse,
	}
	return c.Status(fiber.StatusOK).JSON(response)
}

func (controller *ContactController) Delete(c *fiber.Ctx) error {
	auth := middleware.GetUser(c)

	contactId := c.Params("id")

	deleteRequest := &request.DeleteContactRequest{
		Id:       contactId,
		Username: auth.Username,
	}

	statusResponse := web.StatusResponse{}

	user := &entity.User{Username: auth.Username}

	err := controller.ContactService.Delete(c.UserContext(), user, deleteRequest)
	if err != nil {
		statusResponse.Errors = err.Error()
		return c.Status(fiber.StatusBadRequest).JSON(statusResponse)
	}

	statusResponse.Data = "OK"
	return c.Status(fiber.StatusOK).JSON(statusResponse)
}

func (controller *ContactController) SearchContact(c *fiber.Ctx) error {
	auth := middleware.GetUser(c)

	page, _ := strconv.Atoi(c.Query("page"))
	size, _ := strconv.Atoi(c.Query("size"))

	if page < 1 {
		page = 1
	}

	if size < 1 {
		size = 5
	}
	searchRequest := request.SearchContactRequest{
		Name:  c.Params("name"),
		Email: c.Params("email"),
		Phone: c.Params("phone"),
		Page:  page,
		Size:  size,
	}
	statusResponse := web.StatusResponse{}
	if err := c.QueryParser(&searchRequest); err != nil {
		statusResponse.Errors = err.Error()
		return c.Status(fiber.StatusBadRequest).JSON(statusResponse)
	}

	user := &entity.User{Username: auth.Username}

	contacts, paging, err := controller.ContactService.SearchContacts(user, searchRequest)
	if err != nil {
		statusResponse.Errors = err.Error()
		return c.Status(fiber.StatusBadRequest).JSON(statusResponse)
	}
	response := web.ApiResponse{
		Data:   contacts,
		Paging: &paging,
	}
	return c.Status(fiber.StatusOK).JSON(response)
}
