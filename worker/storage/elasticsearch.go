package storage

import (
	"context"
	"fmt"
	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/typedapi/indices/create"
	"github.com/elastic/go-elasticsearch/v9/typedapi/types"
	"github.com/elastic/go-elasticsearch/v9/typedapi/types/enums/densevectorindexoptionstype"
	"log"
)

var (
	RussianAnalyzerName  = "ru_analyzer"
	RussianNgramAnalyzer = "ru_ngram_analyzer"
	RussianFuzzyAnalyzer = "ru_fuzzy_analyzer"
	NumberOfReplicas     = "0"
	MinNgram             = 4
	MaxNgram             = 5
	MaxNgramDifference   = 10
	EmbeddingDims        = 768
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

func CreateIndex(es *elasticsearch.TypedClient, c context.Context) error {
	exists, err := es.Indices.Exists("posts").Do(c)
	if err != nil {
		return fmt.Errorf("failed to check if index exists: %s", err)
	}
	if !exists {
		_, err := es.Indices.Create("posts").
			Request(&create.Request{
				Mappings: &types.TypeMapping{
					Properties: map[string]types.Property{
						"id": types.IntegerNumberProperty{},
						"title": types.TextProperty{
							Analyzer: &RussianAnalyzerName,
							Fields: map[string]types.Property{
								"raw": &types.KeywordProperty{},
								"ngram": &types.TextProperty{
									Analyzer: &RussianNgramAnalyzer,
								},
								"fuzzy": &types.TextProperty{
									Analyzer: &RussianFuzzyAnalyzer,
								},
							},
						},
						"body": types.TextProperty{
							Analyzer: &RussianAnalyzerName,
							Fields: map[string]types.Property{
								"raw": &types.KeywordProperty{},
								"ngram": &types.TextProperty{
									Analyzer: &RussianNgramAnalyzer,
								},
								"fuzzy": &types.TextProperty{
									Analyzer: &RussianFuzzyAnalyzer,
								},
							},
						},
						"createdAt": types.DateProperty{},
						"updatedAt": types.DateProperty{},
						"deletedAt": types.DateProperty{},
						"embedding": types.DenseVectorProperty{
							Type: "dense_vector",
							Dims: &EmbeddingDims,
							IndexOptions: &types.DenseVectorIndexOptions{
								Type: densevectorindexoptionstype.Hnsw,
							},
						},
					},
				},
				Settings: &types.IndexSettings{
					MaxNgramDiff:     &MaxNgramDifference,
					NumberOfReplicas: &NumberOfReplicas,
					Analysis: &types.IndexSettingsAnalysis{
						Filter: map[string]types.TokenFilter{
							"russian_stop":    types.StopTokenFilter{Stopwords: "_russian_"},
							"russian_stemmer": types.NewRussianStemTokenFilter(),
							"ngram_filter": types.NGramTokenFilter{
								MinGram: &MinNgram,
								MaxGram: &MaxNgram,
							},
						},
						Analyzer: map[string]types.Analyzer{
							RussianAnalyzerName: &types.CustomAnalyzer{
								Tokenizer: "standard",
								Filter:    []string{"lowercase", "russian_stop", "russian_stemmer"},
							},
							RussianNgramAnalyzer: &types.CustomAnalyzer{
								Tokenizer: "standard",
								Filter:    []string{"lowercase", "russian_stop", "russian_stemmer", "ngram_filter"},
							},
							RussianFuzzyAnalyzer: &types.CustomAnalyzer{
								Tokenizer: "standard",
								Filter:    []string{"lowercase"},
							},
						},
					},
				},
			}).
			Do(c)
		if err != nil {
			return fmt.Errorf("failed to create index: %s", err)
		}
		log.Println("Created index 'posts'")
	}
	return nil
}
