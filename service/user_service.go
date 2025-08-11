package service

import (
	"context"
	"go-contact-rest-api/entity"
	"go-contact-rest-api/repository"
	"go-contact-rest-api/web/request"
	"go-contact-rest-api/web/response"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	DB             *gorm.DB
	Log            *logrus.Logger
	Validate       *validator.Validate
	UserRepository *repository.UserRepository
}

func NewUserService(DB *gorm.DB, logger *logrus.Logger, validate *validator.Validate,
	repository *repository.UserRepository) *UserService {
	return &UserService{
		UserRepository: repository,
		DB:             DB,
		Log:            logger,
		Validate:       validate,
	}
}

func (service UserService) Verify(ctx context.Context, request *request.VerifyUserRequest) (*response.Auth, error) {
	tx := service.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := service.Validate.Struct(request); err != nil {
		service.Log.Warnf("Invalid request body: %+v", err)
		return nil, fiber.ErrBadRequest
	}

	user := new(entity.User)
	if err := service.UserRepository.FindByToken(user, request.Token, tx); err != nil {
		service.Log.Warnf("Failed to find user by token: %v", err)
		return nil, fiber.ErrNotFound
	}

	if err := tx.Commit().Error; err != nil {
		service.Log.Warnf("Failed to commit transaction: %v", err)
		return nil, fiber.ErrInternalServerError
	}

	return &response.Auth{
		Id:             user.Name,
		TokenExpiredAt: user.TokenExpiredAt,
		Username:       user.Username,
	}, nil
}

func (service UserService) CreateUser(ctx context.Context, request *request.RegisterUserRequest) (*response.UserResponse, error) {
	tx := service.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	err := service.Validate.Struct(request)
	if err != nil {
		service.Log.Warnf("Invalid request body: %+v", err)
		return nil, fiber.ErrBadRequest
	}

	total, err := service.UserRepository.CountById(tx, request.Username)
	if err != nil {
		service.Log.Warnf("Failed to count user by id: %v", err)
		return nil, fiber.ErrInternalServerError
	}

	if total > 0 {
		service.Log.Warnf("User already exist with id: %+v", err)
		return nil, fiber.ErrConflict
	}

	password, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		service.Log.Warnf("Failed to generate password: %v", err)
		return nil, fiber.ErrInternalServerError
	}

	user := &entity.User{
		Name:     request.Name,
		Username: request.Username,
		Password: string(password),
		Token:    nil,
	}

	if err := service.UserRepository.Create(tx, user); err != nil {
		service.Log.Warnf("Failed to save user: %v", err)
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		service.Log.Warnf("Failed to commit transaction: %v", err)
		return nil, fiber.ErrInternalServerError
	}
	return response.UserToResponse(user), nil
}

func (service UserService) Update(ctx context.Context, id string, request *request.UserUpdateRequest) (*response.UserResponse, error) {
	tx := service.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := service.Validate.Struct(request); err != nil {
		service.Log.Warnf("Invalid request body: %+v", err)
		return nil, fiber.ErrBadRequest
	}

	user := new(entity.User)
	if err := service.UserRepository.FindById(tx, user, id); err != nil {
		service.Log.Warnf("Failed to find user by id: %v", err)
		return nil, fiber.ErrNotFound
	}

	if request.Name != "" {
		user.Name = request.Name
	}

	if request.Password != "" {
		password, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
		if err != nil {
			service.Log.Warnf("Failed to generate password: %v", err)
			return nil, fiber.ErrInternalServerError
		}
		user.Password = string(password)
	}

	if err := service.UserRepository.Update(tx, user); err != nil {
		service.Log.Warnf("Failed to update user: %v", err)
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		service.Log.Warnf("Failed to commit transaction: %v", err)
		return nil, fiber.ErrInternalServerError
	}
	return response.UserToResponse(user), nil
}
