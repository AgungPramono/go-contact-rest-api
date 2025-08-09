package repository

import (
	"go-contact-rest-api/entity"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type UserRepository struct {
	Log *logrus.Logger
}

func NewUserRepository(log *logrus.Logger) *UserRepository {
	return &UserRepository{
		Log: log,
	}
}

func (repository *UserRepository) Save(user *entity.User, db *gorm.DB) error {
	return db.Create(user).Error
}

func (repository *UserRepository) Update(user *entity.User, db *gorm.DB) error {
	return db.Save(user).Error
}

func (repository *UserRepository) Delete(id string, db *gorm.DB) error {
	return db.Delete(&entity.User{}, "id = ?", id).Error
}

func (repository *UserRepository) ExistById(userName string, db *gorm.DB) (*entity.User, error) {
	var user entity.User
	err := db.First(&user, "username = ?", userName).Error
	return &user, err
}

func (repository *UserRepository) FindAll(db *gorm.DB) ([]*entity.User, error) {
	var users []*entity.User
	err := db.Find(&users).Error
	return users, err
}

func (repository *UserRepository) FindById(id string, db *gorm.DB) (*entity.User, error) {
	var user entity.User
	err := db.First(&user, "id = ?", id).Error
	return &user, err
}

func (repository *UserRepository) FindByToken(user *entity.User, token string, db *gorm.DB) error {
	return db.Where("token = ?", token).First(user).Error
}

func (repository *UserRepository) FindByUsername(username string, db *gorm.DB) (*entity.User, error) {
	var user entity.User
	err := db.First(&user, "username = ?", username).Error
	return &user, err
}
