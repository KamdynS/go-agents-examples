package llmrouter

import (
	"context"

	"github.com/KamdynS/go-agents/llm"
	"github.com/KamdynS/go-agents/llm/anthropic"
	"github.com/KamdynS/go-agents/llm/openai"
)

type Keys struct {
	OpenAI    string
	Anthropic string
}

// New returns a RouterClient with Anthropic Haiku as default if provided; otherwise OpenAI mini.
func New(keys Keys) (llm.Client, error) {
	var def llm.Client
	by := map[string]llm.Client{}

	if keys.Anthropic != "" {
		if c, err := anthropic.NewClient(anthropic.Config{APIKey: keys.Anthropic, Model: llm.ModelClaude35Haiku}); err == nil {
			def = c
			by[llm.ModelClaude35Haiku] = c
		}
		if c, err := anthropic.NewClient(anthropic.Config{APIKey: keys.Anthropic, Model: llm.ModelClaude35Sonnet}); err == nil {
			by[llm.ModelClaude35Sonnet] = c
		}
	}
	if keys.OpenAI != "" {
		if def == nil {
			if c, err := openai.NewClient(openai.Config{APIKey: keys.OpenAI, Model: llm.ModelGPT4oMini}); err == nil {
				def = c
			}
		}
		if c, err := openai.NewClient(openai.Config{APIKey: keys.OpenAI, Model: llm.ModelGPT4o}); err == nil {
			by[llm.ModelGPT4o] = c
		}
		if c, err := openai.NewClient(openai.Config{APIKey: keys.OpenAI, Model: llm.ModelGPT4oMini}); err == nil {
			by[llm.ModelGPT4oMini] = c
		}
	}
	if def == nil {
		return nil, ErrNoProviders
	}
	policy := llm.StaticPolicy{Default: def, ByModel: by}
	return llm.NewRouterClient(policy), nil
}

var ErrNoProviders = llm.NewLLMError(llm.Provider("router"), llm.ErrorTypeUnknown, "no LLM providers configured")

// EmbedViaOpenAI uses OpenAI embeddings API.
func EmbedViaOpenAI(ctx context.Context, openAIKey, text string) ([]float64, error) {
	c, err := openai.NewClient(openai.Config{APIKey: openAIKey})
	if err != nil {
		return nil, err
	}
	return c.Embed(ctx, text, "")
}
