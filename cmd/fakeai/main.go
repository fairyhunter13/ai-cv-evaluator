// Command fakeai runs the fake AI provider used by the E2E suite.
package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/fairyhunter13/ai-cv-evaluator/internal/fakeai"
)

func main() {
	addr := os.Getenv("FAKEAI_ADDR")
	if addr == "" {
		addr = ":8089"
	}
	srv := &http.Server{Addr: addr, Handler: fakeai.New(), ReadHeaderTimeout: 10 * time.Second}
	slog.Info("fakeai listening", slog.String("addr", addr))
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("fakeai stopped", slog.Any("error", err))
		os.Exit(1)
	}
}
