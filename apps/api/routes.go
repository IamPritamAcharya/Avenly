package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	apiMiddleware "github.com/avenly/avenly-go/apps/api/middleware"
	contestsmod "github.com/avenly/avenly-go/apps/api/modules/contests"
	jobs "github.com/avenly/avenly-go/apps/api/modules/jobs"
	news "github.com/avenly/avenly-go/apps/api/modules/news"
	"github.com/avenly/avenly-go/internal/config"
	"github.com/go-chi/chi/v5"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

func Routes(db *pgxpool.Pool, c config.Config) http.Handler {
	r := chi.NewRouter()
	redisOptions, _ := redis.ParseURL(c.RedisURL)
	queueOptions, _ := asynq.ParseRedisURI(c.RedisURL)
	queue := asynq.NewClient(queueOptions)
	cache := redis.NewClient(redisOptions)
	contestService := contestsmod.Service{DB: db, Cache: cache}
	log := slog.Default()
	r.Use(apiMiddleware.RequestID, apiMiddleware.Recovery(log), apiMiddleware.Logging(log), apiMiddleware.Security, apiMiddleware.CORS(config.Origins(c.CORSOrigins)), apiMiddleware.RateLimit(cache, c.RateLimit))
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	r.Get("/ready", func(w http.ResponseWriter, r *http.Request) {
		x, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if db.Ping(x) != nil {
			errJSON(w, 503, "NOT_READY", "database unavailable")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
	})
	r.Handle("/metrics", promhttp.Handler())
	r.Route("/api/v1", func(v chi.Router) {
		v.Get("/contests", contestService.Handler)
		// Provider aliases remain available during the modular-monolith cutover.
		v.Get("/codechef/contests", contestService.Handler)
		v.Get("/codeforces/contests", contestService.Handler)
		v.Get("/leetcode/contests", contestService.Handler)
		v.Get("/leetcode/submissions-recent/{username}", contestService.LeetCode("recent"))
		v.Get("/leetcode/problem-solved/{username}", contestService.LeetCode("solved"))
		v.Get("/leetcode/submissions-calender/{username}", contestService.LeetCode("calendar"))
		v.Get("/gfg/heatmap/{handle}", contestService.GFG)
		v.Get("/jobs/ping", func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"timestamp": time.Now().UTC(), "status": 200, "message": "Avenly jobs service is running"})
		})
		v.Get("/jobs/search", jobs.Repository{DB: db, Cache: cache}.Handler())
		v.With(apiMiddleware.Auth(c.AuthSecret)).Post("/jobs/sync", jobs.SyncHandler(queue))
		v.Get("/jobs/status", (jobs.Repository{DB: db}).StatusHandler())
		v.Get("/news", news.Repository{DB: db}.Handler())
		v.Get("/news/status", newsStatus(db))
	})
	return r
}
