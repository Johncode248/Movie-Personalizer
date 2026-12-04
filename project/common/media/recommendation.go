package mediapg

type Match struct {
	Similarity float64 `json:"similarity"`
	Percent    int     `json:"percent"`
	Because    string  `json:"because,omitempty"`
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
