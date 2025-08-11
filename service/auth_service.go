package service

import (
	"errors"
	"go-contact-rest-api/entity"
	"go-contact-rest-api/helper/util"
	"go-contact-rest-api/repository"
	validator2 "go-contact-rest-api/validator"
	"go-contact-rest-api/web"
	"go-contact-rest-api/web/request"
	"go-contact-rest-api/web/response"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	repository *repository.UserRepository
	DB         *gorm.DB
	Log        *logrus.Logger
	Validate   *validator.Validate
	TokenUtil  *util.TokenUtil
}

func NewAuthService(DB *gorm.DB, validate *validator.Validate, logger *logrus.Logger, repository *repository.UserRepository, tokenUtil *util.TokenUtil) *AuthService {
	return &AuthService{
		repository: repository,
		DB:         DB,
		Log:        logger,
		Validate:   validate,
		TokenUtil:  tokenUtil,
	}
}

func (service AuthService) Login(loginUser *request.LoginRequest) (*web.TokenResponse, error) {
	err := service.Validate.Struct(loginUser)
	if err != nil {
		parseErr := validator2.ParseValidationErrors(err)
		return nil, fiber.NewError(fiber.StatusBadRequest, parseErr)
	}

	user, err := service.repository.FindByUsername(loginUser.Username, service.DB)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "Username or password is wrong")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginUser.Password))
	if err != nil {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "Username or password is wrong")
	}
	//tokenUUID := uuid.New().String()

	token, expired, err := service.TokenUtil.CreateToken(&response.Auth{
		Username: user.Username,
	})
	if err != nil {
		service.Log.WithError(err).Errorf("Failed to create token: %v", err)
		return nil, err
	}

	//next30day := time.Now().Add(30 * 24 * time.Hour).Unix()
	//user.TokenExpiredAt = next30day

	//err = service.repository.Update(service.DB, user)
	//if err != nil {
	//	service.Log.WithError(err).Errorf(
	//		"Failed to update user: %v",
	//		err,
	//	)
	//	return nil, err
	//}

	return &web.TokenResponse{
		Token:     token,
		ExpiredAt: &expired,
	}, nil
}

func (service AuthService) Logout(user *entity.User) error {
	user.Token = nil
	user.TokenExpiredAt = 0
	return service.repository.Update(service.DB, user)
}
