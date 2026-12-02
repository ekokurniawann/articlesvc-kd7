package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"articlesvc-kd7/internal/article"
	"articlesvc-kd7/internal/validator"
)

type fakeArticleRepository struct{}

func (f *fakeArticleRepository) Create(
	ctx context.Context,
	article article.Article,
) error {
	return nil
}

func newTestRouter() http.Handler {
	repo := &fakeArticleRepository{}
	service := article.NewService(repo)
	requestValidator := validator.New()
	handler := NewArticleHandler(service, requestValidator)

	return NewRouter(handler)
}

func TestRouterHealth(t *testing.T) {
	router := newTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if body := rec.Body.String(); body != "OK" {
		t.Errorf("expected body %q, got %q", "OK", body)
	}
}

func TestRouterNotFound(t *testing.T) {
	router := newTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}
