# Database

PostgreSQL schema changes are versioned under `migrations/`. Run `task db:migrate` locally or let the Compose `migrate` service apply them. Jobs use `sync_state` for a durable rotating Adzuna profile cursor; `jobs` and `news_articles` use conflict-safe upserts.
