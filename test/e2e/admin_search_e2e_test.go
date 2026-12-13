//go:build e2e
// +build e2e

package e2e_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestE2E_Core_AdminJobSearch(t *testing.T) {
	client := &http.Client{Timeout: coreHTTPTimeout}
	waitForAppReady(t, client, coreAppReadyTimeout)
	ensureAdminJWT(t, client)

	uploadResp := uploadTestFiles(t, client, "Go dev. APIs, DBs.", "REST API project.")
	cvID, _ := uploadResp["cv_id"].(string)
	projectID, _ := uploadResp["project_id"].(string)
	require.NotEmpty(t, cvID)
	require.NotEmpty(t, projectID)

	evalResp := evaluateFiles(t, client, cvID, projectID)
	jobID, _ := evalResp["id"].(string)
	require.NotEmpty(t, jobID, "/evaluate did not return job id: %#v", evalResp)
	require.GreaterOrEqual(t, len(jobID), 12, "job id too short for the split search: %q", jobID)

	root := strings.TrimSuffix(baseURL, "/v1")
	search := func(q string) []string {
		t.Helper()
		req, err := http.NewRequest(http.MethodGet, root+"/admin/api/jobs?limit=100&search="+url.QueryEscape(q), nil)
		require.NoError(t, err)
		maybeBasicAuth(req)
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode, "search=%q", q)
		var body struct {
			Jobs []struct {
				ID string `json:"id"`
			} `json:"jobs"`
		}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		ids := make([]string, 0, len(body.Jobs))
		for _, j := range body.Jobs {
			ids = append(ids, j.ID)
		}
		return ids
	}

	require.Contains(t, search(jobID), jobID)
	require.Contains(t, search(jobID[len(jobID)-6:]+" "+jobID[:6]), jobID)
	require.Empty(t, search("_"))
}
