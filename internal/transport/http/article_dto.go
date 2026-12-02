package http

type createArticleRequest struct {
	AuthorID string `json:"author_id" validate:"notblank"`
	Title    string `json:"title" validate:"notblank"`
	Body     string `json:"body" validate:"notblank"`
}
