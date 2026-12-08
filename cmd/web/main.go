package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // Include timezone data for Windows servers without an IANA database.

	"github.com/joho/godotenv"
	"mksiaga/internal/config"
	"mksiaga/internal/database"
	"mksiaga/internal/router"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return fmt.Errorf("load Jakarta timezone: %w", err)
	}
	time.Local = jakarta
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	var db *sql.DB
	if cfg.Database.Enabled {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		db, err = database.Open(ctx, cfg.Database)
		cancel()
		if err != nil {
			return err
		}
		defer db.Close()
	}
	r, err := router.New(cfg, db, "web")
	if err != nil {
		return err
	}
	server := &http.Server{
		Addr: cfg.HTTPAddr, Handler: r,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cfg.HTTPAddr, err)
	}
	defer listener.Close()
	serverErrors := make(chan error, 1)
	go func() { serverErrors <- server.Serve(listener) }()
	writeStartupBanner(os.Stdout, listener.Addr().String())
	slog.Info("server running", "address", listener.Addr().String(), "database_enabled", cfg.Database.Enabled)
	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			server.Close()
			return err
		}
		return nil
	}
}
