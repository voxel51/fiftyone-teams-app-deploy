//go:build kubeall || helm || integration || integrationHelm
// +build kubeall helm integration integrationHelm

package integration

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/k8s"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/require"

	"github.com/voxel51/fiftyone-teams-app-deploy/integration/inferenceapi"
)

const (
	modelServerChartPath = "../../../helm/fiftyone-model-server/"
	inferenceChartPath   = "../../../helm/fiftyone-inference/"
	// The model server release, whose Services the inference releases find
	// by its name
	modelServerRelease = "model-server"
	endpointsSecret    = `---
apiVersion: v1
kind: Secret
metadata:
  name: model-server-endpoints
type: Opaque
stringData:
  endpoints.json: |
    {"endpoints": [{"id": "box-0", "backend": "model-server", "url": "http://model-server-0:8080"}]}
`
)

// One model server, and an inference release for each way to find it. The
// first also runs the labeler, with an LLM backend nothing calls.
func TestHelmInference(t *testing.T) {
	t.Parallel()

	modelServerChart, err := filepath.Abs(modelServerChartPath)
	require.NoError(t, err)
	inferenceChart, err := filepath.Abs(inferenceChartPath)
	require.NoError(t, err)

	namespace := "fiftyone-inference-" + strings.ToLower(random.UniqueId())
	kubectlOptions := k8s.NewKubectlOptions(defineKubeCtx(), "", namespace)
	defer k8s.DeleteNamespace(t, kubectlOptions, namespace)
	k8s.CreateNamespace(t, kubectlOptions, namespace)

	// The Secrets go with the namespace
	k8s.KubectlApplyFromString(t, kubectlOptions, licenseFileSecretTemplateYaml+getBase64EncodedStringOfFile(licenseFile))
	k8s.KubectlApplyFromString(t, kubectlOptions, endpointsSecret)
	k8s.RunKubectl(t, kubectlOptions, "create", "secret", "generic", "llm", "--from-literal=apiKey=integration-placeholder") // pragma: allowlist secret
	orgID := inferenceapi.LicenseOrgID(t, licenseFile)

	modelServerOptions := &helm.Options{
		KubectlOptions: kubectlOptions,
		SetValues: map[string]string{
			"image.repository": inferenceapi.ModelServerRepo,
			"image.tag":        inferenceapi.ModelServerTag,
			"preload[0]":       inferenceapi.EmbeddingModel,
			"token.value":      inferenceapi.ModelServerToken,
			// GKE Autopilot's defaults are too small for the model server.
			// With 1Gi of ephemeral storage, the weights in its emptyDir can
			// get the pod evicted soon after it is ready. With its default
			// CPU, the box can't answer GET /models fast enough under load.
			"resources.requests.cpu":               "2",
			"resources.requests.memory":            "4Gi",
			"resources.requests.ephemeral-storage": "10Gi",
			"resources.limits.ephemeral-storage":   "10Gi",
		},
	}
	defer helm.Delete(t, modelServerOptions, modelServerRelease, true)
	helm.Install(t, modelServerOptions, modelServerChart, modelServerRelease)
	defer logPods(t, kubectlOptions, "app.kubernetes.io/name=fiftyone-model-server")
	defer logEvents(t, kubectlOptions)

	// The image is large and the box downloads its weights before it is
	// ready. An inference service that starts before then and reaches the box
	// at a fixed URL, from modelServer.name and replicas, never lists the
	// box's models.
	k8s.WaitUntilPodAvailable(t, kubectlOptions, modelServerRelease+"-0", 90, 10*time.Second)

	releases := []struct {
		name   string
		values map[string]string
	}{
		{
			"inference",
			map[string]string{
				"backends[0].kind":                                 "openai",
				"backends[0].id":                                   "llm",
				"backends[0].baseUrl":                              "https://llm.invalid/v1",
				"backends[0].auth.mode":                            "bearer-token",
				"backends[0].auth.tokenEnv":                        "LLM_API_KEY",
				"backends[0].models[0].name":                       "integration-llm",
				"backends[0].models[0].tasks[0]":                   "generation",
				"backends[0].models[0].wireFormat":                 "openai-chat",
				"backends[0].models[0].limits.maxImagesPerRequest": "8",
				"secretEnv.LLM_API_KEY.secretName":                 "llm",
				"secretEnv.LLM_API_KEY.secretKey":                  "apiKey",
			},
		},
		{"inference-dns", map[string]string{"modelServer.dns": "true"}},
		{"inference-file", map[string]string{"modelServer.endpointsSecret": "model-server-endpoints"}},
	}
	for _, release := range releases {
		values := map[string]string{
			"image.repository":         inferenceapi.InferenceRepo,
			"image.tag":                inferenceapi.InferenceTag,
			"labeler.image.repository": inferenceapi.LabelerRepo,
			"labeler.image.tag":        inferenceapi.LabelerTag,
			"sharedToken.value":        inferenceapi.SharedToken,
			"modelServer.name":         modelServerRelease,
			"modelServer.tokenSecret":  modelServerRelease + "-token",
		}
		for key, value := range release.values {
			values[key] = value
		}
		options := &helm.Options{KubectlOptions: kubectlOptions, SetValues: values}
		defer helm.Delete(t, options, release.name, true)
		helm.Install(t, options, inferenceChart, release.name)
	}

	for _, release := range releases {
		k8s.WaitUntilDeploymentAvailable(t, kubectlOptions, release.name, 60, 5*time.Second)
	}
	k8s.WaitUntilDeploymentAvailable(t, kubectlOptions, "inference-labeler", 60, 5*time.Second)

	for _, release := range releases {
		t.Run(release.name, func(t *testing.T) {
			defer logPods(t, kubectlOptions, "app.kubernetes.io/name=fiftyone-inference,app.kubernetes.io/instance="+release.name)
			inferenceapi.CheckService(t, forward(t, kubectlOptions, release.name), orgID)
		})
	}

	t.Run("inference-labeler", func(t *testing.T) {
		defer logPods(t, kubectlOptions, "app.kubernetes.io/name=fiftyone-agentic-labeler")
		inferenceapi.CheckLabeler(t, forward(t, kubectlOptions, "inference-labeler"))
	})
}

// forward opens a port-forward to port 8080 of a Service. The endpoint opens
// a new one when a check reconnects, and the test's cleanup closes the last.
func forward(t *testing.T, options *k8s.KubectlOptions, service string) *inferenceapi.Endpoint {
	t.Helper()

	tunnel := k8s.NewTunnel(options, k8s.ResourceTypeService, service, 0, 8080)
	tunnel.ForwardPort(t)
	endpoint := &inferenceapi.Endpoint{URL: fmt.Sprintf("http://%s", tunnel.Endpoint())}
	endpoint.Reconnect = func() string {
		tunnel.Close()
		tunnel = k8s.NewTunnel(options, k8s.ResourceTypeService, service, 0, 8080)
		// The pod may still be restarting, so a failure here leaves the next
		// poll to reconnect again
		if err := tunnel.ForwardPortE(t); err != nil {
			t.Logf("port-forward to %s: %v", service, err)
		}
		return fmt.Sprintf("http://%s", tunnel.Endpoint())
	}
	t.Cleanup(func() { tunnel.Close() })
	return endpoint
}

// logEvents logs the namespace's events when the test fails, so an evicted
// or rescheduled pod shows why.
func logEvents(t *testing.T, options *k8s.KubectlOptions) {
	if !t.Failed() {
		return
	}
	args := []string{"get", "events", "--sort-by", ".lastTimestamp"}
	if _, err := k8s.RunKubectlAndGetOutputE(t, options, args...); err != nil {
		t.Logf("kubectl %s: %v", strings.Join(args, " "), err)
	}
}

// logPods logs the pods that match a selector when the test fails: their
// restarts, their events, and the logs of their current and previous
// containers.
func logPods(t *testing.T, options *k8s.KubectlOptions, selector string) {
	if !t.Failed() {
		return
	}
	for _, args := range [][]string{
		{"get", "pods", "--selector", selector, "--output", "wide"},
		{"describe", "pods", "--selector", selector},
		{"logs", "--selector", selector, "--all-containers", "--prefix", "--tail", "200"},
		{"logs", "--selector", selector, "--all-containers", "--prefix", "--tail", "200", "--previous"},
	} {
		if _, err := k8s.RunKubectlAndGetOutputE(t, options, args...); err != nil {
			t.Logf("kubectl %s: %v", strings.Join(args, " "), err)
		}
	}
}
