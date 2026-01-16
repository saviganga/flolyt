package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/saviganga/flolyt/api/v1/dto"
	"github.com/saviganga/flolyt/config"
	"github.com/saviganga/flolyt/internal/database"
	"github.com/saviganga/flolyt/internal/logger"
	"github.com/saviganga/flolyt/internal/services"
	"github.com/saviganga/flolyt/internal/utils/httputil"

	"github.com/saviganga/flolyt/api"
	dataIngestProvider "github.com/saviganga/flolyt/external/data_ingest"
)

func main() {
	httputil.InitHTTPClient()
	dto.InitValidator()
	ctx := context.Background()

	if err := run(ctx); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "startup error: %s\n", err)
		os.Exit(1)
	}
}

func run(_ context.Context) error {
	// --- Config ---
	cfg := config.NewConfig()
	if err := cfg.LoadConfig(); err != nil {
		fmt.Println(err)
		return fmt.Errorf("failed to load config: %w", err)
	}
	fmt.Printf("config loaded for environment: %s\n", cfg.Environment)

	log, err := logger.NewLogger(cfg, logger.INFO, cfg.ErrorReportChannelWebhook, new(logger.ConsoleDestination))
	if err != nil {
		return fmt.Errorf("error initialising logger: %w", err)
	}
	log.InfoWithoutRequestID("logger initialized...")

	// --- DB ---
	db, err := config.NewDatabase(cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	// // database repo
	repo := database.NewGormRepository(db.DB)
	log.InfoWithoutRequestID("database initialized...")

	dataIngestProvider := dataIngestProvider.NewAirByte(cfg)

	// --- Service Bundle ---
	serviceBundle := services.NewBundle(repo, cfg, *log, dataIngestProvider)

	port := "8000" // default.
	if !strings.EqualFold(cfg.ServerPort, "") {
		port = cfg.ServerPort
	}

	// --- HTTP Server ---
	srv := &http.Server{
		Addr:         net.JoinHostPort("0.0.0.0", port),
		Handler:      api.NewServer(serviceBundle, cfg),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// --- Start server ---
	go func() {
		log.InfoWithoutRequestID(fmt.Sprintf("server is listening on port :%s", port))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.InfoWithoutRequestID("start server error...")
		}
	}()

	// --- Graceful shutdown ---
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig

		ctxShutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctxShutdown); err != nil {
			log.InfoWithoutRequestID("shutdown server error...")
		}
	}()

	wg.Wait()
	return nil
}
