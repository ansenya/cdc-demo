package repositories

import (
	"api/models"
	"context"
	"encoding/json"
	"fmt"
	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/typedapi/core/search"
	"github.com/elastic/go-elasticsearch/v9/typedapi/types"
	"slices"
	"sort"
)

// search
type postSearchRepository struct {
	ElasticsearchClient *elasticsearch.TypedClient
	Cache               *Cache
}

func (r postSearchRepository) Index(post *models.Post) error {
	// в текущей реализации проекта и не нужно
	return fmt.Errorf("not implemented")
}

func (r postSearchRepository) Delete(id int) error {
	// в текущей реализации проекта и не нужно
	return fmt.Errorf("not implemented")
}

func (r postSearchRepository) Search(query string, offset, limit int, searchTypes []models.SearchType, embeddingQuery []float32) ([]models.Post, bool, error) {
	if len(searchTypes) == 0 || query == "" {
		return []models.Post{}, false, nil
	}
	incrementedLimit := limit + 1

	// constants
	baseBoost := r.Cache.Get(BASE_BOOST)
	fuzzyBoost := r.Cache.Get(BASE_BOOST)
	ngramBoost := r.Cache.Get(BASE_BOOST)
	bm25Weight := float64(r.Cache.Get(BM25_WEIGHT))
	knnWeight := float64(r.Cache.Get(KNN_WEIGHT))

	var knnResult *search.Response
	var knnPosts []models.Post
	if slices.Contains(searchTypes, models.SearchEmbedding) {
		var err error
		knnResult, err = r.getKnnResult(embeddingQuery, incrementedLimit, offset)
		if err != nil {
			return []models.Post{}, false, err
		}
		for _, hit := range knnResult.Hits.Hits {
			var p models.Post
			if err := json.Unmarshal(hit.Source_, &p); err != nil {
				return nil, false, err
			}
			p.Score = (*float64)(hit.Score_)
			knnPosts = append(knnPosts, p)
		}
	}

	if len(searchTypes) == 1 && slices.Contains(searchTypes, models.SearchEmbedding) {
		return knnPosts, false, nil
	}

	var queries []types.Query
	for _, searchType := range searchTypes {
		switch searchType {
		case models.SearchRegular:
			queries = append(queries, types.Query{Match: map[string]types.MatchQuery{"title": {Query: query, Boost: &baseBoost}}})
			queries = append(queries, types.Query{Match: map[string]types.MatchQuery{"body": {Query: query, Boost: &baseBoost}}})
			break
		case models.SearchFuzzy:
			queries = append(queries, types.Query{Match: map[string]types.MatchQuery{"title.fuzzy": {Query: query, Fuzziness: "AUTO", Boost: &fuzzyBoost}}})
			queries = append(queries, types.Query{Match: map[string]types.MatchQuery{"body.fuzzy": {Query: query, Fuzziness: "AUTO", Boost: &fuzzyBoost}}})
			break
		case models.SearchNgram:
			queries = append(queries, types.Query{Match: map[string]types.MatchQuery{"title.ngram": {Query: query, Boost: &ngramBoost}}})
			queries = append(queries, types.Query{Match: map[string]types.MatchQuery{"body.ngram": {Query: query, Boost: &ngramBoost}}})
			break
		default:
			break
		}
	}
	bm25Res, err := r.ElasticsearchClient.Search().Index("posts").Request(&search.Request{From: &offset, Size: &incrementedLimit, Query: &types.Query{Bool: &types.BoolQuery{Should: queries}}}).Do(context.TODO())
	if err != nil {
		return nil, false, err
	}

	bm25Posts := make([]models.Post, 0, len(bm25Res.Hits.Hits))
	if len(bm25Res.Hits.Hits) > 0 {
		minScore, maxScore := float64(*bm25Res.Hits.Hits[0].Score_), float64(*bm25Res.Hits.Hits[0].Score_)
		for _, hit := range bm25Res.Hits.Hits {
			if float64(*hit.Score_) < minScore {
				//minScore = float64(*hit.Score_)
				minScore = 0.0
			} else if float64(*hit.Score_) > maxScore {
				maxScore = float64(*hit.Score_)
			}
		}
		for _, hit := range bm25Res.Hits.Hits {
			var p models.Post
			if err := json.Unmarshal(hit.Source_, &p); err != nil {
				return nil, false, err
			}
			if minScore == maxScore {
				score := 1.0
				p.Score = &score
			} else {
				score := (float64(*hit.Score_) - minScore) / (maxScore - minScore)
				p.Score = &score
			}
			bm25Posts = append(bm25Posts, p)
		}
	}

	type PostScore struct {
		Post       models.Post
		BM25Score  float64
		KnnScore   float64
		FinalScore float64
	}
	combined := make(map[uint]PostScore)

	for _, p := range bm25Posts {
		combined[p.ID] = PostScore{
			Post:      p,
			BM25Score: *p.Score,
			KnnScore:  0,
		}
	}

	for _, p := range knnPosts {
		if existing, ok := combined[p.ID]; ok {
			existing.KnnScore = *p.Score
			combined[p.ID] = existing
		} else {
			combined[p.ID] = PostScore{
				Post:      p,
				BM25Score: 0,
				KnnScore:  *p.Score,
			}
		}
	}

	finalPosts := make([]models.Post, 0, len(combined))
	for _, v := range combined {
		v.FinalScore = v.BM25Score*bm25Weight + v.KnnScore*knnWeight
		v.Post.Score = &v.FinalScore
		finalPosts = append(finalPosts, v.Post)
	}

	sort.Slice(finalPosts, func(i, j int) bool {
		return *finalPosts[i].Score > *finalPosts[j].Score
	})

	hasMore := false
	if len(finalPosts) > limit {
		hasMore = true
		finalPosts = finalPosts[:limit]
	}
	return finalPosts, hasMore, nil
}

func (r postSearchRepository) getKnnResult(embeddingQuery []float32, incrementedLimit int, offset int) (*search.Response, error) {
	knnLimit := int(r.Cache.Get(KNN_LIMIT))

	query := types.Query{
		Bool: &types.BoolQuery{
			Should: []types.Query{
				{
					Knn: &types.KnnQuery{
						Field:       "embedding",
						QueryVector: embeddingQuery,
						K:           &knnLimit,
					},
				},
			},
		},
	}
	res, err := r.ElasticsearchClient.Search().Index("posts").Request(&search.Request{From: &offset, Size: &incrementedLimit, Query: &query}).Do(context.TODO())
	if err != nil {
		return nil, fmt.Errorf("failed to get knn result: %w", err)
	}
	return res, err
}

func NewPostSearchRepository(elasticsearchClient *elasticsearch.TypedClient, cache *Cache) PostSearchRepository {
	return postSearchRepository{
		ElasticsearchClient: elasticsearchClient,
		Cache:               cache,
	}
}
