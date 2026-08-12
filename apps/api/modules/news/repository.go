package news

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ DB *pgxpool.Pool }

func (r Repository) List(ctx context.Context, limit int, tag string) ([]Article, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	rows, e := r.DB.Query(ctx, `select id::text,title,summary,source,coalesce(source_domain,''),url,coalesce(image_url,''),published_at,score,tags from news_articles where ($2='' or $2=any(tags)) order by score desc limit $1`, limit, tag)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	x := []Article{}
	for rows.Next() {
		var a Article
		if e = rows.Scan(&a.ID, &a.Title, &a.Summary, &a.Source, &a.SourceDomain, &a.URL, &a.ImageURL, &a.PublishedAt, &a.Score, &a.Tags); e != nil {
			return nil, e
		}
		x = append(x, a)
	}
	return x, rows.Err()
}
