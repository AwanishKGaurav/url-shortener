package url

type urlRequest struct {
	URL string `json:"url"`
}

type shortUrlsRow struct {
	ID        int32 `json:"id"`
	URL       string `json:"url"`
	ShortCode string `json:"shortCode"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

type shortUrlsRowStats struct {
	ID        int32 `json:"id"`
	URL       string `json:"url"`
	ShortCode string `json:"shortCode"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
	AccessCount int32 `json:"accessCount"`
}