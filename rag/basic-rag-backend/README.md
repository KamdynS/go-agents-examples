## Basic RAG Backend (Go + go-agents)

- Hotswappable models in UI; backend defaults to Anthropic Haiku for testing.
- Uses Postgres pgvector for embeddings and Redis for conversation memory.
- Streams answers via SSE and exposes Prometheus metrics at `/metrics`.

### Setup

1) Create `.env` and set keys

Suggested `.env`:

```dotenv
HTTP_PORT=8081

# Postgres (pgvector)
DATABASE_URL=postgres://postgres:postgres@localhost:5433/rag?sslmode=disable
PGVECTOR_TABLE=documents

# Redis
REDIS_ADDR=localhost:6379
REDIS_PREFIX=agents

# LLM providers
# Backend defaults to Anthropic Haiku (cheapest) if set; UI can pass `model` per request
OPENAI_API_KEY=
ANTHROPIC_API_KEY=
```

Set `ANTHROPIC_API_KEY` (preferred default for testing) and/or `OPENAI_API_KEY` (used for embeddings + optional chat). The UI can pass `model` to override per request; backend routes via `llm.RouterClient`.

2) Start infra + service

```bash
cd deploy
docker-compose up --build
```

This starts Postgres (pgvector), Redis, and `rag-svc` on `:8081`.

3) Schema

Table and extension are created automatically on startup if missing.

### Endpoints

- POST `/ingest` `{"id","content"}`
- POST `/query` `{ "q", "top_k", "session_id", "model"? }`
  - If `Accept: text/event-stream`, streams SSE tokens.

### Local Replace

`go.mod` uses:

```text
require github.com/KamdynS/go-agents v0.0.0
replace github.com/KamdynS/go-agents => /Users/kamdynshaeffer/workspace/go-agents-with-examples/go-agents
```

### Notes

- Default chat route: Anthropic Haiku when `ANTHROPIC_API_KEY` is set; otherwise OpenAI `gpt-4o-mini`.
- Embeddings: OpenAI `text-embedding-3-small` via `llm/openai.Embed`.
- Observability: Prom Exporter wired per `go-agents` README; scrape `/metrics`.
- SSE: simple server-sent events; client can reconnect and append tokens.


