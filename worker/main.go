package main

import (
	"context"
	"encoding/json"
	"log"
	"worker/handlers"
	"worker/models"
	"worker/services/embeddings"
	"worker/storage"
	"worker/utils"
)

var (
	ElasticsearchUrl  = utils.GetEnv("ELASTICSEARCH_URL", "http://localhost:9200")
	KafkaUrl          = utils.GetEnv("KAFKA_URL", "localhost:29092")
	KafkaTopic        = utils.GetEnv("KAFKA_TOPIC", "db.public.posts")
	KafkaGroupID      = utils.GetEnv("KAFKA_GROUP_ID", "2")
	EmbeddingsBaseUrl = utils.GetEnv("EMBEDDINGS_BASE_URL", "http://localhost:8081")
)

func main() {
	es, err := storage.ConnectElastic([]string{ElasticsearchUrl})
	if err != nil {
		log.Fatalf("failed to connect to elasticsearch: %s", err)
	}
	if err := storage.CreateIndex(es, context.TODO()); err != nil {
		log.Fatalf("failed to create index: %s", err)
	}

	reader, err := storage.ConnectKafka([]string{KafkaUrl}, KafkaTopic, KafkaGroupID)
	if err != nil {
		log.Fatalf("failed to connect to kafka: %s", err)
	}

	embeddingsService := embeddings.NewClient(EmbeddingsBaseUrl)
	postHandler := handlers.NewPostHandler(es, embeddingsService)

	for {
		m, err := reader.FetchMessage(context.Background())
		if err != nil {
			log.Println("failed to read message:", err)
			continue
		}

		var key models.Key
		if err := json.Unmarshal(m.Key, &key); err != nil {
			log.Println("failed to unmarshal key:", err)
			continue
		}

		// хз, иногда m.Value nil
		if m.Value == nil {
			continue
		}

		var value models.Value
		if err := json.Unmarshal(m.Value, &value); err != nil {
			log.Println("failed to unmarshal value:", err)
			continue
		}

		op := value.Payload.Op
		switch op {
		case "c", "r": // create или snapshot read
			if err := postHandler.Create(context.TODO(), value.Payload.After); err != nil {
				log.Println("failed to create message:", err)
			}
		case "u": // update
			if err := postHandler.Update(context.TODO(), value.Payload.Before, value.Payload.After); err != nil {
				log.Println("failed to update message:", err)
			}
		case "d": // delete
			if err := postHandler.Delete(context.TODO(), value.Payload.Before); err != nil {
				log.Println("failed to delete message:", err)
			}
		default:
			log.Printf("Skipping unsupported op: %s", op)
		}

		err = reader.CommitMessages(context.Background(), m)
		if err != nil {
			log.Printf("Failed to commit message: %s", err)
		} else {
			log.Printf("Committed message with offset %d", m.Offset)
		}
	}
}
