//go:build adapters_pgvector && adapters_redis

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/KamdynS/go-agents/observability"
	promexp "github.com/KamdynS/go-agents/observability/prom"

	exconfig "github.com/KamdynS/go-agents-example-repos/rag/basic-rag-backend/internal/config"
	"github.com/KamdynS/go-agents-example-repos/rag/basic-rag-backend/internal/httpapi"
	"github.com/KamdynS/go-agents-example-repos/rag/basic-rag-backend/internal/llmrouter"
	"github.com/KamdynS/go-agents-example-repos/rag/basic-rag-backend/internal/service"
	exstore "github.com/KamdynS/go-agents-example-repos/rag/basic-rag-backend/internal/store"
)

func newHTTPServer(handler http.Handler, port int) *http.Server {
	return &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: handler}
}

// simple RAG service implementing ingest/query endpoints using package components
func main() {
	cfg := exconfig.Load()
	ctx := context.Background()

	// Observability: Prom exporter at /metrics
	exp := promexp.New()
	observability.SetMetrics(exp)

	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required (Postgres with pgvector)")
	}
	// Stores
	pg := exstore.MustConnect(ctx, cfg.DatabaseURL)
	if err := exstore.EnsureSchema(ctx, pg, cfg.VectorTable); err != nil {
		log.Fatal(err)
	}
	vector := exstore.NewVector(pg, cfg.VectorTable)
	rdb := exstore.NewRedisClient(cfg.RedisAddr)
	conv := exstore.NewConversationStore(rdb, cfg.RedisPrefix, 24*time.Hour)

	// LLM and embeddings
	router, err := llmrouter.New(llmrouter.Keys{OpenAI: cfg.OpenAIKey, Anthropic: cfg.AnthropicKey})
	if err != nil {
		log.Fatal(err)
	}
	embed := func(ctx context.Context, text string) ([]float64, error) {
		return llmrouter.EmbedViaOpenAI(ctx, cfg.OpenAIKey, text)
	}

	// Service
	rag := &service.RAG{Vector: vector, Embed: embed, LLM: router}

	// HTTP API
	api := httpapi.New(rag, conv)
	mux := api.Routes()
	mux.Handle("/metrics", promexp.Handler(exp))

	srv := newHTTPServer(logRequest(mux), cfg.Port)
	log.Printf("rag-svc listening on :%d", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
