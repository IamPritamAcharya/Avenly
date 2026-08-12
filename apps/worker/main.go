package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	jobsmod "github.com/avenly/avenly-go/apps/api/modules/jobs"
	"github.com/avenly/avenly-go/apps/api/modules/jobs/providers"
	newsmod "github.com/avenly/avenly-go/apps/api/modules/news"
	newsproviders "github.com/avenly/avenly-go/apps/api/modules/news/providers"
	catalog "github.com/avenly/avenly-go/apps/worker/jobs"
	"github.com/avenly/avenly-go/internal/config"
	"github.com/avenly/avenly-go/internal/database"
	"github.com/hibiken/asynq"
)

func main() {
	c, e := config.Load()
	if e != nil {
		slog.Error("configuration", "error", e)
		os.Exit(1)
	}
	db, e := database.Open(context.Background(), c.DatabaseURL)
	if e != nil {
		slog.Error("database", "error", e)
		os.Exit(1)
	}
	o, e := asynq.ParseRedisURI(c.RedisURL)
	if e != nil {
		slog.Error("redis", "error", e)
		os.Exit(1)
	}
	defer db.Close()
	s := asynq.NewServer(o, asynq.Config{Concurrency: 5})
	m := asynq.NewServeMux()
	m.HandleFunc("sync:jobs", func(ctx context.Context, _ *asynq.Task) error {
		n, e := jobsmod.SyncService{DB: db, Provider: providers.Adzuna{AppID: c.AdzunaID, AppKey: c.AdzunaKey, Country: "in"}}.SyncNext(ctx, catalog.Profiles, 8)
		if e == nil {
			e = (jobsmod.Repository{DB: db}).Purge(ctx, 14)
		}
		slog.Info("jobs sync complete", "saved", n, "error", e)
		return e
	})
	m.HandleFunc("sync:news", func(ctx context.Context, _ *asynq.Task) error {
		n, e := newsmod.SyncService{DB: db, HN: newsproviders.HackerNews{MinScore: 50, TopStories: 100}}.Sync(ctx)
		slog.Info("news sync complete", "saved", n, "error", e)
		return e
	})
	m.HandleFunc("sync:contests", func(context.Context, *asynq.Task) error { slog.Info("contest sync requested"); return nil })
	go func() {
		if e := s.Run(m); e != nil {
			slog.Error("worker", "error", e)
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	s.Shutdown()
}
