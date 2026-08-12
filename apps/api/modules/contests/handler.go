package contests

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func write(w http.ResponseWriter, v any, e error) {
	w.Header().Set("Content-Type", "application/json")
	if e != nil {
		w.WriteHeader(502)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": "UPSTREAM_FAILURE", "message": "provider request failed"}})
		return
	}
	_ = json.NewEncoder(w).Encode(v)
}
func (s Service) Handler(w http.ResponseWriter, r *http.Request) {
	x, e := s.List(r.Context())
	write(w, x, e)
}
func (s Service) LeetCode(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		y, _ := strconv.Atoi(r.URL.Query().Get("year"))
		x, e := s.GetLeetCode(r.Context(), kind, chi.URLParam(r, "username"), y)
		write(w, x, e)
	}
}
func (s Service) GFG(w http.ResponseWriter, r *http.Request) {
	x, e := s.GetGFG(r.Context(), chi.URLParam(r, "handle"))
	write(w, x, e)
}
