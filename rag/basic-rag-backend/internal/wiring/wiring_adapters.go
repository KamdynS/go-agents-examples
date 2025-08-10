//go:build adapters_pgvector && adapters_redis

package wiring

import (
	"context"
	"fmt"
	"time"

	"github.com/KamdynS/go-agents/llm"
	"github.com/KamdynS/go-agents/llm/anthropic"
	"github.com/KamdynS/go-agents/llm/openai"
	"github.com/KamdynS/go-agents/memory"
	redisstore "github.com/KamdynS/go-agents/memory/redis"
	pgvectorstore "github.com/KamdynS/go-agents/memory/vector/pgvector"
	"github.com/jackc/pgx/v5"
	rds "github.com/redis/go-redis/v9"
)

func NewVectorStore(ctx context.Context, databaseURL, table string) (memory.VectorStore, error) {
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	return pgvectorstore.New(conn, table), nil
}

func NewConversationStore(redisAddr, prefix string, ttl time.Duration) memory.ConversationStore {
	client := rds.NewClient(&rds.Options{Addr: redisAddr})
	return redisstore.NewConversationStore(client, prefix, ttl)
}

func NewLLMRouter(openAIKey, anthropicKey string) (llm.Client, error) {
	var def llm.Client
	byModel := map[string]llm.Client{}

	if anthropicKey != "" {
		if c, err := anthropic.NewClient(anthropic.Config{APIKey: anthropicKey, Model: llm.ModelClaude35Haiku}); err == nil {
			def = c
			byModel[llm.ModelClaude35Haiku] = c
		}
		if c, err := anthropic.NewClient(anthropic.Config{APIKey: anthropicKey, Model: llm.ModelClaude35Sonnet}); err == nil {
			byModel[llm.ModelClaude35Sonnet] = c
		}
	}
	if openAIKey != "" {
		if def == nil {
			if c, err := openai.NewClient(openai.Config{APIKey: openAIKey, Model: llm.ModelGPT4oMini}); err == nil {
				def = c
			}
		}
		if c, err := openai.NewClient(openai.Config{APIKey: openAIKey, Model: llm.ModelGPT4o}); err == nil {
			byModel[llm.ModelGPT4o] = c
		}
		if c, err := openai.NewClient(openai.Config{APIKey: openAIKey, Model: llm.ModelGPT4oMini}); err == nil {
			byModel[llm.ModelGPT4oMini] = c
		}
	}
	if def == nil {
		return nil, fmt.Errorf("no LLM configured: set ANTHROPIC_API_KEY or OPENAI_API_KEY")
	}
	policy := llm.StaticPolicy{Default: def, ByModel: byModel}
	return llm.NewRouterClient(policy), nil
}

func Embed(ctx context.Context, openAIKey, text string) ([]float64, error) {
	c, err := openai.NewClient(openai.Config{APIKey: openAIKey})
	if err != nil {
		return nil, err
	}
	return c.Embed(ctx, text, "")
}
