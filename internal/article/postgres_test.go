package article

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresRepository_Create(t *testing.T) {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		t.Skip("DATABASE_DSN is not set")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	repo := NewPostgresRepository(pool)

	article := Article{
		ID:        uuid.NewString(),
		AuthorID:  uuid.NewString(),
		Title:     "Integration Test",
		Body:      "Testing article creation",
		CreatedAt: time.Now().UTC().Truncate(time.Microsecond),
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM articles_kd7 WHERE id = $1`, article.ID)
		_, _ = pool.Exec(ctx, `DELETE FROM authors WHERE id = $1`, article.AuthorID)
	})

	_, err = pool.Exec(ctx, `
		INSERT INTO authors (id, name)
		VALUES ($1, $2)
	`, article.AuthorID, "Test Author")
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.Create(ctx, article); err != nil {
		t.Fatal(err)
	}

	var got Article
	err = pool.QueryRow(ctx, `
		SELECT id, author_id, title, body, created_at
		FROM articles_kd7
		WHERE id = $1
	`, article.ID).Scan(
		&got.ID,
		&got.AuthorID,
		&got.Title,
		&got.Body,
		&got.CreatedAt,
	)
	if err != nil {
		t.Fatal(err)
	}

	if got.ID != article.ID ||
		got.AuthorID != article.AuthorID ||
		got.Title != article.Title ||
		got.Body != article.Body ||
		!got.CreatedAt.Equal(article.CreatedAt) {
		t.Errorf("got %+v, want %+v", got, article)
	}
}

func TestPostgresRepository_Create_WithoutAuthor(t *testing.T) {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		t.Skip("DATABASE_DSN is not set")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	repo := NewPostgresRepository(pool)

	article := Article{
		ID:        uuid.NewString(),
		AuthorID:  uuid.NewString(),
		Title:     "Integration Test",
		Body:      "Testing missing author",
		CreatedAt: time.Now().UTC().Truncate(time.Microsecond),
	}

	err = repo.Create(ctx, article)
	if !errors.Is(err, ErrAuthorNotFound) {
		t.Fatalf("expected ErrAuthorNotFound, got %v", err)
	}
}

func TestPostgresRepository_Create_DuplicateID(t *testing.T) {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		t.Skip("DATABASE_DSN is not set")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	repo := NewPostgresRepository(pool)

	authorID := uuid.NewString()
	article := Article{
		ID:        uuid.NewString(),
		AuthorID:  authorID,
		Title:     "Integration Test",
		Body:      "Testing duplicate ID",
		CreatedAt: time.Now().UTC().Truncate(time.Microsecond),
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM articles_kd7 WHERE id = $1`, article.ID)
		_, _ = pool.Exec(ctx, `DELETE FROM authors WHERE id = $1`, authorID)
	})

	if _, err := pool.Exec(ctx,
		`INSERT INTO authors (id, name) VALUES ($1, $2)`,
		authorID, "Test Author",
	); err != nil {
		t.Fatal(err)
	}

	if err := repo.Create(ctx, article); err != nil {
		t.Fatal(err)
	}

	article.Title = "Duplicate Article"

	if err := repo.Create(ctx, article); !errors.Is(err, ErrArticleAlreadyExists) {
		t.Fatalf("expected ErrArticleAlreadyExists, got %v", err)
	}
}
