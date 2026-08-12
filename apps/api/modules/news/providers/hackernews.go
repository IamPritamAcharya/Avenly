package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Article struct {
	Title, URL, Source, Description string
	PublishedAt                     time.Time
	Upvotes, Comments               int
}
type HackerNews struct {
	Client               *http.Client
	MinScore, TopStories int
}

func (h HackerNews) Fetch(ctx context.Context) ([]Article, error) {
	c := h.Client
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	n := h.TopStories
	if n == 0 {
		n = 100
	}
	q, e := http.NewRequestWithContext(ctx, "GET", "https://hacker-news.firebaseio.com/v0/topstories.json", nil)
	if e != nil {
		return nil, e
	}
	r, e := c.Do(q)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	var ids []int
	if e = json.NewDecoder(r.Body).Decode(&ids); e != nil {
		return nil, e
	}
	if len(ids) > n {
		ids = ids[:n]
	}
	out := []Article{}
	for _, id := range ids {
		q, _ = http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("https://hacker-news.firebaseio.com/v0/item/%d.json", id), nil)
		r, e = c.Do(q)
		if e != nil {
			continue
		}
		var x struct {
			Type, Title, URL   string
			Score, Descendants int
			Time               int64
		}
		e = json.NewDecoder(r.Body).Decode(&x)
		r.Body.Close()
		if e == nil && x.Type == "story" && x.URL != "" && x.Score >= h.MinScore {
			out = append(out, Article{x.Title, x.URL, "hackernews", "", time.Unix(x.Time, 0), x.Score, x.Descendants})
		}
	}
	return out, nil
}
