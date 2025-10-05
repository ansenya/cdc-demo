package repositories

import (
	"fmt"
	"log"
	"sync"
	"time"
)

const (
	BASE_BOOST  = "base_boost"
	FUZZY_BOOST = "fuzzy_boost"
	NGRAM_BOOST = "ngram_boost"
	KNN_WEIGHT  = "knn_weight"
	BM25_WEIGHT = "bm25_weight"
	KNN_LIMIT   = "knn_limit"
)

type Cache struct {
	mu   *sync.RWMutex
	data map[string]float32
	repo MagicNumbersRepository
}

func (c *Cache) Get(key string) float32 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.data[key]
	if !ok {
		val = 0.0
	}
	return val
}

func (c *Cache) SetAll(newData map[string]float32) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = newData
}

func (c *Cache) loadConstantsFromDB() (map[string]float32, error) {
	data, err := c.repo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("failed to get magic numbers: %v", err)
	}
	constants := make(map[string]float32, len(data))
	for _, d := range data {
		constants[d.Key] = d.Value
	}
	return constants, nil
}

func NewCache(repo MagicNumbersRepository) *Cache {
	cache := &Cache{
		mu:   &sync.RWMutex{},
		data: make(map[string]float32),
		repo: repo,
	}
	if data, err := cache.loadConstantsFromDB(); err == nil {
		cache.SetAll(data)
	} else {
		log.Printf("failed to update constants: %v", err)
	}
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			if data, err := cache.loadConstantsFromDB(); err == nil {
				cache.SetAll(data)
			} else {
				log.Printf("failed to update constants: %v", err)
			}
		}
	}()
	return cache
}
