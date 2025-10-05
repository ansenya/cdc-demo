package repositories

import (
	"api/models"
	"gorm.io/gorm"
)

type magicNumbersRepository struct {
	db *gorm.DB
}

func (r *magicNumbersRepository) Update(number *models.MagicNumber) error {
	return r.db.Where("key = ?", number.Key).Updates(number).Error
}

func (r *magicNumbersRepository) GetAll() ([]models.MagicNumber, error) {
	var magicNumbers []models.MagicNumber
	return magicNumbers, r.db.Find(&magicNumbers).Error
}

func NewMagicNumbersRepository(db *gorm.DB) MagicNumbersRepository {
	return &magicNumbersRepository{
		db: db,
	}
}
