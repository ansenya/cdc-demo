package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/typedapi/core/update"
	"strconv"
	"worker/models"
	"worker/services/embeddings"
)

type PostHandler struct {
	es               *elasticsearch.TypedClient
	embeddingsClient *embeddings.Client
}

func NewPostHandler(es *elasticsearch.TypedClient, embeddingsClient *embeddings.Client) *PostHandler {
	return &PostHandler{
		es:               es,
		embeddingsClient: embeddingsClient,
	}
}

// достаём Post из json.RawMessage
func decodePost(raw *json.RawMessage) (*models.Post, error) {
	if raw == nil {
		return nil, fmt.Errorf("postJson is nil")
	}

	var post models.Post
	if err := json.Unmarshal(*raw, &post); err != nil {
		return nil, err
	}
	return &post, nil
}

func postID(p *models.Post) string {
	return strconv.Itoa(int(p.ID))
}

func (h *PostHandler) Create(ctx context.Context, postJson *json.RawMessage) error {
	post, err := decodePost(postJson)
	if err != nil {
		return err
	}

	vector, err := h.embeddingsClient.GetEmbedding(ctx, post)
	if err != nil {
		return fmt.Errorf("failed to get embeddings: %s", err)
	}
	post.Embedding = vector

	_, err = h.es.Index("posts").
		Id(postID(post)).
		Request(post).
		Do(ctx)
	if err != nil {
		return fmt.Errorf("failed to index post %d: %w", post.ID, err)
	}

	return nil
}

func (h *PostHandler) Update(ctx context.Context, _, postJsonAfter *json.RawMessage) error {
	post, err := decodePost(postJsonAfter)
	if err != nil {
		return err
	}

	// если DeletedAt != nil → удаляем
	if post.DeletedAt != nil {
		return h.Delete(ctx, postJsonAfter)
	}

	_, err = h.es.Update("posts", postID(post)).
		Request(&update.Request{Doc: *postJsonAfter}).
		Do(ctx)
	if err != nil {
		return fmt.Errorf("failed to update post %d: %w", post.ID, err)
	}

	return nil
}

func (h *PostHandler) Delete(ctx context.Context, postJson *json.RawMessage) error {
	post, err := decodePost(postJson)
	if err != nil {
		return err
	}

	_, err = h.es.Delete("posts", postID(post)).Do(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete post %d: %w", post.ID, err)
	}

	return nil
}
