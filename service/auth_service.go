package service

import (
	"errors"
	"go-contact-rest-api/entity"
	"go-contact-rest-api/repository"
	validator2 "go-contact-rest-api/validator"
	"go-contact-rest-api/web"
	"go-contact-rest-api/web/request"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	repository *repository.UserRepository
	DB         *gorm.DB
	Log        *logrus.Logger
	Validate   *validator.Validate
}

func NewAuthService(DB *gorm.DB, validate *validator.Validate, logger *logrus.Logger, repository *repository.UserRepository) *AuthService {
	return &AuthService{
		repository: repository,
		DB:         DB,
		Log:        logger,
		Validate:   validate,
	}
}

func (service AuthService) Login(loginUser *request.LoginRequest) (web.TokenResponse, error) {
	err := service.Validate.Struct(loginUser)
	if err != nil {
		parseErr := validator2.ParseValidationErrors(err)
		return web.TokenResponse{}, fiber.NewError(fiber.StatusBadRequest, parseErr)
	}

	user, err := service.repository.FindByUsername(loginUser.Username, service.DB)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return web.TokenResponse{}, fiber.NewError(fiber.StatusUnauthorized, "Username or password is wrong")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginUser.Password))
	if err != nil {
		return web.TokenResponse{}, fiber.NewError(fiber.StatusUnauthorized, "Username or password is wrong")
	}
	tokenUUID := uuid.New().String()
	user.Token = &tokenUUID
	next30day := time.Now().Add(30 * 24 * time.Hour).Unix()
	user.TokenExpiredAt = next30day

	err = service.repository.Update(service.DB, user)
	if err != nil {
		return web.TokenResponse{}, err
	}

	return web.TokenResponse{
		Token:     tokenUUID,
		ExpiredAt: &next30day,
	}, nil
}

func (service AuthService) Logout(user *entity.User) error {
	user.Token = nil
	user.TokenExpiredAt = 0
	return service.repository.Update(service.DB, user)
}
