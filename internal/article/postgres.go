package article

import (
	"context"
	"fmt"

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
		return fmt.Errorf("insert article: %w", err)
	}

	return nil
}
