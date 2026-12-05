package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strconv"

	"github.com/mahdi-lnx/lvs/internal/cli"
	"github.com/mahdi-lnx/lvs/internal/handlers"
)

func newServer(ctx context.Context, config cli.Config, logger *slog.Logger) (*http.Server, error) {
	//TODO: finish this function

	mux := http.NewServeMux()

	mux.Handle("GET /", handlers.NewStaticHandler(nil)) //TODO: pass the correct root
	mux.Handle("GET /_lvs/sse", nil)                    //TODO: pass the correct chain

	server := http.Server{
		Addr: net.JoinHostPort(
			config.Addr,
			strconv.Itoa(config.Port),
		),
		Handler: mux,
	}

	return &server, nil
}

func run(ctx context.Context, config cli.Config, logger *slog.Logger) error {
	//TODO: completet this function

	server, err := newServer(ctx, config, logger)

	if err != nil {
		return err
	}

	server.ListenAndServe()

	return nil
}
