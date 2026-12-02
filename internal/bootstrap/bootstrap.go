package bootstrap

import (
	"context"
	"net/http"

	"articlesvc-kd7/internal/article"
	"articlesvc-kd7/internal/config"
	"articlesvc-kd7/internal/database"
	httptransport "articlesvc-kd7/internal/transport/http"
	"articlesvc-kd7/internal/validator"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	server *http.Server
	pool   *pgxpool.Pool
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		return nil, err
	}

	repo := article.NewPostgresRepository(pool)
	service := article.NewService(repo)
	requestValidator := validator.New()

	articleHandler := httptransport.NewArticleHandler(
		service,
		requestValidator,
	)

	router := httptransport.NewRouter(articleHandler)
	server := httptransport.NewServer(cfg, router)

	return &App{
		server: server,
		pool:   pool,
	}, nil
}

func (a *App) ListenAndServe() error {
	return a.server.ListenAndServe()
}

func (a *App) Shutdown(ctx context.Context) error {
	if err := a.server.Shutdown(ctx); err != nil {
		return err
	}

	a.pool.Close()
	return nil
}

func (a *App) Close() {
	a.pool.Close()
}
