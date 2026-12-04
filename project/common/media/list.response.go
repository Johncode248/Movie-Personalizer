package mediapg

type ListResponse struct {
	Items []Media `json:"items"`
}

func NewListResponse(items []Media) ListResponse {
	if items == nil {
		items = []Media{}
	}
	return ListResponse{Items: items}
}
