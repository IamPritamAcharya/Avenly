package jobs

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/myspace/myspace-go/apps/api/modules/jobs/providers"
	"strings"
	"time"
)

type SyncService struct {
	DB       *pgxpool.Pool
	Provider providers.Adzuna
}

func (s SyncService) Sync(ctx context.Context, queries []string) (int, error) {
	n := 0
	for _, q := range queries {
		items, e := s.Provider.Search(ctx, q)
		if e != nil {
			return n, e
		}
		for _, x := range items {
			_, e = s.DB.Exec(ctx, `insert into jobs(id,title,company,location,description,redirect_url,source,search_profile,searched_what,searched_where,fetched_at,normalized_text,tags) values($1,$2,$3,$4,$5,$6,'adzuna',$7,$7,'in',$8,$9,$10) on conflict(id) do update set title=excluded.title,company=excluded.company,location=excluded.location,description=excluded.description,redirect_url=excluded.redirect_url,fetched_at=excluded.fetched_at,normalized_text=excluded.normalized_text,tags=excluded.tags`, x.ID, x.Title, x.Company.DisplayName, x.Location.DisplayName, x.Description, x.RedirectURL, q, time.Now().UTC(), strings.ToLower(strings.Join([]string{x.Title, x.Company.DisplayName, x.Location.DisplayName, x.Description}, " ")), tags(x.Title+" "+x.Description))
			if e != nil {
				return n, e
			}
			n++
		}
	}
	Repository{DB: s.DB}.InvalidateSearch(ctx)
	return n, nil
}

func (s SyncService) SyncNext(ctx context.Context, profiles []string, batch int) (int, error) {
	r := Repository{DB: s.DB}
	cursor, e := r.LoadCursor(ctx)
	if e != nil {
		return 0, e
	}
	if batch < 1 {
		batch = 8
	}
	q := make([]string, 0, batch)
	for i := 0; i < batch; i++ {
		q = append(q, profiles[(cursor+i)%len(profiles)])
	}
	n, e := s.Sync(ctx, q)
	if e != nil {
		return n, e
	}
	return n, r.SaveCursor(ctx, (cursor+batch)%len(profiles))
}
func tags(v string) []string {
	v = strings.ToLower(v)
	out := []string{}
	for _, x := range []string{"internship", "intern", "fresher", "entry-level", "graduate-trainee", "remote", "work from home", "flutter", "react", "java", "python", "data-analyst", "machine-learning", "qa", "ui-ux", "android", "devops", "security", "sales", "marketing", "content-writer", "business-analyst", "support", "campus"} {
		if strings.Contains(v, x) {
			out = append(out, strings.ReplaceAll(x, " ", "-"))
		}
	}
	return out
}

var _ = pgx.ErrNoRows
