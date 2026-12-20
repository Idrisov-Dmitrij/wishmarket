package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"wishmarket/messaging"
	"wishmarket/messaging/rabbitmq"
	"wishmarket/orders_service/internal/application"
	"wishmarket/orders_service/internal/infrastructure/repository"
	"wishmarket/orders_service/internal/transport/events"
	httptransport "wishmarket/orders_service/internal/transport/http"
)

func main() {
	if err := run(); err != nil {
		slog.Error(
			"orders service failed",
			"error", err,
		)
		os.Exit(1)
	}
}

func run() error {
	port := getEnv("PORT", "8081")
	dataDir := getEnv("DATA_DIR", "./data")

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	sqliteRepository, err := repository.NewSQLiteRepository(ctx, filepath.Join(dataDir, "orders.db"))
	if err != nil {
		return err
	}
	defer sqliteRepository.Close()

	service := application.NewService(sqliteRepository)
	handler := httptransport.NewHandler(service)
	router := httptransport.NewRouter(handler)

	brokerURL := getEnv("AMQP_URL", "amqp://guest:guest@localhost:5672/")
	workerCtx, stopWorkers := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer workers.Wait()
	defer stopWorkers()

	workers.Go(func() {
		rabbitmq.Run(workerCtx, brokerURL, messaging.PaymentRequests, rabbitmq.Publisher(sqliteRepository.Outbox()))
	})
	workers.Go(func() {
		rabbitmq.Run(workerCtx, brokerURL, messaging.PaymentResults, rabbitmq.Consumer(events.NewHandler(service)))
	})

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		slog.Info(
			"orders service started",
			"port", port,
		)

		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil

	case <-ctx.Done():
		slog.Info("shutting down orders service")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			server.Close()
			return err
		}

		return nil
	}
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	return value
}
