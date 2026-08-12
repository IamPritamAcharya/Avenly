package main

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

func errJSON(w http.ResponseWriter, s int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(s)
	json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": msg}})
}
func recoverer(n http.Handler) http.Handler { return middleware.Recoverer(n) }
func requestID(n http.Handler) http.Handler { return middleware.RequestID(n) }
func cors(x []string) func(http.Handler) http.Handler {
	return func(n http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if len(x) > 0 {
				w.Header().Set("Access-Control-Allow-Origin", x[0])
			}
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID")
			if r.Method == "OPTIONS" {
				w.WriteHeader(204)
				return
			}
			n.ServeHTTP(w, r)
		})
	}
}
func contests(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode([]any{})
}
func newsStatus(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"status": "idle"})
	}
}
