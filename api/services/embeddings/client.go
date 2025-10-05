package embeddings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type PromptName string

const (
	PromptNameQuery    PromptName = "search_query"
	PromptNameDocument PromptName = "search_document"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		http:    &http.Client{},
	}
}

func (c *Client) GetEmbedding(ctx context.Context, text string, promptName PromptName) ([]float32, error) {
	body, _ := json.Marshal(map[string]string{"text": text})

	req, _ := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/embeddings?prompt_name=%s", c.baseURL, promptName), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call embeddings API: %w", err)
	}
	defer resp.Body.Close()

	var result Response
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Vector, nil
}
