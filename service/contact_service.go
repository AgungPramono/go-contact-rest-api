package service

import (
	"context"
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

func (contactService ContactService) Create(ctx context.Context, user *entity.User, request *request.CreateContactRequest) (*response.ContactResponse, error) {
	tx := contactService.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := contactService.Validate.Struct(request); err != nil {
		contactService.Log.Warnf("Invalid request body: %+v", err)
		return nil, fiber.ErrBadRequest
	}

	contact := &entity.Contact{
		ID:        uuid.New().String(),
		FirstName: request.FirstName,
		LastName:  request.LastName,
		Email:     request.Email,
		Phone:     request.Phone,
		Username:  user.Username,
	}

	if err := contactService.repository.Create(tx, contact); err != nil {
		contactService.Log.Warnf("Failed to create contact: %v", err)
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		contactService.Log.Warnf("error creating contact: %v", err)
		return nil, fiber.ErrInternalServerError
	}

	return response.ToContactResponse(contact)
}

func (contactService ContactService) Get(ctx context.Context, request *request.GetContactRequest) (*response.ContactResponse, error) {
	tx := contactService.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := contactService.Validate.Struct(request); err != nil {
		contactService.Log.WithError(err).Errorf("Invalid request body: %+v", err)
		return nil, fiber.ErrBadRequest
	}

	contact := new(entity.Contact)
	if err := contactService.repository.FindByIdAndUserName(tx, contact, request.Id, request.Username); err != nil {
		contactService.Log.WithError(err).Errorf("Failed to find contact by id: %v", err)
		return nil, fiber.ErrNotFound
	}

	if err := tx.Commit().Error; err != nil {
		contactService.Log.WithError(err).Errorf("Error getting contact: %v", err)
		return nil, fiber.ErrInternalServerError
	}

	return response.ToContactResponse(contact)
}

func (contactService ContactService) Update(ctx context.Context, user *entity.User, request *request.UpdateContactRequest) (*response.ContactResponse, error) {
	tx := contactService.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := contactService.Validate.Struct(request); err != nil {
		contactService.Log.Warnf("Invalid request body: %+v", err)
		return nil, fiber.ErrBadRequest
	}

	contact, err := contactService.repository.FindFirstByUserId(*user, request.Id, tx)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "Contact not found")
	}

	contact.FirstName = request.FirstName
	contact.LastName = request.LastName
	contact.Phone = request.Phone
	contact.Email = request.Email
	err = contactService.repository.Update(tx, contact)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to update contact")
	}

	return response.ToContactResponse(contact)
}

func (contactService ContactService) Delete(ctx context.Context, user *entity.User, request *request.DeleteContactRequest) error {
	tx := contactService.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := contactService.Validate.Struct(request); err != nil {
		contactService.Log.WithError(err).Errorf("error validating request body: %+v", err)
		return fiber.ErrBadRequest
	}

	contact := new(entity.Contact)
	if err := contactService.repository.FindByIdAndUserName(tx, contact, request.Id, user.Username); err != nil {
		contactService.Log.WithError(err).Errorf("Failed to find contact by id: %v", err)
		return fiber.ErrNotFound
	}

	if err := contactService.repository.Delete(tx, contact); err != nil {
		contactService.Log.WithError(err).Errorf("Failed to delete contact: %v", err)
		return fiber.ErrInternalServerError
	}

	if err := contactService.DB.Commit().Error; err != nil {
		contactService.Log.WithError(err).Errorf("Failed to commit transaction: %v", err)
		return fiber.ErrInternalServerError
	}

	return nil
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
