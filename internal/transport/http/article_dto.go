package http

import (
	"articlesvc-kd7/internal/article"
	"time"
)

type createArticleRequest struct {
	AuthorID string `json:"author_id" validate:"notblank"`
	Title    string `json:"title" validate:"notblank"`
	Body     string `json:"body" validate:"notblank"`
}

type listArticlesRequest struct {
	Query  string `validate:"max=100"`
	Author string
	Limit  int
	Cursor string
}

type articleResponse struct {
	ID        string    `json:"id"`
	AuthorID  string    `json:"author_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type listArticlesResponse struct {
	Articles   []articleResponse `json:"articles"`
	HasNext    bool              `json:"has_next"`
	NextCursor *string           `json:"next_cursor"`
}

func toArticleResponse(a article.Article) articleResponse {
	return articleResponse{
		ID:        a.ID,
		AuthorID:  a.AuthorID,
		Title:     a.Title,
		Body:      a.Body,
		CreatedAt: a.CreatedAt,
	}
}

func toListArticlesResponse(
	result article.ListArticlesResult,
) (listArticlesResponse, error) {
	articles := make([]articleResponse, 0, len(result.Articles))

	for _, item := range result.Articles {
		articles = append(articles, toArticleResponse(item))
	}

	var nextCursor *string

	if result.NextCursor != nil {
		token, err := encodeCursor(*result.NextCursor)
		if err != nil {
			return listArticlesResponse{}, err
		}

		nextCursor = &token
	}

	return listArticlesResponse{
		Articles:   articles,
		HasNext:    result.HasNext,
		NextCursor: nextCursor,
	}, nil
}
