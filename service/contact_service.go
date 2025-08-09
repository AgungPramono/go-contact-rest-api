package service

import (
	"go-contact-rest-api/app"
	"go-contact-rest-api/entity"
	"go-contact-rest-api/repository"
	"go-contact-rest-api/web"
	"go-contact-rest-api/web/request"
	"go-contact-rest-api/web/response"
	"math"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type ContactService struct {
	repository *repository.ContactRepository
	DB         *gorm.DB
	Log        *logrus.Logger
	Validate   *validator.Validate
}

func NewContactService(db *gorm.DB, validate *validator.Validate, log *logrus.Logger,
	contactRepository *repository.ContactRepository) *ContactService {
	return &ContactService{
		repository: contactRepository,
		DB:         db,
		Log:        log,
		Validate:   validate,
	}
}

func (contactService ContactService) Create(user *entity.User, request *request.CreateContactRequest) (response.ContactResponse, error) {
	err := contactService.Validate.Struct(request)
	if err != nil {
		ParseErr := app.ParseValidationErrors(err)
		return response.ContactResponse{}, fiber.NewError(fiber.StatusBadRequest, ParseErr)
	}

	contact := entity.Contact{
		ID:        uuid.New().String(),
		FirstName: request.FirstName,
		LastName:  request.LastName,
		Email:     request.Email,
		Phone:     request.Phone,
		Username:  user.Username,
	}

	err = contactService.repository.Save(&contact, contactService.DB)
	if err != nil {
		return response.ContactResponse{}, fiber.NewError(fiber.StatusInternalServerError, "Failed to create contact")
	}

	return toContactResponse(contact)
}

func toContactResponse(contact entity.Contact) (response.ContactResponse, error) {
	return response.ContactResponse{
		Id:        contact.ID,
		FirstName: contact.FirstName,
		LastName:  contact.LastName,
		Phone:     contact.Phone,
		Email:     contact.Email,
	}, nil
}

func (contactService ContactService) Get(user *entity.User, id string) (response.ContactResponse, error) {

	contact, err := contactService.repository.FindFirstByUserId(*user, id, contactService.DB)
	if err != nil {
		return response.ContactResponse{}, fiber.NewError(fiber.StatusNotFound, "Contact not found")
	}
	return toContactResponse(*contact)
}

func (contactService ContactService) Update(user *entity.User, request *request.UpdateContactRequest) (response.ContactResponse, error) {
	err := contactService.Validate.Struct(request)
	if err != nil {
		ParseErr := app.ParseValidationErrors(err)
		return response.ContactResponse{}, fiber.NewError(fiber.StatusBadRequest, ParseErr)
	}

	contact, err := contactService.repository.FindFirstByUserId(*user, request.Id, contactService.DB)
	if err != nil {
		return response.ContactResponse{}, fiber.NewError(fiber.StatusNotFound, "Contact not found")
	}

	contact.FirstName = request.FirstName
	contact.LastName = request.LastName
	contact.Phone = request.Phone
	contact.Email = request.Email
	err = contactService.repository.Update(contact, contactService.DB)
	if err != nil {
		return response.ContactResponse{}, fiber.NewError(fiber.StatusInternalServerError, "Failed to update contact")
	}

	return toContactResponse(*contact)
}

func (contactService ContactService) Delete(user *entity.User, id string) error {
	_, err := contactService.repository.FindFirstByUserId(*user, id, contactService.DB)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Contact not found")
	}
	return contactService.repository.Delete(id, contactService.DB)
}

func (contactService ContactService) SearchContacts(user *entity.User, search request.SearchContactRequest) ([]response.ContactResponse, web.PagingResponse, error) {
	contactResult, total, err := contactService.repository.SearchContacts(
		user,
		search,
		contactService.DB)

	if err != nil {
		return nil, web.PagingResponse{}, fiber.NewError(fiber.StatusInternalServerError, "Internal server error")
	}

	var data []response.ContactResponse
	for _, contact := range contactResult {
		contactData := response.ContactResponse{
			Id:        contact.ID,
			FirstName: contact.FirstName,
			LastName:  contact.LastName,
			Phone:     contact.Phone,
			Email:     contact.Email,
		}
		data = append(data, contactData)
	}

	totalPage := int(math.Ceil(float64(total) / float64(search.Size)))

	Paging := web.PagingResponse{
		CurrentPage: search.Page,
		TotalPage:   totalPage,
		Size:        search.Size,
	}

	return data, Paging, nil
}
