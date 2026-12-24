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
	policyv1 "k8s.io/api/policy/v1"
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
		"templates/voxel51-api-pdb.yaml",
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
	s.Equal("/health", container.StartupProbe.HTTPGet.Path)
	s.Equal(int32(30), container.StartupProbe.FailureThreshold)
	s.Equal(corev1.PullAlways, container.ImagePullPolicy)
	s.Nil(deployment.Spec.Template.Spec.TopologySpreadConstraints)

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

// envOf renders the deployment and returns the plain and the secret
// environment variables of its container, failing on a name set twice.
func (s *voxel51ApiTemplateTest) envOf(setValues map[string]string) (*appsv1.Deployment, map[string]string, map[string]string) {
	setValues["voxel51ApiSettings.enabled"] = "true"
	output := helm.RenderTemplate(s.T(), &helm.Options{SetValues: setValues}, s.chartPath, s.releaseName, []string{"templates/voxel51-api-deployment.yaml"})

	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)
	s.Require().Len(deployment.Spec.Template.Spec.Containers, 1)

	values := map[string]string{}
	secrets := map[string]string{}
	for _, env := range deployment.Spec.Template.Spec.Containers[0].Env {
		_, seen := values[env.Name]
		_, seenSecret := secrets[env.Name]
		s.False(seen || seenSecret, "%s is set twice", env.Name)

		if env.ValueFrom != nil {
			secrets[env.Name] = env.ValueFrom.SecretKeyRef.Name + "/" + env.ValueFrom.SecretKeyRef.Key
		} else {
			values[env.Name] = env.Value
		}
	}
	return &deployment, values, secrets
}

// The addresses of the other services come from their own values.
func (s *voxel51ApiTemplateTest) TestServiceAddresses() {
	_, values, _ := s.envOf(map[string]string{
		"teamsAppSettings.dnsName":                            "app.example.com",
		"apiSettings.service.name":                            "the-api",
		"apiSettings.service.port":                            "8000",
		"apiSettings.env.FIFTYONE_DISABLED_OPERATORS":         "@acme/*",
		"apiSettings.env.FIFTYONE_DEFAULT_DATASET_PERMISSION": "NO_ACCESS",
	})

	s.Equal("http://the-api:8000/graphql/v1", values["V51_MANAGEMENT_GRAPHQL_URL"])
	s.Equal("https://app.example.com", values["V51_APP_URL"])
	s.Equal(
		fmt.Sprintf("redis://%s-fiftyone-mq-redis.fiftyone-teams.svc.cluster.local:6379/0", s.releaseName),
		values["V51_ACTIVITY_REDIS_URL"],
	)
	// The operator blocklist and the default permission of `teams-api`.
	s.Equal("@acme/*", values["FIFTYONE_DISABLED_OPERATORS"])
	s.Equal("NO_ACCESS", values["FIFTYONE_DEFAULT_DATASET_PERMISSION"])
}

// Nothing is published to the queue when Activity is off, and no app address
// is invented when the chart does not know one.
func (s *voxel51ApiTemplateTest) TestServiceAddressesUnset() {
	_, values, _ := s.envOf(map[string]string{
		"activitySettings.enabled": "false",
	})

	s.NotContains(values, "V51_ACTIVITY_REDIS_URL")
	s.NotContains(values, "V51_APP_URL")
	s.NotContains(values, "FIFTYONE_DISABLED_OPERATORS")
	s.NotContains(values, "FIFTYONE_DEFAULT_DATASET_PERMISSION")
}

// A variable named in `env` or `secretEnv` replaces the one of the chart
// rather than being set twice.
func (s *voxel51ApiTemplateTest) TestEnvOverridesChartValues() {
	_, values, secrets := s.envOf(map[string]string{
		"teamsAppSettings.dnsName":                                       "app.example.com",
		"apiSettings.env.FIFTYONE_DISABLED_OPERATORS":                    "@acme/*",
		"voxel51ApiSettings.env.V51_APP_URL":                             "https://other.example.com",
		"voxel51ApiSettings.env.V51_MANAGEMENT_GRAPHQL_URL":              "http://elsewhere/graphql/v1",
		"voxel51ApiSettings.env.FIFTYONE_DISABLED_OPERATORS":             "@other/*",
		"voxel51ApiSettings.secretEnv.V51_ACTIVITY_REDIS_URL.secretName": "queue",
		"voxel51ApiSettings.secretEnv.V51_ACTIVITY_REDIS_URL.secretKey":  "url",
		"voxel51ApiSettings.postgres.secretName":                         "pg",
		"voxel51ApiSettings.postgres.secretKey":                          "uri",
		"voxel51ApiSettings.secretEnv.V51_POSTGRES_URI.secretName":       "other-pg",
		"voxel51ApiSettings.secretEnv.V51_POSTGRES_URI.secretKey":        "dsn",
	})

	s.Equal("https://other.example.com", values["V51_APP_URL"])
	s.Equal("http://elsewhere/graphql/v1", values["V51_MANAGEMENT_GRAPHQL_URL"])
	s.Equal("@other/*", values["FIFTYONE_DISABLED_OPERATORS"])
	s.Equal("queue/url", secrets["V51_ACTIVITY_REDIS_URL"])
	s.Equal("other-pg/dsn", secrets["V51_POSTGRES_URI"])
}

// PostgreSQL and the shared Redis are off until a Secret is named, and read
// only from a Secret.
func (s *voxel51ApiTemplateTest) TestPostgresAndRedis() {
	_, values, secrets := s.envOf(map[string]string{})
	s.NotContains(secrets, "V51_POSTGRES_URI")
	s.NotContains(values, "V51_POSTGRES_MAX_CONNS")
	s.NotContains(secrets, "V51_REDIS_URL")

	_, values, secrets = s.envOf(map[string]string{
		"voxel51ApiSettings.postgres.secretName": "pg",
		"voxel51ApiSettings.postgres.secretKey":  "uri",
		"voxel51ApiSettings.postgres.maxConns":   "8",
		"voxel51ApiSettings.redis.secretName":    "cache",
		"voxel51ApiSettings.redis.secretKey":     "url",
	})
	s.Equal("pg/uri", secrets["V51_POSTGRES_URI"])
	s.Equal("8", values["V51_POSTGRES_MAX_CONNS"])
	s.Equal("cache/url", secrets["V51_REDIS_URL"])

	for _, name := range []string{"postgres", "redis"} {
		_, err := helm.RenderTemplateE(s.T(), &helm.Options{SetValues: map[string]string{
			"voxel51ApiSettings.enabled":                          "true",
			fmt.Sprintf("voxel51ApiSettings.%s.secretName", name): "a-secret",
		}}, s.chartPath, s.releaseName, []string{"templates/voxel51-api-deployment.yaml"})
		s.ErrorContains(err, fmt.Sprintf("voxel51ApiSettings.%s.secretName is set without", name))
	}
}

// A pod is given the time its own shutdown takes.
func (s *voxel51ApiTemplateTest) TestShutdown() {
	deployment, values, _ := s.envOf(map[string]string{})
	s.Equal(int64(60), *deployment.Spec.Template.Spec.TerminationGracePeriodSeconds)
	s.Equal("10", values["V51_SHUTDOWN_DELAY_SECONDS"])
	s.Equal("40", values["V51_SHUTDOWN_TIMEOUT_SECONDS"])

	deployment, values, _ = s.envOf(map[string]string{
		"voxel51ApiSettings.shutdown.delaySeconds":         "0",
		"voxel51ApiSettings.shutdown.timeoutSeconds":       "25",
		"voxel51ApiSettings.terminationGracePeriodSeconds": "25",
	})
	s.Equal(int64(25), *deployment.Spec.Template.Spec.TerminationGracePeriodSeconds)
	s.Equal("0", values["V51_SHUTDOWN_DELAY_SECONDS"])
	s.Equal("25", values["V51_SHUTDOWN_TIMEOUT_SECONDS"])

	_, err := helm.RenderTemplateE(s.T(), &helm.Options{SetValues: map[string]string{
		"voxel51ApiSettings.enabled":                       "true",
		"voxel51ApiSettings.terminationGracePeriodSeconds": "30",
	}}, s.chartPath, s.releaseName, []string{"templates/voxel51-api-deployment.yaml"})
	s.ErrorContains(err, "terminationGracePeriodSeconds must be at least")
}

// Constraints without a label selector select the pods of the deployment.
func (s *voxel51ApiTemplateTest) TestTopologySpreadConstraints() {
	options := &helm.Options{SetValues: map[string]string{
		"voxel51ApiSettings.enabled":                                        "true",
		"voxel51ApiSettings.topologySpreadConstraints[0].maxSkew":           "1",
		"voxel51ApiSettings.topologySpreadConstraints[0].topologyKey":       "topology.kubernetes.io/zone",
		"voxel51ApiSettings.topologySpreadConstraints[0].whenUnsatisfiable": "DoNotSchedule",
	}}
	output := helm.RenderTemplate(s.T(), options, s.chartPath, s.releaseName, []string{"templates/voxel51-api-deployment.yaml"})

	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	constraints := deployment.Spec.Template.Spec.TopologySpreadConstraints
	s.Len(constraints, 1)
	s.Equal(int32(1), constraints[0].MaxSkew)
	s.Equal("topology.kubernetes.io/zone", constraints[0].TopologyKey)
	s.Equal(corev1.DoNotSchedule, constraints[0].WhenUnsatisfiable)
	s.Equal(deployment.Spec.Selector.MatchLabels, constraints[0].LabelSelector.MatchLabels)
}

// Off unless asked for, and then only with voxel51-api itself.
func (s *voxel51ApiTemplateTest) TestPodDisruptionBudget() {
	templates := []string{"templates/voxel51-api-pdb.yaml"}

	for _, values := range []map[string]string{
		{"voxel51ApiSettings.enabled": "true"},
		{
			"voxel51ApiSettings.podDisruptionBudget.enabled":      "true",
			"voxel51ApiSettings.podDisruptionBudget.minAvailable": "1",
		},
	} {
		_, err := helm.RenderTemplateE(s.T(), &helm.Options{SetValues: values}, s.chartPath, s.releaseName, templates)
		s.ErrorContains(err, "could not find template")
	}

	_, err := helm.RenderTemplateE(s.T(), &helm.Options{SetValues: map[string]string{
		"voxel51ApiSettings.enabled":                     "true",
		"voxel51ApiSettings.podDisruptionBudget.enabled": "true",
	}}, s.chartPath, s.releaseName, templates)
	s.ErrorContains(err, "You must set either 'minAvailable' or 'maxUnavailable' for the PodDisruptionBudget.")

	testCases := []struct {
		key      string
		value    string
		expected func(pdb policyv1.PodDisruptionBudget) string
	}{
		{"minAvailable", "1", func(pdb policyv1.PodDisruptionBudget) string { return pdb.Spec.MinAvailable.String() }},
		{"maxUnavailable", "25%", func(pdb policyv1.PodDisruptionBudget) string { return pdb.Spec.MaxUnavailable.String() }},
		// Zero is a setting, not an unset value.
		{"minAvailable", "0", func(pdb policyv1.PodDisruptionBudget) string { return pdb.Spec.MinAvailable.String() }},
		{"maxUnavailable", "0", func(pdb policyv1.PodDisruptionBudget) string { return pdb.Spec.MaxUnavailable.String() }},
	}
	for _, testCase := range testCases {
		options := &helm.Options{SetValues: map[string]string{
			"voxel51ApiSettings.enabled":                             "true",
			"voxel51ApiSettings.labels.color":                        "blue",
			"voxel51ApiSettings.podDisruptionBudget.enabled":         "true",
			"voxel51ApiSettings.podDisruptionBudget." + testCase.key: testCase.value,
		}}
		output := helm.RenderTemplate(s.T(), options, s.chartPath, s.releaseName, templates)

		var pdb policyv1.PodDisruptionBudget
		helm.UnmarshalK8SYaml(s.T(), output, &pdb)

		s.Equal("voxel51-api", pdb.ObjectMeta.Name)
		s.Equal("blue", pdb.ObjectMeta.Labels["color"])
		s.Equal(testCase.value, testCase.expected(pdb))
		s.Equal("voxel51-api", pdb.Spec.Selector.MatchLabels["app.kubernetes.io/name"])
		s.Equal(s.releaseName, pdb.Spec.Selector.MatchLabels["app.kubernetes.io/instance"])
	}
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
