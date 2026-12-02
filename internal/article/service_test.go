package article

import (
	"context"
	"errors"
	"testing"
)

type fakeArticleRepository struct {
	article    Article
	listInput  ListArticlesInput
	listResult ListArticlesResult
	err        error
	listCalled bool
}

func (f *fakeArticleRepository) Create(
	ctx context.Context,
	article Article,
) error {
	f.article = article
	// return nil
	return f.err

}

func (f *fakeArticleRepository) List(
	ctx context.Context,
	input ListArticlesInput,
) (ListArticlesResult, error) {
	f.listInput = input
	f.listCalled = true

	return f.listResult, f.err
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

func TestService_List_DefaultLimit(t *testing.T) {
	repo := &fakeArticleRepository{}
	service := NewService(repo)

	_, err := service.List(context.Background(), ListArticlesInput{})
	if err != nil {
		t.Fatal(err)
	}

	if !repo.listCalled {
		t.Fatal("expected repository List to be called")
	}

	if repo.listInput.Limit != 20 {
		t.Errorf("got limit %d, want 20", repo.listInput.Limit)
	}
}

func TestService_List_ValidLimit(t *testing.T) {
	repo := &fakeArticleRepository{}
	service := NewService(repo)

	input := ListArticlesInput{
		Limit: 50,
	}

	_, err := service.List(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}

	if !repo.listCalled {
		t.Fatal("expected repository List to be called")
	}

	if repo.listInput.Limit != 50 {
		t.Errorf("got limit %d, want 50", repo.listInput.Limit)
	}
}

func TestService_List_InvalidLimit(t *testing.T) {
	tests := []struct {
		name  string
		limit int
	}{
		{
			name:  "negative limit",
			limit: -1,
		},
		{
			name:  "limit exceeds maximum",
			limit: 101,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeArticleRepository{}
			service := NewService(repo)

			_, err := service.List(context.Background(), ListArticlesInput{
				Limit: tt.limit,
			})

			if !errors.Is(err, ErrInvalidArticleLimit) {
				t.Errorf("got error %v, want %v", err, ErrInvalidArticleLimit)
			}

			if repo.listCalled {
				t.Error("repository List should not be called")
			}
		})
	}
}
