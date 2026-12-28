//go:build docker || compose || integration || integrationCompose
// +build docker compose integration integrationCompose

package integration

import (
	"strings"
	"testing"
	"time"

	"github.com/compose-spec/compose-go/v2/dotenv"
	"github.com/gruntwork-io/terratest/modules/docker"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/require"

	"github.com/voxel51/fiftyone-teams-app-deploy/integration/inferenceapi"
)

const (
	inferenceOverrideFile = "../tests/fixtures/docker/compose.override.inference.yaml"
	// Copied by `make copy-license-files-docker`, and mounted from
	// LOCAL_LICENSE_FILE_DIR in integration.env
	dockerLicenseFile = "../../../docker/license.key"
	inferenceURL      = "http://127.0.0.1:8090"
	labelerURL        = "http://127.0.0.1:8092"
	modelServerReady  = "http://127.0.0.1:8091/readyz"
)

// The model server, the inference service and the shared labeler, without
// the rest of FiftyOne Enterprise. The labeler's runs worker needs the
// database, so it does not start. Not parallel, so the model server's large
// image and weights don't compete with the other compose tests for the
// runner's disk and memory.
func TestDockerComposeInferenceUp(t *testing.T) {
	environmentVariables, err := dotenv.Read(envTemplateFilePath, fixtureEnvFilePath)
	require.NoError(t, err)
	environmentVariables["MODEL_SERVER_IMAGE"] = inferenceapi.ModelServerImage
	environmentVariables["INFERENCE_IMAGE"] = inferenceapi.InferenceImage
	environmentVariables["LABELER_IMAGE"] = inferenceapi.LabelerImage
	environmentVariables["INFERENCE_SHARED_TOKEN"] = inferenceapi.SharedToken
	environmentVariables["MODEL_SERVER_BIND_PORT"] = "8091"

	dockerOptions := &docker.Options{
		ProjectName: "fiftyone-inference-" + strings.ToLower(random.UniqueId()),
		WorkingDir:  dockerDir,
		EnvVars:     environmentVariables,
	}
	files := []string{
		"-f", "compose.model-server.yaml",
		"-f", "compose.inference.yaml",
		"-f", inferenceOverrideFile,
		"--profile", "labeler",
	}
	orgID := inferenceapi.LicenseOrgID(t, dockerLicenseFile)

	defer docker.RunDockerCompose(t, dockerOptions, append(files, "down", "--remove-orphans", "--timeout", "2", "--volumes")...)

	// Without MODEL_SERVER_TOKEN, the model server backend has no auth
	t.Run("noModelServerToken", func(t *testing.T) {
		docker.RunDockerCompose(t, dockerOptions, append(files, "up", "--detach", "model-server", "inference", "inference-labeler")...)
		inferenceapi.WaitReady(t, modelServerReady, 15*time.Minute)

		inferenceapi.CheckService(t, &inferenceapi.Endpoint{URL: inferenceURL}, orgID)
		inferenceapi.CheckLabeler(t, &inferenceapi.Endpoint{URL: labelerURL})
	})

	// With it, the model server checks it, and the inference service sends it.
	// The weights volume stays, so the box only loads them again.
	t.Run("modelServerToken", func(t *testing.T) {
		dockerOptions.EnvVars["MODEL_SERVER_TOKEN"] = inferenceapi.ModelServerToken
		docker.RunDockerCompose(t, dockerOptions, append(files, "up", "--detach", "model-server", "inference")...)
		inferenceapi.WaitReady(t, modelServerReady, 15*time.Minute)

		inferenceapi.CheckService(t, &inferenceapi.Endpoint{URL: inferenceURL}, orgID)
	})
}
