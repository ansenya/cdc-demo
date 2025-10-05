package main

import (
	"api/handlers"
	"api/repositories"
	"api/services"
	"api/services/embeddings"
	"api/storage"
	"api/utils"
	"fmt"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"log"
)

var (
	Port              = fmt.Sprintf(":%s", utils.GetEnv("PORT", "8080"))
	PostgresUrl       = utils.GetEnv("POSTGRES_URL", "postgres://user:password@localhost:5432/cdc-demo")
	ElasticsearchUrl  = utils.GetEnv("ELASTICSEARCH_URL", "http://localhost:9200")
	EmbeddingsBaseUrl = utils.GetEnv("EMBEDDINGS_BASE_URL", "http://localhost:8081")
)

func main() {
	database, err := storage.ConnectPostgres(PostgresUrl)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %s", err)
	}

	es, err := storage.ConnectElastic([]string{ElasticsearchUrl})
	if err != nil {
		log.Fatalf("failed to connect to elasticsearch: %s", err)
	}

	embeddingClient := embeddings.NewClient(EmbeddingsBaseUrl)

	// magic numbers
	magicNumbersRepository := repositories.NewMagicNumbersRepository(database)
	settingsCache := repositories.NewCache(magicNumbersRepository)

	// repositories
	postCrudRepository := repositories.NewPostCrudRepository(database)
	postSearchRepository := repositories.NewPostSearchRepository(es, settingsCache)

	// services
	postService, err := services.NewPostService(postCrudRepository, postSearchRepository, embeddingClient)

	engine := gin.Default()
	engine.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"*"},
		AllowHeaders: []string{"*"},
	}))
	engine.RemoveExtraSlash = true

	router := handlers.NewRouter(postService, magicNumbersRepository)
	router.RegisterRoutes(engine)

	if err := engine.Run(Port); err != nil {
		log.Fatalf("Failed starting server: %s", err)
	}
}
