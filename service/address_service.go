package service

import (
	"context"
	"errors"
	"go-contact-rest-api/entity"
	"go-contact-rest-api/repository"
	"go-contact-rest-api/web/request"
	"go-contact-rest-api/web/response"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type AddressService struct {
	addressRepository *repository.AddressRepository
	contactRepository *repository.ContactRepository
	DB                *gorm.DB
	Log               *logrus.Logger
	Validate          *validator.Validate
}

func NewAddressService(DB *gorm.DB, validate *validator.Validate, log *logrus.Logger,
	addressRepository *repository.AddressRepository, contactRepository *repository.ContactRepository) *AddressService {
	return &AddressService{
		addressRepository: addressRepository,
		contactRepository: contactRepository,
		DB:                DB,
		Log:               log,
		Validate:          validate,
	}
}

func (service AddressService) Create(ctx context.Context, user *entity.User, request *request.CreateAddressRequest) (*response.AddressResponse, error) {
	tx := service.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := service.Validate.Struct(request); err != nil {
		service.Log.Warnf("Invalid request body: %+v", err)
		return nil, fiber.ErrBadRequest
	}

	contact := new(entity.Contact)
	if err := service.contactRepository.FindByIdAndUserName(tx, contact, request.ContactID, user.Username); err != nil {
		service.Log.Warnf("Failed to find contact by id: %v", err)
		return nil, fiber.ErrNotFound
	}

	// Create the address
	address := &entity.Address{
		ID:         uuid.New().String(),
		ContactID:  contact.ID,
		Street:     request.Street,
		City:       request.City,
		Province:   request.Province,
		Country:    request.Country,
		PostalCode: request.PostalCode,
	}

	// Save the address
	if err := service.addressRepository.Create(tx, address); err != nil {
		service.Log.WithError(err).Errorf("Failed to create address: %v", err)
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		service.Log.WithError(err).Errorf("Failed to commit transaction: %v", err)
		return nil, fiber.ErrInternalServerError
	}

	return response.ToAddressResponse(address), nil
}

func (service AddressService) Update(ctx context.Context, user *entity.User, request *request.UpdateAddressRequest) (*response.AddressResponse, error) {

	tx := service.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := service.Validate.Struct(request); err != nil {
		service.Log.WithError(err).Errorf("Invalid request body: %+v", err)
		return nil, fiber.ErrBadRequest
	}

	contact := new(entity.Contact)
	if err := service.contactRepository.FindByIdAndUserName(tx, contact, request.ContactID, user.Username); err != nil {
		service.Log.WithError(err).Errorf("Failed to find contact by id: %v", err)
		return nil, fiber.ErrNotFound
	}

	address, err := service.addressRepository.FindFirstByContactAndId(contact.ID, request.AddressID, service.DB)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "Address not found")
		}
	}

	address.Street = request.Street
	address.City = request.City
	address.Province = request.Province
	address.Country = request.Country
	address.PostalCode = request.PostalCode

	if err = service.addressRepository.Update(tx, address); err != nil {
		service.Log.WithError(err).Errorf("Failed to update address: %v", err)
		return nil, fiber.ErrInternalServerError
	}

	if err = tx.Commit().Error; err != nil {
		service.Log.WithError(err).Errorf("Failed to commit transaction: %v", err)
		return nil, fiber.ErrInternalServerError
	}

	return response.ToAddressResponse(address), nil
}

func (service AddressService) Delete(ctx context.Context, user *entity.User, contactId string, addressId string) error {
	tx := service.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	contact, err := service.contactRepository.FindFirstByUserId(*user, contactId, tx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "Contact not found")
		}
	}

	address, err := service.addressRepository.FindFirstByContactAndId(contact.ID, addressId, tx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "Address not found")
		}
	}

	if err = service.addressRepository.Delete(tx, address); err != nil {
		service.Log.WithError(err).Errorf("Failed to delete address: %v", err)
		return fiber.ErrInternalServerError
	}
	return nil
}

func (service AddressService) Get(user *entity.User, contactId string, addressId string) (*response.AddressResponse, error) {
	contact, err := service.contactRepository.FindFirstByUserId(*user, contactId, service.DB)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "Contact not found")
		}
	}

	address, err := service.addressRepository.FindFirstByContactAndId(contact.ID, addressId, service.DB)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "Address not found")
		}
	}

	return response.ToAddressResponse(address), nil
}

func (service AddressService) FindAll(user *entity.User, contactId string) (*[]response.AddressResponse, error) {
	contact, err := service.contactRepository.FindFirstByUserId(*user, contactId, service.DB)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "Contact not found")
		}
	}

	addresses, err := service.addressRepository.FindAllByContactId(contact.ID, service.DB)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to get address")
	}

	var addressResponses []response.AddressResponse
	for _, address := range addresses {
		data := response.ToAddressResponse(address)
		addressResponses = append(addressResponses, *data)
	}
	return &addressResponses, nil

}
