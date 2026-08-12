package main

import (
	"context"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	contestsmod "github.com/myspace/myspace-go/apps/api/modules/contests"
	jobs "github.com/myspace/myspace-go/apps/api/modules/jobs"
	news "github.com/myspace/myspace-go/apps/api/modules/news"
	"github.com/myspace/myspace-go/internal/config"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	"net/http"
	"time"
)

func Routes(db *pgxpool.Pool, c config.Config) http.Handler {
	r := chi.NewRouter()
	redisOptions, _ := redis.ParseURL(c.RedisURL)
	queueOptions, _ := asynq.ParseRedisURI(c.RedisURL)
	queue := asynq.NewClient(queueOptions)
	contestService := contestsmod.Service{DB: db, Cache: redis.NewClient(redisOptions)}
	r.Use(recoverer, requestID, cors(config.Origins(c.CORSOrigins)))
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	r.Get("/ready", func(w http.ResponseWriter, r *http.Request) {
		x, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if db.Ping(x) != nil {
			errJSON(w, 503, "NOT_READY", "database unavailable")
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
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
		v.Get("/jobs/ping", func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(map[string]any{"timestamp": time.Now().UTC(), "status": 200, "message": "myspace jobs service is running"})
		})
		v.Get("/jobs/search", jobs.Repository{DB: db, Cache: redis.NewClient(redisOptions)}.Handler())
		v.Post("/jobs/sync", jobs.SyncHandler(queue))
		v.Get("/jobs/status", (jobs.Repository{DB: db}).StatusHandler())
		v.Get("/news", news.Repository{DB: db}.Handler())
		v.Get("/news/status", newsStatus(db))
	})
	return r
}
