package mediapg

type PageResponse struct {
	Items []Media `json:"items"`
	Page  int     `json:"page"`
	Limit int     `json:"limit"`
	Total int     `json:"total"`
}

func NewPageResponse(items []Media, page, limit, total int) PageResponse {
	if items == nil {
		items = []Media{}
	}
	return PageResponse{Items: items, Page: page, Limit: limit, Total: total}
}
