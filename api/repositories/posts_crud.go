package repositories

import (
	"api/models"
	"gorm.io/gorm"
	"log"
)

// crud
type postCrudRepository struct {
	DB *gorm.DB
}

func (r postCrudRepository) GetByID(id uint) (*models.Post, error) {
	var post models.Post
	err := r.DB.First(&post, id).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (r postCrudRepository) GetAll(offset, limit int) ([]models.Post, bool, error) {
	var posts []models.Post
	if err := r.DB.Offset(offset).Limit(limit + 1).Order("id DESC").Find(&posts).Error; err != nil {
		return nil, false, err
	}

	hasMore := false
	if len(posts) > limit {
		hasMore = true
		posts = posts[:limit]
	}

	return posts, hasMore, nil
}

func (r postCrudRepository) Create(post *models.Post) (*models.Post, error) {
	return post, r.DB.Create(post).Error
}

func (r postCrudRepository) Update(post *models.Post) (*models.Post, error) {
	log.Println(post)
	return post, r.DB.Model(post).Updates(post).Error
}

func (r postCrudRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Post{ID: id}).Error
}

func NewPostCrudRepository(db *gorm.DB) PostCrudRepository {
	return postCrudRepository{
		DB: db,
	}
}
