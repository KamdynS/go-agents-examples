package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/KamdynS/go-agents/llm"
	"github.com/KamdynS/go-agents/memory"
)

type RAGService interface {
	Ingest(ctx context.Context, id, content string) error
	Query(ctx context.Context, q string, topK int, modelOverride string) (string, error)
	QueryStream(ctx context.Context, q string, topK int, modelOverride string, out chan<- *llm.Response) error
}

type API struct {
	rag  RAGService
	conv memory.ConversationStore
}

func New(rag RAGService, conv memory.ConversationStore) *API {
	return &API{rag: rag, conv: conv}
}

func (a *API) Routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/ingest", a.handleIngest)
	mux.HandleFunc("/query", a.handleQuery)

	return mux
}

func (a *API) handleIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	type reqBody struct{ ID, Content string }
	var body reqBody
	if err := decodeJSON(r, &body); err != nil || body.ID == "" || body.Content == "" {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if err := a.rag.Ingest(r.Context(), body.ID, body.Content); err != nil {
		http.Error(w, fmt.Sprintf("ingest error: %v", err), http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ingested"))
}

func (a *API) handleQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	type reqBody struct {
		Q         string `json:"q"`
		TopK      int    `json:"top_k"`
		SessionID string `json:"session_id"`
		Model     string `json:"model"`
	}
	var body reqBody
	if err := decodeJSON(r, &body); err != nil || body.Q == "" {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	if body.SessionID != "" {
		_ = a.conv.AppendMessage(r.Context(), body.SessionID, "user", body.Q)
	}

	// SSE
	if strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "stream unsupported", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		ch := make(chan *llm.Response, 8)
		go func() { _ = a.rag.QueryStream(r.Context(), body.Q, body.TopK, body.Model, ch) }()
		var buf strings.Builder
		for resp := range ch {
			_, _ = fmt.Fprintf(w, "data: %s\n\n", strings.ReplaceAll(resp.Content, "\n", "\\n"))
			flusher.Flush()
			buf.WriteString(resp.Content)
		}
		if body.SessionID != "" {
			_ = a.conv.AppendMessage(r.Context(), body.SessionID, "assistant", buf.String())
		}
		return
	}

	// Non-stream
	ans, err := a.rag.Query(r.Context(), body.Q, body.TopK, body.Model)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if body.SessionID != "" {
		_ = a.conv.AppendMessage(r.Context(), body.SessionID, "assistant", ans)
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(fmt.Sprintf(`{"answer":%q}`, ans)))
}

// helpers
func decodeJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}
