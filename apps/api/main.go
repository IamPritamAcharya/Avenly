package main

import (
	"context"
	"github.com/myspace/myspace-go/internal/config"
	"github.com/myspace/myspace-go/internal/database"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	c, e := config.Load()
	if e != nil {
		slog.Error("configuration", "error", e)
		os.Exit(1)
	}
	ctx := context.Background()
	db, e := database.Open(ctx, c.DatabaseURL)
	if e != nil {
		slog.Error("database", "error", e)
		os.Exit(1)
	}
	defer db.Close()
	s := &http.Server{Addr: ":" + c.Port, Handler: Routes(db, c), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		slog.Info("api started", "port", c.Port)
		if e := s.ListenAndServe(); e != http.ErrServerClosed {
			slog.Error("server", "error", e)
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = s.Shutdown(ctx)
}
