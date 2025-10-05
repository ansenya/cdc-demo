package storage

import (
	"fmt"
	"github.com/elastic/go-elasticsearch/v9"
	"log"
)

func ConnectElastic(addresses []string) (*elasticsearch.TypedClient, error) {
	client, err := elasticsearch.NewTypedClient(elasticsearch.Config{
		Addresses: addresses,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ES: %s", err)
	}

	log.Println("Connected to elasticsearch")
	return client, nil
}
