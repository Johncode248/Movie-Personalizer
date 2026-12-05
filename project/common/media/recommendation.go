package mediapg

import "math"

type Match struct {
	Similarity float64 `json:"similarity"`
	Percent    int     `json:"percent"`
}

func NewMatch(similarity float64) *Match {
	return &Match{
		Similarity: math.Round(similarity*1000) / 1000,
		Percent:    int(math.Round(min(max(similarity, 0), 1) * 100)),
	}
}

type Recommendation struct {
	Media
	Match *Match `json:"match,omitempty"`
}

type RecommendationResponse struct {
	Items []Recommendation `json:"items"`
}

func NewRecommendationResponse(items []Recommendation) RecommendationResponse {
	if items == nil {
		items = []Recommendation{}
	}
	return RecommendationResponse{Items: items}
}
