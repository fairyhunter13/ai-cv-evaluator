package fakeai_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fairyhunter13/ai-cv-evaluator/internal/fakeai"
)

func post(t *testing.T, h http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return rec
}

func TestChatReturnsAcceptedEvaluation(t *testing.T) {
	h := fakeai.New()
	rec := post(t, h, "/v1/chat/completions", `{"model":"m1","stream":true}`)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var out struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Equal(t, "m1", out.Model)
	require.Len(t, out.Choices, 1)

	var ev struct {
		CV      float64 `json:"cv_match_rate"`
		Project float64 `json:"project_score"`
	}
	require.NoError(t, json.Unmarshal([]byte(out.Choices[0].Message.Content), &ev))
	require.True(t, ev.CV >= 0 && ev.CV <= 1)
	require.True(t, ev.Project >= 1 && ev.Project <= 10)
}

func TestEmbeddingsAreFixedAndSized(t *testing.T) {
	h := fakeai.New()
	var vecs [2][]float64
	for i := range vecs {
		rec := post(t, h, "/v1/embeddings", `{"model":"x","input":["same text"]}`)
		var out struct {
			Data []struct {
				Embedding []float64 `json:"embedding"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		require.Len(t, out.Data, 1)
		vecs[i] = out.Data[0].Embedding
	}
	require.Len(t, vecs[0], fakeai.EmbeddingDim)
	require.Equal(t, vecs[0], vecs[1])
}

func TestModelsListKnownGroqAndFreeOpenRouter(t *testing.T) {
	h := fakeai.New()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/models", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), "llama-3.1-8b-instant")
	require.Contains(t, rec.Body.String(), "fake/free-model:free")
}

func TestUnknownPathIs404(t *testing.T) {
	rec := httptest.NewRecorder()
	fakeai.New().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))
	require.Equal(t, http.StatusNotFound, rec.Code)
}
