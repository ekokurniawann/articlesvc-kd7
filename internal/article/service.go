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
