package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env, Port, DatabaseURL, RedisURL, CORSOrigins, AdzunaID, AdzunaKey, GNewsKey, AuthSecret string
	RateLimit                                                                                int
	HTTPTimeout                                                                              time.Duration
	JobsSync, NewsSync, ContestSync                                                          time.Duration
}

func Load() (Config, error) {
	c := Config{Env: get("APP_ENV", "development"), Port: get("PORT", "8080"), DatabaseURL: os.Getenv("DATABASE_URL"), RedisURL: os.Getenv("REDIS_URL"), CORSOrigins: get("CORS_ORIGINS", "*"), AdzunaID: os.Getenv("ADZUNA_APP_ID"), AdzunaKey: os.Getenv("ADZUNA_APP_KEY"), GNewsKey: os.Getenv("GNEWS_API_KEY"), AuthSecret: os.Getenv("AUTH_SECRET"), RateLimit: Int("RATE_LIMIT_PER_MINUTE", 120), HTTPTimeout: dur("HTTP_TIMEOUT", 10*time.Second), JobsSync: dur("JOBS_SYNC_INTERVAL", time.Hour), NewsSync: dur("NEWS_SYNC_INTERVAL", time.Hour), ContestSync: dur("CONTEST_SYNC_INTERVAL", time.Hour)}
	if c.DatabaseURL == "" || c.RedisURL == "" {
		return c, fmt.Errorf("DATABASE_URL and REDIS_URL are required")
	}
	return c, nil
}
func get(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func dur(k string, d time.Duration) time.Duration {
	if v, e := time.ParseDuration(get(k, "")); e == nil && v > 0 {
		return v
	}
	return d
}
func Origins(s string) []string { return strings.Split(s, ",") }
func Int(k string, d int) int {
	v, e := strconv.Atoi(get(k, ""))
	if e == nil {
		return v
	}
	return d
}
