package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	ctx, c := context.WithTimeout(ctx, 10*time.Second)
	defer c()
	return pgxpool.New(ctx, url)
}
