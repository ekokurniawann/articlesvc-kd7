package article

import (
	"context"
	"errors"
	"testing"
)

type fakeArticleRepository struct {
	article Article
	err     error
}

func (f *fakeArticleRepository) Create(
	ctx context.Context,
	article Article,
) error {
	f.article = article
	// return nil
	return f.err

}

func TestService_Create(t *testing.T) {
	repo := &fakeArticleRepository{}
	service := NewService(repo)

	input := CreateArticleInput{
		AuthorID: "author-1",
		Title:    "Test Article",
		Body:     "Testing article creation",
	}

	if err := service.Create(context.Background(), input); err != nil {
		t.Fatal(err)
	}

	got := repo.article

	if got.ID == "" {
		t.Error("expected article ID to be generated")
	}

	if got.AuthorID != input.AuthorID ||
		got.Title != input.Title ||
		got.Body != input.Body {
		t.Errorf("got %+v, want input %+v", got, input)
	}

	if got.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestService_Create_RepositoryError(t *testing.T) {
	repo := &fakeArticleRepository{
		err: errors.New("database error"),
	}

	service := NewService(repo)

	err := service.Create(context.Background(), CreateArticleInput{
		AuthorID: "author-1",
		Title:    "Test Article",
		Body:     "Testing repository error",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
