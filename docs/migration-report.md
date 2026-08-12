# Migration report

## Discovered services
`Backend` supplied contests, CodeChef, Codeforces, LeetCode and GFG profile endpoints. `jobs-service` synchronized Adzuna listings to Firestore and searched them. `news-service` fetched GNews, Hacker News, Reddit and RSS, deduplicated/ranked articles, summarized with Gemini, and stored results in Firestore. Flutter consumed contests/jobs HTTP APIs and read news from Firestore.

## Target mapping
All backend ownership is consolidated under `apps/api/modules/{contests,jobs,news}` with shared PostgreSQL migrations and Redis/Asynq worker support. Mobile is copied to `mobile/`; its Firestore news integration must be switched to `/api/v1/news` as the news module is completed.

## Intentional removals
Gemini integration, prompts, keys and AI summarization are removed. News summaries are now bounded cleaned provider descriptions.

## Behaviour and data
Firestore collections become `jobs`, `news_articles`, `contests`, and `sync_state`. PostgreSQL constraints make retries idempotent. Legacy unversioned routes are replaced by `/api/v1`; compatibility routes are documented in `docs/api.md`.

## Environment, worker, deployment
Required: `DATABASE_URL`, `REDIS_URL`; optional provider credentials are listed in `.env.example`. Worker jobs are news, jobs and contest sync; Docker deploys the API and uses portable PostgreSQL/Redis URLs. Free-tier services can sleep and are not HA; take `pg_dump` backups before releases.

## Remaining limitation
The provider clients, full job/news repository operations, worker executable, GFG/LeetCode profile compatibility and Flutter HTTP conversion are scaffolded but need completion before a production cutover.
