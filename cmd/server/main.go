package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"websocketbasics/internals/handler"
	"websocketbasics/internals/hub"
	"websocketbasics/internals/poller"
	"websocketbasics/internals/service"

	"github.com/go-chi/chi/v5"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	r := chi.NewRouter()
	h := hub.NewHub()
	handler.NewRouter(ctx, r, h)
	cryptoSvc := service.NewCryptoService(h)
	cryptoPoller := poller.NewCryptoPoller(cryptoSvc)
	go func() {
		cryptoPoller.FetchPrice(ctx)
	}()
	server := &http.Server{
		Addr:    ":8500",
		Handler: r,
	}
	serverErr := make(chan error, 1)
	go func() {
		slog.Info("Server running on ", "port", server.Addr)
		if err := server.ListenAndServe(); err != nil {
			serverErr <- err
		}

	}()
	select {
	case <-ctx.Done():
		slog.Info("server shutting down")
	case err := <-serverErr:
		slog.Error("Server failed", "error", err)
	}
	serverCtx, stop := context.WithTimeout(ctx, time.Second*10)
	defer stop()
	server.Shutdown(serverCtx)
	slog.Info("server stopped")

}
