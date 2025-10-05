package models

type SearchType string

const (
	SearchRegular   SearchType = "regular"
	SearchNgram     SearchType = "ngram"
	SearchFuzzy     SearchType = "fuzzy"
	SearchEmbedding SearchType = "embedding"
)
