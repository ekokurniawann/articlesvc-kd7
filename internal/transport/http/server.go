package http

import (
	"net"
	stdhttp "net/http"
	"strconv"
	"time"

	"articlesvc-kd7/internal/config"
)

func NewServer(cfg config.Config, handler stdhttp.Handler) *stdhttp.Server {
	return &stdhttp.Server{
		Addr: net.JoinHostPort(
			cfg.Server.Host,
			strconv.Itoa(cfg.Server.Port),
		),
		Handler:        handler,
		ReadTimeout:    time.Duration(cfg.Server.ReadTimeout),
		WriteTimeout:   time.Duration(cfg.Server.WriteTimeout),
		IdleTimeout:    time.Duration(cfg.Server.IdleTimeout),
		MaxHeaderBytes: cfg.Server.MaxHeaderBytes,
	}
}
