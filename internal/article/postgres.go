package article

import (
	"context"
	"errors"
	"fmt"
	"strings"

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

func (r *PostgresRepository) List(ctx context.Context, input ListArticlesInput) (ListArticlesResult, error) {
	conditions := []string{
		"a.created_at IS NOT NULL",
	}

	args := make([]any, 0)

	if input.Author != "" {
		author := strings.NewReplacer(
			`\`, `\\`,
			`%`, `\%`,
			`_`, `\_`,
		).Replace(input.Author)

		args = append(args, "%"+author+"%")

		conditions = append(conditions,
			fmt.Sprintf(
				"a.author_id IN (SELECT id FROM authors WHERE name ILIKE $%d ESCAPE E'\\\\')",
				len(args),
			),
		)
	}

	if input.Query != "" {
		keyword := strings.NewReplacer(
			`\`, `\\`,
			`%`, `\%`,
			`_`, `\_`,
		).Replace(input.Query)

		args = append(args, "%"+keyword+"%")

		conditions = append(conditions,
			fmt.Sprintf(
				"(a.title ILIKE $%d ESCAPE E'\\\\' OR a.body ILIKE $%d ESCAPE E'\\\\')",
				len(args),
				len(args),
			),
		)
	}

	if input.Cursor != nil {
		args = append(args,
			input.Cursor.CreatedAt,
			input.Cursor.ID,
		)

		conditions = append(conditions,
			fmt.Sprintf(
				"(a.created_at, a.id) < ($%d, $%d)",
				len(args)-1,
				len(args),
			),
		)
	}

	query := fmt.Sprintf(`
		SELECT
			a.id,
			a.author_id,
			a.title,
			a.body,
			a.created_at
		FROM articles_kd7 a
		WHERE %s
		ORDER BY a.created_at DESC NULLS LAST, a.id DESC
		LIMIT $%d
	`,
		strings.Join(conditions, " AND "),
		len(args)+1,
	)

	args = append(args, input.Limit+1)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return ListArticlesResult{}, fmt.Errorf(
			"repository.article.List: %w",
			err,
		)
	}
	defer rows.Close()

	articles := make([]Article, 0, input.Limit+1)

	for rows.Next() {
		var article Article

		err := rows.Scan(
			&article.ID,
			&article.AuthorID,
			&article.Title,
			&article.Body,
			&article.CreatedAt,
		)
		if err != nil {
			return ListArticlesResult{}, fmt.Errorf(
				"repository.article.List: scan article: %w",
				err,
			)
		}

		articles = append(articles, article)
	}

	if err := rows.Err(); err != nil {
		return ListArticlesResult{}, fmt.Errorf(
			"repository.article.List: iterate articles: %w",
			err,
		)
	}

	hasNext := len(articles) > input.Limit

	if hasNext {
		articles = articles[:input.Limit]
	}

	var nextCursor *ArticleCursor

	if hasNext {
		lastArticle := articles[len(articles)-1]

		nextCursor = &ArticleCursor{
			CreatedAt: lastArticle.CreatedAt,
			ID:        lastArticle.ID,
		}
	}

	return ListArticlesResult{
		Articles:   articles,
		NextCursor: nextCursor,
		HasNext:    hasNext,
	}, nil
}
