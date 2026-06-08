package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/asharansari/finsettle-chain/internal/eventindexer"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := eventindexer.NewFileStore(env("FINSETTLE_INDEXER_DATA", ".finsettle-indexer"))
	if err != nil {
		log.Fatal(err)
	}

	startHeight := envInt64("FINSETTLE_INDEXER_START_HEIGHT", 0)
	if startHeight > 0 {
		if err := store.SetLastHeight(ctx, startHeight-1); err != nil {
			log.Fatal(err)
		}
	}

	source := eventindexer.NewRPCSource(env("FINSETTLE_RPC_URL", "http://localhost:26657"))
	poller := eventindexer.NewPoller(source, store, envDuration("FINSETTLE_INDEXER_INTERVAL", 3*time.Second), log.Default())
	go func() {
		if err := poller.Run(ctx); err != nil && ctx.Err() == nil {
			log.Printf("poller stopped: %v", err)
		}
	}()

	addr := env("FINSETTLE_INDEXER_ADDR", ":8081")
	server := &http.Server{
		Addr:    addr,
		Handler: eventindexer.NewServer(store).Routes(),
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Printf("event indexer listening on %s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func env(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt64(key string, fallback int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
