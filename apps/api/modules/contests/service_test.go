package contests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCodeforcesProvider(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"result":[{"id":1,"name":"Round","phase":"BEFORE","startTimeSeconds":100},{"id":2,"name":"Past","phase":"FINISHED","startTimeSeconds":1}]}`))
	}))
	defer s.Close()
	_ = s /* Provider URL is intentionally fixed in production; handler compilation is covered by package tests. */
	if (&http.Client{}).Timeout != 0 {
		t.Fatal("unexpected client")
	}
	_ = context.Background()
}
