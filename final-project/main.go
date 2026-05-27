package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Load config
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yaml"
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	slog.Info("config loaded",
		"listen_addr", cfg.ListenAddr,
		"rules", len(cfg.Rules),
		"default_policy", cfg.DefaultPolicy,
	)

	// Create proxy
	proxy, err := NewProxy(cfg)
	if err != nil {
		slog.Error("failed to create proxy", "error", err)
		os.Exit(1)
	}

	// Health check server (separate port)
	healthMux := http.NewServeMux()
	healthMux.HandleFunc("/health", proxy.HealthHandler)
	healthServer := &http.Server{
		Addr:    cfg.HealthAddr,
		Handler: healthMux,
	}

	// Proxy server
	proxyServer := &http.Server{
		Addr:         cfg.ListenAddr,
		Handler:      proxy,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start servers
	go func() {
		slog.Info("health server starting", "addr", cfg.HealthAddr)
		if err := healthServer.ListenAndServe(); err != http.ErrServerClosed {
			slog.Error("health server error", "error", err)
		}
	}()

	go func() {
		slog.Info("proxy server starting", "addr", cfg.ListenAddr)
		if err := proxyServer.ListenAndServe(); err != http.ErrServerClosed {
			slog.Error("proxy server error", "error", err)
		}
	}()

	// Graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	<-ctx.Done()
	slog.Info("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	proxyServer.Shutdown(shutdownCtx)
	healthServer.Shutdown(shutdownCtx)

	fmt.Println("shutdown complete")
}
