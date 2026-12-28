// Package inferenceapi checks a running FiftyOne inference service over HTTP,
// for the Helm and Docker Compose integration tests.
package inferenceapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Development builds of the v2.28 images. Replace them with the v2.28.0
// release tags once the release publishes them.
const (
	Registry          = "us-central1-docker.pkg.dev/computer-vision-team/dev-docker"
	InferenceTag      = "v2.28.0.dev11_98af9a1748e8"
	LabelerTag        = "v2.28.0.dev11_9055aa61c38a"
	ModelServerTag    = "v2.28.0.dev19"
	InferenceRepo     = Registry + "/inference"
	LabelerRepo       = Registry + "/agentic-labeler-cpu"
	ModelServerRepo   = Registry + "/model-server"
	InferenceImage    = InferenceRepo + ":" + InferenceTag
	LabelerImage      = LabelerRepo + ":" + LabelerTag
	ModelServerImage  = ModelServerRepo + ":" + ModelServerTag
	SharedToken       = "integration-0123456789abcdef0123456789abcdef"
	ModelServerToken  = "integration-model-server-token"
	EmbeddingModel    = "siglip-base-patch16-224-torch"
	unlicensedOrgID   = "integration-unlicensed-org"
	catalogWait       = 5 * time.Minute
	catalogRetryDelay = 10 * time.Second
	requestTimeout    = 2 * time.Minute
)

var organizationID = regexp.MustCompile(`"organizationId"\s*:\s*"([^"]+)"`)

// LicenseOrgID reads the org id from a FiftyOne Enterprise license file: the
// license JSON and its signature, each base64 on its own line. The inference
// service admits a call only for the org of a mounted license.
func LicenseOrgID(t *testing.T, path string) string {
	t.Helper()

	encoded, err := os.ReadFile(path)
	require.NoError(t, err)
	for _, line := range strings.Fields(string(encoded)) {
		decoded, err := base64.StdEncoding.DecodeString(line)
		if err != nil {
			continue
		}
		if match := organizationID.FindSubmatch(decoded); match != nil {
			return string(match[1])
		}
	}
	require.FailNow(t, "the license has no organizationId", path)
	return ""
}

// Endpoint is where the checks reach a service. Reconnect, when set, opens a
// new connection, such as a new port-forward, and returns its base URL. The
// polling checks call it after a call fails to connect, since a port-forward
// stops listening once its stream to the pod breaks.
type Endpoint struct {
	URL       string
	Reconnect func() string
}

type response struct {
	status int
	body   string
}

func call(t *testing.T, method string, url string, headers map[string]string, body any) response {
	t.Helper()

	answer, err := try(t, method, url, headers, body)
	require.NoError(t, err, "%s %s", method, url)
	return answer
}

// poll calls path on the endpoint once. After a failed call, it reconnects
// the endpoint, so the next poll uses the new connection.
func (e *Endpoint) poll(t *testing.T, method string, path string, headers map[string]string, body any) (response, error) {
	t.Helper()

	answer, err := try(t, method, e.URL+path, headers, body)
	if err != nil && e.Reconnect != nil {
		t.Logf("%s %s failed, so reconnecting: %v", method, e.URL+path, err)
		e.URL = strings.TrimSuffix(e.Reconnect(), "/")
	}
	return answer, err
}

func try(t *testing.T, method string, url string, headers map[string]string, body any) (response, error) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(payload)
	}
	request, err := http.NewRequest(method, url, reader)
	require.NoError(t, err)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}

	client := &http.Client{Timeout: requestTimeout}
	result, err := client.Do(request)
	if err != nil {
		return response{}, err
	}
	defer result.Body.Close()
	content, err := io.ReadAll(result.Body)
	if err != nil {
		return response{}, err
	}
	return response{status: result.StatusCode, body: string(content)}, nil
}

func caller(token string, tenant string) map[string]string {
	headers := map[string]string{}
	if token != "" {
		headers["Authorization"] = "Bearer " + token
	}
	if tenant != "" {
		headers["x-voxel-tenant-id"] = tenant
		headers["x-voxel-principal-id"] = "integration-test"
	}
	return headers
}

type model struct {
	ID          string   `json:"id"`
	Backend     string   `json:"backend"`
	Tasks       []string `json:"tasks"`
	Available   bool     `json:"available"`
	SupportsTxt bool     `json:"supportsText"`
}

// CheckService checks an inference service at an endpoint, such as
// http://127.0.0.1:8080: its probes, the shared token, the license of each
// org, and an embedding the model servers compute.
func CheckService(t *testing.T, endpoint *Endpoint, orgID string) {
	t.Helper()
	endpoint.URL = strings.TrimSuffix(endpoint.URL, "/")
	baseURL := endpoint.URL
	listModels := baseURL + "/models/list"

	probe := call(t, http.MethodGet, baseURL+"/healthz", nil, nil)
	require.Equal(t, http.StatusOK, probe.status, "/healthz: %s", probe.body)
	probe = call(t, http.MethodGet, baseURL+"/readyz", nil, nil)
	require.Equal(t, http.StatusOK, probe.status, "/readyz: %s", probe.body)

	// Every caller sends the shared token, then names its org
	refused := map[string]struct {
		headers map[string]string
		status  int
	}{
		"no token":       {caller("", orgID), http.StatusUnauthorized},
		"wrong token":    {caller(SharedToken+"x", orgID), http.StatusUnauthorized},
		"no org":         {caller(SharedToken, ""), http.StatusUnauthorized},
		"unlicensed org": {caller(SharedToken, unlicensedOrgID), http.StatusForbidden},
	}
	for name, refusal := range refused {
		answer := call(t, http.MethodPost, listModels, refusal.headers, map[string]any{})
		require.Equal(t, refusal.status, answer.status, "%s: %s", name, answer.body)
	}

	// The catalog comes from the model servers' GET /models, so the embedding
	// model appears once the service has reached a box
	var listed []model
	var found *model
	var lastErr error
	deadline := time.Now().Add(catalogWait)
	for {
		answer, err := endpoint.poll(t, http.MethodPost, "/models/list", caller(SharedToken, orgID), map[string]any{"task": "embedding"})
		lastErr = err
		if err == nil {
			require.Equal(t, http.StatusOK, answer.status, "/models/list: %s", answer.body)
			var page struct {
				Models []model `json:"models"`
			}
			require.NoError(t, json.Unmarshal([]byte(answer.body), &page), answer.body)
			listed = page.Models
			for i := range listed {
				if listed[i].ID == EmbeddingModel && listed[i].Available {
					found = &listed[i]
				}
			}
		}
		if found != nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(catalogRetryDelay)
	}
	require.NoError(t, lastErr, "POST %s/models/list", endpoint.URL)
	require.NotNil(t, found, "%s is not available in the catalog: %s", EmbeddingModel, describe(listed))
	require.Equal(t, "model-server", found.Backend)
	require.Contains(t, found.Tasks, "embedding")
	require.True(t, found.SupportsTxt, "%s does not embed text", EmbeddingModel)

	// A call the inference service routes to a model server and back
	answer := call(t, http.MethodPost, endpoint.URL+"/embed/text", caller(SharedToken, orgID), map[string]any{
		"modelId": EmbeddingModel,
		"texts":   []string{"a photo of a cat"},
	})
	require.Equal(t, http.StatusOK, answer.status, "/embed/text: %s", answer.body)
	var embedded struct {
		ModelID    string `json:"modelId"`
		Dimensions int    `json:"dimensions"`
		Embeddings []struct {
			Index  int       `json:"index"`
			Values []float64 `json:"values"`
		} `json:"embeddings"`
	}
	require.NoError(t, json.Unmarshal([]byte(answer.body), &embedded), answer.body)
	require.Equal(t, EmbeddingModel, embedded.ModelID)
	require.Greater(t, embedded.Dimensions, 0)
	require.Len(t, embedded.Embeddings, 1)
	require.Equal(t, 0, embedded.Embeddings[0].Index)
	require.Len(t, embedded.Embeddings[0].Values, embedded.Dimensions)
}

// CheckLabeler checks the shared agentic labeler at an endpoint: it answers
// its probes once it has warmed up, which needs no reachable LLM.
func CheckLabeler(t *testing.T, endpoint *Endpoint) {
	t.Helper()
	endpoint.URL = strings.TrimSuffix(endpoint.URL, "/")

	answer := call(t, http.MethodGet, endpoint.URL+"/healthz", nil, nil)
	require.Equal(t, http.StatusOK, answer.status, "labeler /healthz: %s", answer.body)

	var err error
	deadline := time.Now().Add(catalogWait)
	for {
		answer, err = endpoint.poll(t, http.MethodGet, "/readyz", nil, nil)
		if (err == nil && answer.status == http.StatusOK) || time.Now().After(deadline) {
			break
		}
		time.Sleep(catalogRetryDelay)
	}
	require.NoError(t, err, "labeler GET %s/readyz", endpoint.URL)
	require.Equal(t, http.StatusOK, answer.status, "labeler /readyz: %s", answer.body)
	require.JSONEq(t, `{"ready": true}`, answer.body)
}

// WaitReady waits until url, such as a model server's /readyz, answers 200. A
// model server is ready once it has downloaded and loaded its preloaded
// models, which takes minutes on a new host.
func WaitReady(t *testing.T, url string, timeout time.Duration) {
	t.Helper()

	client := &http.Client{Timeout: 10 * time.Second}
	deadline := time.Now().Add(timeout)
	last := "no answer"
	for time.Now().Before(deadline) {
		result, err := client.Get(url)
		if err == nil {
			content, _ := io.ReadAll(result.Body)
			result.Body.Close()
			if result.StatusCode == http.StatusOK {
				return
			}
			last = fmt.Sprintf("%d %s", result.StatusCode, content)
		} else {
			last = err.Error()
		}
		time.Sleep(catalogRetryDelay)
	}
	require.FailNow(t, "not ready", "%s after %s: %s", url, timeout, last)
}

func describe(models []model) string {
	if len(models) == 0 {
		return "no embedding models"
	}
	var rows []string
	for _, m := range models {
		rows = append(rows, fmt.Sprintf("%s (backend %s, available %t)", m.ID, m.Backend, m.Available))
	}
	return strings.Join(rows, ", ")
}
