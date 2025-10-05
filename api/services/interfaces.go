package services

import "api/models"

type PostsService interface {
	GetPost(id uint) (*models.Post, error)
	GetPosts(offset, limit int) ([]models.Post, bool, error) // []posts, hasMore, error
	CreatePost(dto *models.PostDTO) (*models.Post, error)
	UpdatePost(id uint, post *models.PostDTO) (*models.Post, error)
	DeletePost(id uint) error

	SearchPosts(query string, offset, limit int, searchTypes []models.SearchType) ([]models.Post, bool, error) // []posts, hasMore, error
}
