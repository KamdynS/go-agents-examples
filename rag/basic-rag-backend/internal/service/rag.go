package service

import (
	"context"
	"fmt"

	"github.com/KamdynS/go-agents/llm"
	"github.com/KamdynS/go-agents/memory"
)

type RAG struct {
	Vector memory.VectorStore
	Embed  func(ctx context.Context, text string) ([]float64, error)
	LLM    llm.Client
}

func (s *RAG) Ingest(ctx context.Context, id, content string) error {
	vec, err := s.Embed(ctx, content)
	if err != nil {
		return err
	}
	return s.Vector.AddDocument(ctx, id, content, vec)
}

func (s *RAG) Query(ctx context.Context, q string, topK int, modelOverride string) (string, error) {
	if topK <= 0 {
		topK = 3
	}
	qvec, err := s.Embed(ctx, q)
	if err != nil {
		return "", err
	}
	docs, err := s.Vector.QuerySimilar(ctx, qvec, topK)
	if err != nil {
		return "", err
	}
	ctxBlock := ""
	for i, d := range docs {
		ctxBlock += fmt.Sprintf("[%d] %s\n", i+1, d.Content)
	}
	messages := []llm.Message{
		{Role: "system", Content: "You are a helpful assistant. Ground your answer strictly in the provided context, cite [#] indices."},
		{Role: "user", Content: fmt.Sprintf("Question: %s\n\nContext:\n%s", q, ctxBlock)},
	}
	req := &llm.ChatRequest{Messages: messages}
	if modelOverride != "" {
		req.Model = modelOverride
	}
	resp, err := s.LLM.Chat(ctx, req)
	if err != nil {
		return "", err
	}
	return resp.Content, nil
}

// QueryStream performs retrieval and streams the final answer tokens.
func (s *RAG) QueryStream(ctx context.Context, q string, topK int, modelOverride string, out chan<- *llm.Response) error {
	if topK <= 0 {
		topK = 3
	}
	qvec, err := s.Embed(ctx, q)
	if err != nil {
		return err
	}
	docs, err := s.Vector.QuerySimilar(ctx, qvec, topK)
	if err != nil {
		return err
	}
	ctxBlock := ""
	for i, d := range docs {
		ctxBlock += fmt.Sprintf("[%d] %s\n", i+1, d.Content)
	}
	messages := []llm.Message{
		{Role: "system", Content: "You are a helpful assistant. Ground your answer strictly in the provided context, cite [#] indices."},
		{Role: "user", Content: fmt.Sprintf("Question: %s\n\nContext:\n%s", q, ctxBlock)},
	}
	req := &llm.ChatRequest{Messages: messages}
	if modelOverride != "" {
		req.Model = modelOverride
	}
	return s.LLM.Stream(ctx, req, out)
}
