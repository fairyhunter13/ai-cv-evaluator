// Package fakeai is a fake OpenAI-compatible provider used by the E2E suite.
//
// One server stands in for OpenRouter, Groq and OpenAI embeddings. Point
// OPENROUTER_BASE_URL, GROQ_BASE_URL and OPENAI_BASE_URL at it and the app
// runs its whole evaluation path with no live provider call and no cost.
package fakeai

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"log/slog"
	"math"
	"math/rand/v2"
	"net/http"
	"sync/atomic"
)

// EmbeddingDim matches the Qdrant collections created in internal/app/qdrant.go.
const EmbeddingDim = 1536

// EvaluationJSON is the chat answer. It passes the handler's JSON cleaner and
// score checks (cv_match_rate in 0..1, project_score in 1..10).
const EvaluationJSON = `{"cv_match_rate":0.82,"cv_feedback":"The CV shows solid Go and API experience that fits the role.","project_score":7.5,"project_feedback":"The project delivers a working REST API with clear structure.","overall_summary":"Strong candidate. Recommend a technical interview."}`

// Handler serves /models, /chat/completions and /embeddings.
type Handler struct {
	chat, embed, models atomic.Int64
}

// New returns a ready handler.
func New() *Handler { return &Handler{} }

// Counts reports how many calls each endpoint has served.
func (h *Handler) Counts() (chat, embed, models int64) {
	return h.chat.Load(), h.embed.Load(), h.models.Load()
}

// ServeHTTP routes by path suffix so any base URL prefix (/v1, /openai/v1) works.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case hasSuffix(p, "/chat/completions") && r.Method == http.MethodPost:
		h.chat.Add(1)
		h.serveChat(w, r)
	case hasSuffix(p, "/embeddings") && r.Method == http.MethodPost:
		h.embed.Add(1)
		h.serveEmbeddings(w, r)
	case hasSuffix(p, "/models") && r.Method == http.MethodGet:
		h.models.Add(1)
		h.serveModels(w)
	case p == "/healthz":
		writeJSON(w, map[string]string{"status": "ok"})
	default:
		http.NotFound(w, r)
	}
	slog.Info("fakeai request", slog.String("method", r.Method), slog.String("path", p))
}

func hasSuffix(s, suf string) bool {
	return len(s) >= len(suf) && s[len(s)-len(suf):] == suf
}

func (h *Handler) serveChat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model string `json:"model"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	writeJSON(w, map[string]any{
		"id":      "chatcmpl-fake",
		"object":  "chat.completion",
		"model":   req.Model,
		"choices": []any{map[string]any{"index": 0, "finish_reason": "stop", "message": map[string]string{"role": "assistant", "content": EvaluationJSON}}},
		"usage":   map[string]int{"prompt_tokens": 100, "completion_tokens": 60, "total_tokens": 160},
	})
}

func (h *Handler) serveEmbeddings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model string `json:"model"`
		Input any    `json:"input"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	var inputs []string
	switch v := req.Input.(type) {
	case string:
		inputs = []string{v}
	case []any:
		for _, s := range v {
			str, _ := s.(string)
			inputs = append(inputs, str)
		}
	}
	data := make([]any, len(inputs))
	for i, s := range inputs {
		data[i] = map[string]any{"object": "embedding", "index": i, "embedding": Vector(s)}
	}
	writeJSON(w, map[string]any{
		"object": "list",
		"model":  req.Model,
		"data":   data,
		"usage":  map[string]int{"prompt_tokens": len(inputs), "total_tokens": len(inputs)},
	})
}

// serveModels lists the Groq model IDs the client keeps plus one free
// OpenRouter model, so a single /models answer serves both providers.
func (h *Handler) serveModels(w http.ResponseWriter) {
	free := map[string]string{"prompt": "0", "completion": "0", "request": "0", "image": "0"}
	ids := []string{"llama-3.1-8b-instant", "llama-3.3-70b-versatile", "fake/free-model:free"}
	data := make([]any, len(ids))
	for i, id := range ids {
		data[i] = map[string]any{"id": id, "object": "model", "name": id, "pricing": free, "context_length": 32768}
	}
	writeJSON(w, map[string]any{"object": "list", "data": data})
}

// Vector returns a fixed unit vector for a text. The same text always maps to
// the same vector, so Qdrant search is repeatable.
func Vector(text string) []float32 {
	sum := sha256.Sum256([]byte(text))
	rng := rand.New(rand.NewPCG(binary.BigEndian.Uint64(sum[:8]), binary.BigEndian.Uint64(sum[8:16]))) //nolint:gosec // not security use
	v := make([]float32, EmbeddingDim)
	var norm float64
	for i := range v {
		x := rng.Float64()*2 - 1
		v[i] = float32(x)
		norm += x * x
	}
	norm = math.Sqrt(norm)
	for i := range v {
		v[i] = float32(float64(v[i]) / norm)
	}
	return v
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
