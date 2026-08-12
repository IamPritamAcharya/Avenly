package news

import (
	"context"
	"crypto/sha1"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/myspace/myspace-go/apps/api/modules/news/providers"
	"net/url"
	"strings"
	"time"
)

type SyncService struct {
	DB *pgxpool.Pool
	HN providers.HackerNews
}

func (s SyncService) Sync(ctx context.Context) (int, error) {
	items, e := s.HN.Fetch(ctx)
	if e != nil {
		return 0, e
	}
	n := 0
	seen := map[string]bool{}
	for _, x := range items {
		u := normalize(x.URL)
		if seen[u] {
			continue
		}
		seen[u] = true
		id := fmt.Sprintf("%x", sha1.Sum([]byte(u)))
		summary := x.Description
		if summary == "" {
			summary = x.Title
		}
		score := float64(x.Upvotes + x.Comments)
		_, e = s.DB.Exec(ctx, `insert into news_articles(id,title,summary,source,source_domain,url,published_at,score,tags) values($1::uuid,$2,$3,$4,$5,$6,$7,$8,$9) on conflict(url) do update set title=excluded.title,summary=excluded.summary,score=excluded.score,published_at=excluded.published_at`, uuid(id), x.Title, summary, x.Source, domain(x.URL), u, x.PublishedAt, score, tags(x.Title))
		if e != nil {
			return n, e
		}
		n++
	}
	return n, nil
}
func normalize(s string) string {
	u, e := url.Parse(s)
	if e != nil {
		return s
	}
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimSuffix(strings.ToLower(u.String()), "/")
}
func domain(s string) string { u, _ := url.Parse(s); return strings.TrimPrefix(u.Host, "www.") }
func uuid(h string) string {
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}
func tags(s string) []string {
	out := []string{"hackernews"}
	for _, x := range []string{"go", "java", "python", "flutter", "react", "ai", "security", "docker", "cloud"} {
		if strings.Contains(strings.ToLower(s), x) {
			out = append(out, x)
		}
	}
	return out
}

var _ = time.Now
