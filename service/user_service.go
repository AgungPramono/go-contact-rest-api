package service

import (
	"context"
	"errors"
	"go-contact-rest-api/app"
	"go-contact-rest-api/entity"
	"go-contact-rest-api/repository"
	"go-contact-rest-api/web"
	"go-contact-rest-api/web/request"
	"go-contact-rest-api/web/response"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	DB         *gorm.DB
	Log        *logrus.Logger
	Validate   *validator.Validate
	repository *repository.UserRepository
}

func NewUserService(DB *gorm.DB, logger *logrus.Logger, validate *validator.Validate,
	repository *repository.UserRepository) *UserService {
	return &UserService{
		repository: repository,
		DB:         DB,
		Log:        logger,
		Validate:   validate,
	}
}

func (service UserService) Verify(ctx context.Context, request *request.VerifyUserRequest) (*entity.User, error) {
	tx := service.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := service.Validate.Struct(request); err != nil {
		service.Log.Warnf("Invalid request body: %+v", err)
		return nil, fiber.ErrBadRequest
	}

	user := new(entity.User)
	if err := service.repository.FindByToken(user, request.Token, tx); err != nil {
		return nil, err
	}
	return user, nil
}

func (service UserService) Register(request *request.RegisterUserRequest) web.StatusResponse {

	err2 := service.Validate.Struct(request)
	if err2 != nil {
		parseErr := app.ParseValidationErrors(err2)
		return web.CreateResponse(fiber.StatusBadRequest, parseErr, nil, false)
	}

	_, err := service.repository.ExistById(request.Username, service.DB)
	if err == nil {
		return web.CreateResponse(fiber.StatusBadRequest, "Username already exist", nil, false)
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return web.CreateResponse(fiber.StatusInternalServerError, "Internal server error", nil, false)
	}

	password, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return web.CreateResponse(fiber.StatusInternalServerError, "Internal server error", nil, false)
	}

	user := entity.User{
		Name:     request.Name,
		Username: request.Username,
		Password: string(password),
		Token:    nil,
	}
	err = service.repository.Save(&user, service.DB)
	if err != nil {
		return web.CreateResponse(fiber.StatusInternalServerError, "register user failed", nil, false)
	}
	return web.CreateResponse(fiber.StatusOK, nil, "OK", true)
}

func Get(user *entity.User) response.UserResponse {
	return response.UserResponse{
		Username: user.Username,
		Name:     user.Name,
	}
}

func (service UserService) Update(user *entity.User, request *request.UserUpdateRequest) (response.UserResponse, error) {
	err := service.Validate.Struct(request)
	if err != nil {
		return response.UserResponse{}, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if request.Name != "" {
		user.Name = request.Name
	}

	if request.Password != "" {
		password, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
		if err != nil {
			return response.UserResponse{}, fiber.NewError(fiber.StatusInternalServerError, "Internal server error")
		}
		user.Password = string(password)
	}

	err = service.repository.Update(user, service.DB)
	if err != nil {
		return response.UserResponse{}, fiber.NewError(fiber.StatusInternalServerError, "Failed to update user")
	}
	return Get(user), nil
}

func (service UserService) Get(user *entity.User) (response.UserResponse, error) {
	return Get(user), nil
}
