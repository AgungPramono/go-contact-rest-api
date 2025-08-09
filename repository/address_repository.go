package repository

import (
	"go-contact-rest-api/entity"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type AddressRepository struct {
	Log *logrus.Logger
}

func NewAddressRepository(log *logrus.Logger) *AddressRepository {
	return &AddressRepository{
		Log: log,
	}
}

func (r *AddressRepository) Save(address *entity.Address, db *gorm.DB) error {
	return db.Create(address).Error
}

func (r *AddressRepository) Update(address *entity.Address, db *gorm.DB) error {
	return db.Save(address).Error
}

func (r *AddressRepository) Delete(id string, db *gorm.DB) error {
	return db.Delete(&entity.Address{}, "id = ?", id).Error
}

func (r *AddressRepository) FindAllByContactId(contactId string, db *gorm.DB) ([]*entity.Address, error) {
	var addresses []*entity.Address
	err := db.Where("contact_id = ?", contactId).Find(&addresses).Error
	if err != nil {
		return nil, err
	}
	return addresses, nil
}

func (r *AddressRepository) FindFirstByContactAndId(contactId string, addressId string, db *gorm.DB) (*entity.Address, error) {
	var address entity.Address
	err := db.Where("id = ? and contact_id = ?", addressId, contactId).First(&address).Error
	if err != nil {
		return nil, err
	}
	return &address, nil
}
