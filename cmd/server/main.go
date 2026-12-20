package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/rs/zerolog"

	"github.com/Padomart/customer-cabinet/assets"
	"github.com/Padomart/customer-cabinet/internal/adapter/repository"
	"github.com/Padomart/customer-cabinet/internal/adapter/storage"
	"github.com/Padomart/customer-cabinet/internal/delivery/httpapi"
	"github.com/Padomart/customer-cabinet/internal/usecase"
	"github.com/Padomart/customer-cabinet/web"
)

func main() {
	log := zerolog.New(os.Stdout).With().Timestamp().Logger()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, log); err != nil {
		log.Fatal().Err(err).Msg("server stopped")
	}
}

func run(ctx context.Context, log zerolog.Logger) error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
		return fmt.Errorf("invalid PORT %q", port)
	}
	repo, err := repository.New(assets.Files)
	if err != nil {
		return err
	}
	service := usecase.Service{
		Orders: repo, Invoices: storage.InvoiceStorage{Files: assets.Files}, DemoOffer: repo.DemoOffer,
	}
	router, err := httpapi.New(service, web.Files, log)
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr: ":" + port, Handler: router,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	stopped := make(chan error, 1)
	go func() {
		log.Info().Str("addr", server.Addr).Msg("starting server")
		stopped <- server.ListenAndServe()
	}()

	select {
	case err := <-stopped:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		log.Info().Msg("shutting down")
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
