# Architecture

MySpace is a Go modular monolith. The API exposes contests, jobs and news modules; the worker processes Asynq tasks through Redis. PostgreSQL owns durable application data. Gemini/AI summarization was deliberately removed.
