package main

import (
	"articlesvc-kd7/internal/bootstrap"
	"articlesvc-kd7/internal/config"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load("config.yml")
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	app, err := bootstrap.New(ctx, *cfg)
	if err != nil {
		return err
	}

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- app.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		app.Close()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}

	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			time.Duration(cfg.Server.ShutdownTimeout),
		)
		defer cancel()

		if err := app.Shutdown(shutdownCtx); err != nil {
			return err
		}

		if err := <-serverErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	}

	return nil
}
