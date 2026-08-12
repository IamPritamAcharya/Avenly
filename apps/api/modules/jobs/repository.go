package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Repository struct {
	DB    *pgxpool.Pool
	Cache *redis.Client
}

func (r Repository) Search(ctx context.Context, q, location string, tags []string, page, size int) (SearchResponse, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 15
	}
	q = strings.ToLower(strings.TrimSpace(q))
	location = strings.ToLower(strings.TrimSpace(location))
	for i := range tags {
		tags[i] = strings.ToLower(strings.TrimSpace(tags[i]))
	}
	key := fmt.Sprintf("jobs:search:%s:%s:%s:%d:%d", q, location, strings.Join(tags, ","), page, size)
	if r.Cache != nil {
		if b, e := r.Cache.Get(ctx, key).Bytes(); e == nil {
			var x SearchResponse
			if json.Unmarshal(b, &x) == nil {
				return x, nil
			}
		}
	}
	like := "%" + q + "%"
	rows, e := r.DB.Query(ctx, `select id,title,coalesce(company,''),coalesce(location,''),coalesce(description,''),coalesce(redirect_url,''),created_at,tags,fetched_at,count(*) over() from jobs where ($1='' or normalized_text ilike $2) and ($3='' or lower(location) like '%'||$3||'%') and (cardinality($4::text[])=0 or tags @> $4::text[]) order by (case when $1='' then 0 else 10*(length(lower(title))-length(replace(lower(title),$1,'')))/greatest(length($1),1)+5*(length(lower(coalesce(company,'')))-length(replace(lower(coalesce(company,'')),$1,'')))/greatest(length($1),1)+2*(length(normalized_text)-length(replace(normalized_text,$1,'')))/greatest(length($1),1) end) desc, fetched_at desc limit $5 offset $6`, q, like, location, tags, size, (page-1)*size)
	if e != nil {
		return SearchResponse{}, e
	}
	defer rows.Close()
	out := SearchResponse{Page: page, Size: size, Items: []Listing{}}
	for rows.Next() {
		var x Listing
		var total int
		if e = rows.Scan(&x.ID, &x.Title, &x.Company, &x.Location, &x.Description, &x.RedirectURL, &x.CreatedAt, &x.Tags, &x.FetchedAt, &total); e != nil {
			return out, e
		}
		out.Total = total
		out.Items = append(out.Items, x)
	}
	if e = rows.Err(); e == nil && r.Cache != nil {
		if b, x := json.Marshal(out); x == nil {
			_ = r.Cache.Set(ctx, key, b, 5*time.Minute).Err()
		}
	}
	return out, e
}
func (r Repository) InvalidateSearch(ctx context.Context) {
	if r.Cache == nil {
		return
	}
	var cursor uint64
	for {
		keys, next, e := r.Cache.Scan(ctx, cursor, "jobs:search:*", 100).Result()
		if e != nil {
			return
		}
		if len(keys) > 0 {
			_ = r.Cache.Del(ctx, keys...).Err()
		}
		cursor = next
		if cursor == 0 {
			return
		}
	}
}

func (r Repository) LoadCursor(ctx context.Context) (int, error) {
	var cursor int
	err := r.DB.QueryRow(ctx, `select cursor from sync_state where name='jobs'`).Scan(&cursor)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return cursor, nil
}
func (r Repository) SaveCursor(ctx context.Context, cursor int) error {
	_, err := r.DB.Exec(ctx, `insert into sync_state(name,cursor,last_run_at,status,updated_at) values('jobs',$1,$2,'success',now()) on conflict(name) do update set cursor=excluded.cursor,last_run_at=excluded.last_run_at,status=excluded.status,updated_at=now()`, cursor, time.Now().UTC())
	return err
}
func (r Repository) Purge(ctx context.Context, days int) error {
	_, err := r.DB.Exec(ctx, `delete from jobs where fetched_at < now() - ($1 * interval '1 day')`, days)
	return err
}
func (r Repository) Status(ctx context.Context) (map[string]any, error) {
	var cursor int
	var last *time.Time
	var status *string
	e := r.DB.QueryRow(ctx, `select cursor,last_run_at,status from sync_state where name='jobs'`).Scan(&cursor, &last, &status)
	if errors.Is(e, pgx.ErrNoRows) {
		return map[string]any{"cursor": 0, "status": "never"}, nil
	}
	if e != nil {
		return nil, e
	}
	return map[string]any{"cursor": cursor, "lastSyncAt": last, "status": status}, nil
}
