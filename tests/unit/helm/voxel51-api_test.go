//go:build kubeall || helm || unit || unitVoxel51Api
// +build kubeall helm unit unitVoxel51Api

package unit

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
)

type voxel51ApiTemplateTest struct {
	suite.Suite
	chartPath   string
	releaseName string
	namespace   string
}

func TestVoxel51ApiTemplate(t *testing.T) {
	t.Parallel()

	helmChartPath, err := filepath.Abs(chartPath)
	require.NoError(t, err)

	suite.Run(t, &voxel51ApiTemplateTest{
		Suite:       suite.Suite{},
		chartPath:   helmChartPath,
		releaseName: "fiftyone-test",
		namespace:   "fiftyone-" + strings.ToLower(random.UniqueId()),
	})
}

// Off by default: neither object renders, and the ingress carries no rule
// for it.
func (s *voxel51ApiTemplateTest) TestDisabledByDefault() {
	for _, template := range []string{
		"templates/voxel51-api-deployment.yaml",
		"templates/voxel51-api-service.yaml",
	} {
		_, err := helm.RenderTemplateE(s.T(), &helm.Options{}, s.chartPath, s.releaseName, []string{template})
		s.ErrorContains(err, "could not find template")
	}

	s.NotContains(s.ingressBackends(nil), "voxel51-api")
}

func (s *voxel51ApiTemplateTest) TestDeployment() {
	options := &helm.Options{SetValues: map[string]string{
		"voxel51ApiSettings.enabled":                                           "true",
		"voxel51ApiSettings.image.tag":                                         "1.2.3",
		"voxel51ApiSettings.env.V51_LOG_LEVEL":                                 "debug",
		"voxel51ApiSettings.env.V51_AGENT_KEYS":                                "true",
		"voxel51ApiSettings.secretEnv.V51_STORAGE_S3_ACCESS_KEY_ID.secretName": "storage",
		"voxel51ApiSettings.secretEnv.V51_STORAGE_S3_ACCESS_KEY_ID.secretKey":  "id",
		"secret.name":              "the-secret",
		"casSettings.service.name": "the-cas",
		"casSettings.service.port": "8000",
	}}
	output := helm.RenderTemplate(s.T(), options, s.chartPath, s.releaseName, []string{"templates/voxel51-api-deployment.yaml"})

	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Equal("voxel51-api", deployment.ObjectMeta.Name)
	s.Len(deployment.Spec.Template.Spec.Containers, 1)

	container := deployment.Spec.Template.Spec.Containers[0]
	s.Equal("voxel51/voxel51-api:1.2.3", container.Image)
	s.Equal("/health", container.LivenessProbe.HTTPGet.Path)
	s.Equal("/ready", container.ReadinessProbe.HTTPGet.Path)

	values := map[string]string{}
	secrets := map[string]string{}
	for _, env := range container.Env {
		_, seen := values[env.Name]
		_, seenSecret := secrets[env.Name]
		s.False(seen || seenSecret, "%s is set twice", env.Name)

		if env.ValueFrom != nil {
			secrets[env.Name] = env.ValueFrom.SecretKeyRef.Name + "/" + env.ValueFrom.SecretKeyRef.Key
		} else {
			values[env.Name] = env.Value
		}
	}

	// The same database and auth secret `teams-api` reads.
	s.Equal("the-secret/mongodbConnectionString", secrets["FIFTYONE_DATABASE_URI"])
	s.Equal("the-secret/fiftyoneDatabaseName", secrets["FIFTYONE_DATABASE_NAME"])
	s.Equal("the-secret/fiftyoneAuthSecret", secrets["FIFTYONE_AUTH_SECRET"])
	s.Equal("the-secret/encryptionKey", secrets["FIFTYONE_ENCRYPTION_KEY"])
	s.Equal("storage/id", secrets["V51_STORAGE_S3_ACCESS_KEY_ID"])

	s.Equal("http://the-cas:8000/cas/api", values["CAS_BASE_URL"])
	s.Equal(":8080", values["V51_BIND"])
	s.Equal(":9090", values["V51_METRICS_BIND"])
	s.Equal("debug", values["V51_LOG_LEVEL"])
	s.Equal("true", values["V51_AGENT_KEYS"])

	// What an install outside FiftyOne Cloud runs with.
	s.Equal("static", values["V51_TENANCY_MODE"])
	s.Equal("direct", values["V51_TASKS_MODE"])
	s.Equal("off", values["V51_QUOTAS_MODE"])

	// Storage is what the organization configured in the app.
	s.Equal("1", values["V51_STORAGE_REGISTERED_ROOTS"])
	s.Equal("1", values["V51_STORAGE_MANAGED_ROOT_FROM_SETTINGS"])
}

// Metrics are never reachable through the Service.
func (s *voxel51ApiTemplateTest) TestService() {
	options := &helm.Options{SetValues: map[string]string{"voxel51ApiSettings.enabled": "true"}}
	output := helm.RenderTemplate(s.T(), options, s.chartPath, s.releaseName, []string{"templates/voxel51-api-service.yaml"})

	var service corev1.Service
	helm.UnmarshalK8SYaml(s.T(), output, &service)

	s.Equal("voxel51-api", service.ObjectMeta.Name)
	s.Equal(corev1.ServiceTypeClusterIP, service.Spec.Type)
	s.Len(service.Spec.Ports, 1)
	s.Equal(int32(80), service.Spec.Ports[0].Port)
	s.Equal("http", service.Spec.Ports[0].TargetPort.StrVal)
	s.Equal("voxel51-api", service.Spec.Selector["app.kubernetes.io/name"])
}

func (s *voxel51ApiTemplateTest) TestIngress() {
	// Before the catch-all for teams-app, so it wins on controllers that
	// match in order.
	backends := s.ingressBackends(map[string]string{"voxel51ApiSettings.enabled": "true"})
	s.Equal("/api/v1 voxel51-api:80", strings.Split(backends, "\n")[0])

	backends = s.ingressBackends(map[string]string{
		"voxel51ApiSettings.enabled":          "true",
		"voxel51ApiSettings.ingress.path":     "/api/v1/*",
		"voxel51ApiSettings.ingress.pathType": "ImplementationSpecific",
		"voxel51ApiSettings.service.name":     "sdk-api",
		"voxel51ApiSettings.service.port":     "8443",
	})
	s.Equal("/api/v1/* sdk-api:8443", strings.Split(backends, "\n")[0])

	backends = s.ingressBackends(map[string]string{
		"voxel51ApiSettings.enabled":         "true",
		"voxel51ApiSettings.ingress.enabled": "false",
	})
	s.NotContains(backends, "voxel51-api")
}

// ingressBackends renders the ingress and returns one "<path> <service>:<port>"
// line per path of the app's host, in order.
func (s *voxel51ApiTemplateTest) ingressBackends(values map[string]string) string {
	options := &helm.Options{SetValues: values}
	output := helm.RenderTemplate(s.T(), options, s.chartPath, s.releaseName, []string{"templates/ingress.yaml"})

	var ingress networkingv1.Ingress
	helm.UnmarshalK8SYaml(s.T(), output, &ingress)

	lines := []string{}
	for _, path := range ingress.Spec.Rules[0].HTTP.Paths {
		lines = append(lines, fmt.Sprintf("%s %s:%d", path.Path, path.Backend.Service.Name, path.Backend.Service.Port.Number))
	}

	return strings.Join(lines, "\n")
}
