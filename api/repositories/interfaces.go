package repositories

import (
	"api/models"
)

type PostCrudRepository interface {
	GetByID(id uint) (*models.Post, error)
	GetAll(offset, limit int) ([]models.Post, bool, error) // []posts, hasMore
	Create(post *models.Post) (*models.Post, error)
	Update(post *models.Post) (*models.Post, error)
	Delete(id uint) error
}

type PostSearchRepository interface {
	Index(post *models.Post) error // добавить или обновить документ
	Delete(id int) error           // удалить документ из индекса
	Search(query string, offset, limit int,
		searchTypes []models.SearchType, embeddingQuery []float32) ([]models.Post, bool, error) // []posts, hasMore
}

type MagicNumbersRepository interface {
	GetAll() ([]models.MagicNumber, error)
	Update(number *models.MagicNumber) error
}
