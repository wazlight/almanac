package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"almanac/internal/entertainment"
	"almanac/internal/habits"
	"almanac/internal/httpapi"
	"almanac/internal/llm"
	"almanac/internal/news"
	"almanac/internal/profile"
	"almanac/internal/ranking"
	"almanac/internal/storage"
)

func main() {
	port := envOr("ALMANAC_PORT", "8080")
	dbPath := envOr("ALMANAC_DB_PATH", "./data/almanac.db")

	db, err := storage.Open(dbPath)
	if err != nil {
		log.Fatalf("failed to open sqlite db at %s: %v", dbPath, err)
	}
	defer func() {
		if cerr := db.Close(); cerr != nil {
			log.Printf("error closing db: %v", cerr)
		}
	}()

	profSvc := profile.NewService(db)
	habSvc := habits.NewService(db)
	entSvc := entertainment.NewService(db)
	newsFetcher := news.NewFetcher(db)
	if err := newsFetcher.EnsureSeeded(); err != nil {
		log.Fatalf("failed to seed rss sources: %v", err)
	}
	rankSvc := ranking.NewService(db, profSvc, newsFetcher)
	llmClient := llm.NewClient(db)

	srv := httpapi.NewServer(db, profSvc, habSvc, entSvc, newsFetcher, rankSvc, llmClient)

	// Warm up RSS cache in background so initial page load is snappy without blocking startup.
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_ = newsFetcher.RefreshIfStale(ctx)
	}()

	httpSrv := &http.Server{
		Addr:              ":" + port,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Almanac listening on http://localhost:%s (db: %s)", port, dbPath)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		if err != nil {
			log.Fatalf("server failed: %v", err)
		}
	case <-sigCtx.Done():
		log.Println("shutting down gracefully...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(ctx); err != nil {
			log.Printf("shutdown error: %v", err)
		}
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
