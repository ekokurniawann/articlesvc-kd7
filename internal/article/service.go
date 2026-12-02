package article

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	repo articleRepository
}

func NewService(repo articleRepository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Create(ctx context.Context, input CreateArticleInput) error {
	article := Article{
		ID:        uuid.NewString(),
		AuthorID:  input.AuthorID,
		Title:     input.Title,
		Body:      input.Body,
		CreatedAt: time.Now().UTC(),
	}

	return s.repo.Create(ctx, article)
}

func (s *Service) List(ctx context.Context, input ListArticlesInput) (ListArticlesResult, error) {
	if input.Limit == 0 {
		input.Limit = 20
	}

	if input.Limit < 1 || input.Limit > 100 {
		return ListArticlesResult{}, ErrInvalidArticleLimit
	}

	return s.repo.List(ctx, input)
}
