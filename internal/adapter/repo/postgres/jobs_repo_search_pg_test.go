//go:build testcontainers
// +build testcontainers

package postgres_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/fairyhunter13/ai-cv-evaluator/internal/adapter/repo/postgres"
)

func pgDockerAvailable() bool {
	if os.Getenv("CI") == "true" || os.Getenv("GITHUB_ACTIONS") == "true" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	provider, err := tc.NewDockerProvider()
	if err != nil {
		return false
	}
	defer provider.Close()
	return provider.Health(ctx) == nil
}

func gooseUp(sql string) string {
	up := sql
	if i := strings.Index(up, "-- +goose Up"); i >= 0 {
		up = up[i+len("-- +goose Up"):]
	}
	if i := strings.Index(up, "-- +goose Down"); i >= 0 {
		up = up[:i]
	}
	up = strings.ReplaceAll(up, "-- +goose StatementBegin", "")
	return strings.ReplaceAll(up, "-- +goose StatementEnd", "")
}

func TestJobRepo_SearchRealPostgres(t *testing.T) {
	if !pgDockerAvailable() {
		t.Skip("Docker not available, skipping testcontainers test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	ctr, err := tc.GenericContainer(ctx, tc.GenericContainerRequest{
		ContainerRequest: tc.ContainerRequest{
			Image:        "postgres:16-alpine",
			ExposedPorts: []string{"5432/tcp"},
			Env:          map[string]string{"POSTGRES_PASSWORD": "test", "POSTGRES_DB": "app"},
			WaitingFor:   wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(2 * time.Minute),
		},
		Started: true,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = ctr.Terminate(context.Background()) })

	host, err := ctr.Host(ctx)
	require.NoError(t, err)
	port, err := ctr.MappedPort(ctx, "5432/tcp")
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, fmt.Sprintf("postgres://postgres:test@%s:%s/app?sslmode=disable", host, port.Port()))
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	files, err := filepath.Glob("../../../../deploy/migrations/*.sql")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	sort.Strings(files)
	for _, f := range files {
		b, err := os.ReadFile(f)
		require.NoError(t, err)
		_, err = pool.Exec(ctx, gooseUp(string(b)))
		require.NoError(t, err, f)
	}

	_, err = pool.Exec(ctx, `INSERT INTO uploads (id, type, text, filename, mime, size) VALUES
		('cv-a', 'cv', 'cv text', 'cv.txt', 'text/plain', 7),
		('proj-a', 'project', 'project text', 'p.txt', 'text/plain', 12)`)
	require.NoError(t, err)
	for _, id := range []string{"job_1x", "jobX1", "alpha-123"} {
		_, err = pool.Exec(ctx, `INSERT INTO jobs (id, status, cv_id, project_id) VALUES ($1, 'queued', 'cv-a', 'proj-a')`, id)
		require.NoError(t, err)
	}

	repo := postgres.NewJobRepo(pool)
	cases := []struct {
		search string
		want   string
	}{
		{"job_1", "job_1x"},
		{"alpha 123", "alpha-123"},
		{"123 alpha", "alpha-123"},
		{"_", "job_1x"},
	}
	for _, c := range cases {
		t.Run(c.search, func(t *testing.T) {
			jobs, err := repo.ListWithFilters(ctx, 0, 10, c.search, "")
			require.NoError(t, err)
			require.Len(t, jobs, 1)
			require.Equal(t, c.want, jobs[0].ID)
			n, err := repo.CountWithFilters(ctx, c.search, "")
			require.NoError(t, err)
			require.Equal(t, int64(1), n)
		})
	}
}
