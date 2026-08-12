package news

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (r Repository) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, q *http.Request) {
		n, _ := strconv.Atoi(q.URL.Query().Get("limit"))
		a, e := r.List(q.Context(), n, q.URL.Query().Get("tag"))
		if e != nil {
			http.Error(w, "database query failed", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(a)
	}
}
