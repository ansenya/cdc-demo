package embeddings

type Request map[string]string

type Response struct {
	Vector []float32 `json:"embedding"`
}
