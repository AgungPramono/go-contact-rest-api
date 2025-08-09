package repository

import (
	"go-contact-rest-api/entity"
	"go-contact-rest-api/web/request"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type ContactRepository struct {
	Log *logrus.Logger
}

const DefaultPageSize = 10

func NewContactRepository(log *logrus.Logger) *ContactRepository {
	return &ContactRepository{
		Log: log,
	}
}

func (r *ContactRepository) Save(contact *entity.Contact, db *gorm.DB) error {
	return db.Create(contact).Error
}

func (r *ContactRepository) FindFirstByUserId(user entity.User, id string, db *gorm.DB) (*entity.Contact, error) {
	var contact entity.Contact
	err := db.Where("id = ? and username = ?", id, user.Username).First(&contact).Error
	if err != nil {
		return nil, err
	}
	return &contact, nil
}

func (r *ContactRepository) Update(contact *entity.Contact, db *gorm.DB) error {
	return db.Save(contact).Error
}

func (r *ContactRepository) Delete(id string, db *gorm.DB) error {
	return db.Delete(&entity.Contact{}, "id = ?", id).Error
}

func (r *ContactRepository) SearchContacts(user *entity.User, search request.SearchContactRequest, db *gorm.DB) ([]entity.Contact, int64, error) {
	var contacts []entity.Contact
	var total int64

	query := db.Model(&entity.Contact{})

	query = query.Where("username = ?", user.Username)

	if search.Name != "" {
		query = query.Where("first_name LIKE ? OR last_name LIKE ?", "%"+search.Name+"%", "%"+search.Name+"%")
	}

	if search.Phone != "" {
		query = query.Where("phone LIKE ?", "%"+search.Phone+"%")
	}

	if search.Email != "" {
		query = query.Where("email LIKE ?", "%"+search.Email+"%")
	}

	// Count the total number of results before applying pagination
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (search.Page - 1) * search.Size

	err = query.Offset(offset).Limit(search.Size).Find(&contacts).Error
	if err != nil {
		return nil, 0, err
	}

	return contacts, total, nil
}
