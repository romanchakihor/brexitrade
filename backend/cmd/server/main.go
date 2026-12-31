package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"brexitrade/backend/internal/config"
	"brexitrade/backend/internal/db"
	"brexitrade/backend/internal/handlers"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "-healthcheck" {
		port := strings.TrimSpace(os.Getenv("PORT"))
		if port == "" {
			port = "9000"
		}
		tr := &http.Transport{Proxy: nil}
		client := &http.Client{Timeout: 3 * time.Second, Transport: tr}
		resp, err := client.Get("http://127.0.0.1:" + port + "/api/health")
		if err != nil {
			fmt.Fprintf(os.Stderr, "healthcheck request failed: %v\n", err)
			os.Exit(1)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			fmt.Fprintf(os.Stderr, "healthcheck status: %d\n", resp.StatusCode)
			os.Exit(1)
		}
		os.Exit(0)
	}

	cfg := config.Load()

	conn, err := db.ConnectAndMigrate(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("[fatal] database setup failed: %v", err)
	}
	defer func() { _ = conn.Close() }()

	if err := db.EnsureInitialAdminUser(context.Background(), conn, cfg); err != nil {
		log.Fatalf("[fatal] initial admin user bootstrap failed: %v", err)
	}

	srv := handlers.NewServer(conn, cfg)
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srv.Router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("[server] BREXITRADE Go API listening on :%s", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[fatal] http server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("[server] shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
}
