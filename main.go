package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend/internal/application"
	"backend/internal/configuration"
	"backend/internal/repository/mysql"
	"backend/migrations"
)

func run() error {
	cfg := configuration.Load()
	if len(os.Args) > 1 {
		if len(os.Args) != 2 || os.Args[1] != "migrate" {
			return fmt.Errorf("usage: go run . [migrate]")
		}
		if err := migrations.Run(cfg.Database); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
		log.Print("database article and posts table are ready")
		return nil
	}
	db, err := mysql.Open(cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()
	server := &http.Server{Addr: cfg.HTTPAddress, Handler: application.NewHTTPHandler(db), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { log.Printf("listening on %s", server.Addr); done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
