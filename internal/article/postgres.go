package article

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		pool: pool,
	}
}

func (r *PostgresRepository) Create(ctx context.Context, article Article) error {
	_, err := r.pool.Exec(ctx, `
			INSERT INTO articles_kd7 (
				id,
				author_id,
				title,
				body,
				created_at
			)
			VALUES ($1, $2, $3, $4, $5)
	`,
		article.ID,
		article.AuthorID,
		article.Title,
		article.Body,
		article.CreatedAt,
	)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			switch pgErr.Code {
			case "23505":
				return fmt.Errorf(
					"repository.article.Create: %w: %w",
					ErrArticleAlreadyExists,
					err,
				)
			case "23503":
				return fmt.Errorf(
					"repository.article.Create: %w: %w",
					ErrAuthorNotFound,
					err,
				)
			}
		}

		return fmt.Errorf("repository.article.Create: %w", err)
	}

	return nil
}
