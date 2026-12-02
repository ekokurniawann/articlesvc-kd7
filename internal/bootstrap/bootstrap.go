package bootstrap

import (
	"context"
	"net/http"

	"articlesvc-kd7/internal/config"
	httptransport "articlesvc-kd7/internal/transport/http"
)

type App struct {
	server *http.Server
}

func New(cfg config.Config) (*App, error) {
	router := httptransport.NewRouter()
	server := httptransport.NewServer(cfg, router)

	return &App{
		server: server,
	}, nil
}

func (a *App) ListenAndServe() error {
	return a.server.ListenAndServe()
}

func (a *App) Shutdown(ctx context.Context) error {
	return a.server.Shutdown(ctx)
}
