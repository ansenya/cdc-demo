package services

import (
	"api/models"
	"api/repositories"
	"api/services/embeddings"
	"context"
	"fmt"
	"slices"
	"time"
)

type postService struct {
	PostCrudRepository   repositories.PostCrudRepository
	PostSearchRepository repositories.PostSearchRepository
	EmbeddingClient      *embeddings.Client
}

func (s postService) GetPost(id uint) (*models.Post, error) {
	return s.PostCrudRepository.GetByID(id)
}

func (s postService) GetPosts(offset, limit int) ([]models.Post, bool, error) {
	return s.PostCrudRepository.GetAll(offset, limit)
}

func (s postService) CreatePost(post *models.PostDTO) (*models.Post, error) {
	return s.PostCrudRepository.Create(&models.Post{
		Title: getValue(post.Title),
		Body:  getValue(post.Body),
	})
}

func (s postService) UpdatePost(id uint, post *models.PostDTO) (*models.Post, error) {
	dbPost, err := s.GetPost(id)
	if err != nil {
		return nil, err
	}

	dbPost.Title = getFallbackValue(post.Title, dbPost.Title)
	dbPost.Body = getFallbackValue(post.Body, dbPost.Body)
	dbPost.UpdatedAt = time.Now()

	return s.PostCrudRepository.Update(dbPost)
}

func (s postService) DeletePost(id uint) error {
	return s.PostCrudRepository.Delete(id)
}

func (s postService) SearchPosts(query string, offset, limit int, searchTypes []models.SearchType) ([]models.Post, bool, error) {
	var embeddingQuery []float32
	if slices.Contains(searchTypes, models.SearchEmbedding) {
		var err error
		embeddingQuery, err = s.EmbeddingClient.GetEmbedding(context.TODO(), query, embeddings.PromptNameQuery)
		if err != nil {
			return nil, false, fmt.Errorf("error getting embedding query: %w", err)
		}
	}

	return s.PostSearchRepository.Search(query, offset, limit, searchTypes, embeddingQuery)
}

func NewPostService(postCrudRepository repositories.PostCrudRepository,
	postSearchRepository repositories.PostSearchRepository, embeddingClient *embeddings.Client) (PostsService, error) {
	return &postService{
		PostCrudRepository:   postCrudRepository,
		PostSearchRepository: postSearchRepository,
		EmbeddingClient:      embeddingClient,
	}, nil
}

func getValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func getFallbackValue(s *string, fallback string) string {
	value := getValue(s)
	if value == "" {
		return fallback
	}
	return value
}
