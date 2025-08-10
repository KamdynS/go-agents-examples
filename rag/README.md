## RAG (Backend + Web) — One-command Docker setup

- Backend: Go microservice using `go-agents` with pgvector + Redis.
- Web: Vite React app with SSE chat and model override.

### Prerequisites
- Docker and Docker Compose
- API keys (optional but recommended):
  - `ANTHROPIC_API_KEY` (preferred default for chat; Haiku model)
  - `OPENAI_API_KEY` (used for embeddings and optional chat)

### Run everything
```bash
cd go-agents-example-repos/rag/deploy
OPENAI_API_KEY=... ANTHROPIC_API_KEY=... ./run.sh
```

This starts:
- Postgres (pgvector) on 5433 (host)
- Redis on 6379 (host)
- Backend on 8081
- Web on 5173

### Environment (backend)
Defaults are supplied via Docker Compose. Override by exporting env before `run.sh`.
- `HTTP_PORT` (8081)
- `DATABASE_URL` (internal; set via compose to Postgres service)
- `PGVECTOR_TABLE` (documents)
- `REDIS_ADDR` (internal; set via compose)
- `REDIS_PREFIX` (agents)
- `OPENAI_API_KEY` / `ANTHROPIC_API_KEY`

### API Endpoints
- POST `/ingest` `{ "id", "content" }`
- POST `/query` `{ "q", "top_k", "session_id", "model"? }`
  - If `Accept: text/event-stream`, streams SSE tokens

Example:
```bash
curl -X POST :8081/ingest -H 'content-type: application/json' \
  -d '{"id":"doc-1","content":"Go has goroutines and channels for concurrency."}'

curl -N -X POST :8081/query -H 'content-type: application/json' -H 'Accept: text/event-stream' \
  -d '{"q":"Why is Go good for services?","top_k":3,"session_id":"s1","model":"claude-3-5-haiku"}'
```

### Frontend
- Visit `http://localhost:5173`
- Use the “Ingest Doc” button to add a document.
- Ask a question. Toggle “Stream” to use SSE.
- Provide `model` to hot-swap (e.g., `claude-3-5-haiku`, `gpt-4o-mini`).

### Notes
- Backend defaults to Anthropic Haiku for testing when `ANTHROPIC_API_KEY` is set; otherwise uses OpenAI mini.
- Embeddings use OpenAI `text-embedding-3-small`.
- Metrics exposed at `/metrics` (scrapeable by Prometheus).


