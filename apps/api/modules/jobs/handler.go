package jobs

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/hibiken/asynq"
)

func (r Repository) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, q *http.Request) {
		p, _ := strconv.Atoi(q.URL.Query().Get("page"))
		s, _ := strconv.Atoi(q.URL.Query().Get("size"))
		v, e := r.Search(q.Context(), q.URL.Query().Get("q"), q.URL.Query().Get("location"), q.URL.Query()["tag"], p, s)
		if e != nil {
			http.Error(w, "database query failed", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
}

func SyncHandler(client *asynq.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		_, e := client.Enqueue(asynq.NewTask("sync:jobs", nil), asynq.MaxRetry(3), asynq.Timeout(2*60*time.Minute))
		if e != nil {
			http.Error(w, "queue unavailable", 503)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "job sync enqueued"})
	}
}
func (r Repository) StatusHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, q *http.Request) {
		v, e := r.Status(q.Context())
		if e != nil {
			w.WriteHeader(500)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": "INTERNAL", "message": "status unavailable"}})
			return
		}
		_ = json.NewEncoder(w).Encode(v)
	}
}
