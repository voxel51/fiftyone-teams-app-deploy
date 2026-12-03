//go:build kubeall || helm || unit || unitModelServer
// +build kubeall helm unit unitModelServer

package unit

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	policyv1 "k8s.io/api/policy/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

const modelServerChartPath = "../../../helm/fiftyone-model-server/"

type modelServerTemplateTest struct {
	suite.Suite
	chartPath   string
	releaseName string
	namespace   string
}

func TestModelServerTemplate(t *testing.T) {
	t.Parallel()

	helmChartPath, err := filepath.Abs(modelServerChartPath)
	require.NoError(t, err)

	suite.Run(t, &modelServerTemplateTest{
		Suite:       suite.Suite{},
		chartPath:   helmChartPath,
		releaseName: "model-server",
		namespace:   "fiftyone-" + strings.ToLower(random.UniqueId()),
	})
}

// The values every render needs: the image is not published, so it has no
// default, and a box with nothing to preload is never Ready.
func minimal(extra map[string]string) map[string]string {
	values := map[string]string{
		"image.repository": "registry.example/model-server",
		"image.tag":        "v1",
		"preload[0]":       "siglip-base-patch16-224-torch",
	}
	for key, value := range extra {
		values[key] = value
	}
	return values
}

// The Services, headless first, then one per pod
func (s *modelServerTemplateTest) services(values map[string]string) []corev1.Service {
	var services []corev1.Service
	for _, document := range strings.Split(s.render(values, "templates/service.yaml"), "\n---\n") {
		var service corev1.Service
		helm.UnmarshalK8SYaml(s.T(), document, &service)
		services = append(services, service)
	}
	return services
}

func (s *modelServerTemplateTest) render(values map[string]string, template string) string {
	options := &helm.Options{SetValues: values}
	return helm.RenderTemplate(s.T(), options, s.chartPath, s.releaseName, []string{template})
}

func (s *modelServerTemplateTest) TestRefusesWhatCannotWork() {
	testCases := []struct {
		name     string
		values   map[string]string
		expected string
	}{
		{
			"noImageRepository",
			map[string]string{"image.tag": "v1", "preload[0]": "siglip"},
			"image.repository is required",
		},
		{
			"noImageTag",
			map[string]string{"image.repository": "r", "preload[0]": "siglip"},
			"image.tag is required",
		},
		{
			"nothingToPreload",
			map[string]string{"image.repository": "r", "image.tag": "v1"},
			"preload is required",
		},
		{
			"loadBalancerOpenToAll",
			minimal(map[string]string{"service.type": "LoadBalancer", "token.value": "test-model-server-token"}),
			"service.loadBalancerSourceRanges is required",
		},
		{
			"loadBalancerWithNoToken",
			minimal(map[string]string{"service.type": "LoadBalancer", "service.loadBalancerSourceRanges[0]": "10.0.0.0/8"}),
			"A LoadBalancer needs a token",
		},
		{
			"graceEndsDuringPreStop",
			minimal(map[string]string{"drain.terminationGracePeriodSeconds": "45"}),
			"drain.terminationGracePeriodSeconds must be longer than drain.preStopSeconds",
		},
		{
			"claimWithPersistenceOff",
			minimal(map[string]string{"weights.persistence.existingClaim": "mine"}),
			"weights.persistence.existingClaim needs weights.persistence.enabled",
		},
		{
			"envSetsThePort",
			minimal(map[string]string{"env.MODEL_SERVER_PORT": "9090"}),
			"env.MODEL_SERVER_PORT: the chart sets this variable",
		},
		{
			"envMovesTheWeights",
			minimal(map[string]string{"env.HF_HOME": "/tmp/hf"}),
			"env.HF_HOME: the chart sets this variable",
		},
		{
			"envSetsAValue",
			minimal(map[string]string{"env.MODEL_SERVER_PRELOAD": `["other"]`}),
			"env.MODEL_SERVER_PRELOAD: the chart sets this variable",
		},
		{
			"networkPolicyWithNoCaller",
			minimal(map[string]string{"networkPolicy.from": "null"}),
			"networkPolicy.from is required",
		},
	}

	// Values the schema refuses, which Kubernetes would default or reject
	for name, values := range map[string]map[string]string{
		"noStartupAttempts": minimal(map[string]string{"startupProbe.failureThreshold": "0"}),
		"noGpus":            minimal(map[string]string{"gpu.count": "0"}),
		"noLoadedModels":    minimal(map[string]string{"maxLoadedModels": "0"}),
		"noGracePeriod":     minimal(map[string]string{"drain.terminationGracePeriodSeconds": "0"}),
	} {
		_, err := helm.RenderTemplateE(s.T(), &helm.Options{SetValues: values}, s.chartPath, s.releaseName, []string{})
		s.ErrorContains(err, "minimum", name)
	}

	for _, testCase := range testCases {
		testCase := testCase

		s.Run(testCase.name, func() {
			subT := s.T()
			subT.Parallel()

			options := &helm.Options{SetValues: testCase.values}
			_, err := helm.RenderTemplateE(subT, options, s.chartPath, s.releaseName, []string{})

			s.ErrorContains(err, testCase.expected)
		})
	}

	// An empty list, unlike a missing one, would render a policy that
	// admits everyone
	empty := &helm.Options{SetValues: minimal(nil), SetJsonValues: map[string]string{"networkPolicy.from": "[]"}}
	_, err := helm.RenderTemplateE(s.T(), empty, s.chartPath, s.releaseName, []string{})
	s.ErrorContains(err, "networkPolicy.from is required")
}

func (s *modelServerTemplateTest) TestSettings() {
	var config corev1.ConfigMap
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{
		"preload[1]":               "qwen3-vl-embedding-2b-torch",
		"allowedModels[0]":         "siglip-base-patch16-224-torch",
		"allowedMediaPrefixes[0]":  "gs://media",
		"maxLoadedModels":          "3",
		"env.EXTRA":                "on",
		"declarations[0].name":     "clip-vit-base32-torch",
		"declarations[0].tasks[0]": "embedding",
	}), "templates/configmap.yaml"), &config)

	s.Equal(`["siglip-base-patch16-224-torch","qwen3-vl-embedding-2b-torch"]`, config.Data["MODEL_SERVER_PRELOAD"])
	s.Equal(`["siglip-base-patch16-224-torch"]`, config.Data["MODEL_SERVER_ALLOWED_MODELS"])
	s.Equal(`[]`, config.Data["MODEL_SERVER_ALLOWED_MODEL_KWARGS"])
	s.Equal(`["gs://media"]`, config.Data["MODEL_SERVER_ALLOWED_MEDIA_PREFIXES"])
	s.Equal("3", config.Data["MODEL_SERVER_MAX_LOADED_MODELS"])
	s.Equal("8080", config.Data["MODEL_SERVER_PORT"])
	s.Equal("/models/zoo", config.Data["FIFTYONE_MODEL_ZOO_DIR"])
	s.Equal("/models/hf", config.Data["HF_HOME"])
	s.Equal("/models/torch", config.Data["TORCH_HOME"])
	s.Equal("on", config.Data["EXTRA"])
	s.Equal(`[{"name":"clip-vit-base32-torch","tasks":["embedding"]}]`, config.Data["MODEL_SERVER_DECLARATIONS"])
	// SAM2 video as on the SaaS boxes
	s.Equal("1", config.Data["FIFTYONE_SAM2_LAZY_FRAMES"])
	s.Equal("4", config.Data["FIFTYONE_SAM2_PROPAGATION_CONCURRENCY"])
	s.Equal("4", config.Data["FIFTYONE_SAM2_VIDEO_CACHE_SIZE"])
	s.Equal("16", config.Data["FIFTYONE_SAM2_FEATURE_CACHE_SIZE"])
	_, hasPath := config.Data["LD_LIBRARY_PATH"]
	s.False(hasPath)
}

// On GKE the NVIDIA driver is outside the default library path
func (s *modelServerTemplateTest) TestGpuFindsTheDriver() {
	pathOf := func(values map[string]string) string {
		var config corev1.ConfigMap
		helm.UnmarshalK8SYaml(s.T(), s.render(minimal(values), "templates/configmap.yaml"), &config)
		return config.Data["LD_LIBRARY_PATH"]
	}

	s.Equal("/usr/local/nvidia/lib64", pathOf(map[string]string{"gpu.enabled": "true"}))
	s.Equal("/opt/nvidia/lib", pathOf(map[string]string{"gpu.enabled": "true", "env.LD_LIBRARY_PATH": "/opt/nvidia/lib"}))
	s.Equal("/opt/nvidia/lib", pathOf(map[string]string{"env.LD_LIBRARY_PATH": "/opt/nvidia/lib"}))

	// null drops it, as it drops any env default
	var config corev1.ConfigMap
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{"gpu.enabled": "true", "env.LD_LIBRARY_PATH": "null", "env.FIFTYONE_SAM2_LAZY_FRAMES": "null"}), "templates/configmap.yaml"), &config)
	_, hasPath := config.Data["LD_LIBRARY_PATH"]
	s.False(hasPath)
	_, hasLazy := config.Data["FIFTYONE_SAM2_LAZY_FRAMES"]
	s.False(hasLazy)
}

func (s *modelServerTemplateTest) TestOneBoxOnCpu() {
	var deployment appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(nil), "templates/statefulset.yaml"), &deployment)

	s.Equal(int32(1), *deployment.Spec.Replicas)
	s.Equal(appsv1.ParallelPodManagement, deployment.Spec.PodManagementPolicy)
	s.Equal("model-server-headless", deployment.Spec.ServiceName)
	s.Empty(deployment.Spec.VolumeClaimTemplates)
	container := deployment.Spec.Template.Spec.Containers[0]
	s.Equal("registry.example/model-server:v1", container.Image)
	_, hasGpu := container.Resources.Limits["nvidia.com/gpu"]
	s.False(hasGpu)
	s.Empty(container.Resources.Limits)
	s.Equal("/healthz", container.StartupProbe.HTTPGet.Path)
	s.Equal(int32(90), container.StartupProbe.FailureThreshold)
	s.Equal("/readyz", container.ReadinessProbe.HTTPGet.Path)
	s.Equal("/healthz", container.LivenessProbe.HTTPGet.Path)
	s.False(*deployment.Spec.Template.Spec.AutomountServiceAccountToken)
	s.NotNil(deployment.Spec.Template.Spec.Volumes[0].EmptyDir)
	// The weights paths in the settings are under this mount
	s.Equal("/models", container.VolumeMounts[0].MountPath)
	s.Equal(int32(8080), container.Ports[0].ContainerPort)

	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{"weights.sizeLimit": "20Gi"}), "templates/statefulset.yaml"), &deployment)
	limit := resource.MustParse("20Gi")
	s.Equal(&limit, deployment.Spec.Template.Spec.Volumes[0].EmptyDir.SizeLimit)
}

func (s *modelServerTemplateTest) TestGpuKeepsTheOtherResources() {
	var deployment appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{
		"gpu.enabled":               "true",
		"gpu.count":                 "2",
		"nodeSelector.gpu":          "yes",
		"tolerations[0].key":        "nvidia.com/gpu",
		"tolerations[0].operator":   "Exists",
		"resources.limits.memory":   "32Gi",
		"resources.requests.cpu":    "8",
		"resources.requests.memory": "32Gi",
	}), "templates/statefulset.yaml"), &deployment)

	container := deployment.Spec.Template.Spec.Containers[0]
	s.Equal(resource.MustParse("2"), container.Resources.Limits["nvidia.com/gpu"])
	s.Equal(resource.MustParse("2"), container.Resources.Requests["nvidia.com/gpu"])
	s.Equal(resource.MustParse("32Gi"), container.Resources.Limits[corev1.ResourceMemory])
	s.Equal(resource.MustParse("8"), container.Resources.Requests[corev1.ResourceCPU])
	s.Equal("yes", deployment.Spec.Template.Spec.NodeSelector["gpu"])
	s.Equal("nvidia.com/gpu", deployment.Spec.Template.Spec.Tolerations[0].Key)
}

func (s *modelServerTemplateTest) TestPodSettings() {
	var deployment appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{
		"serviceAccountName":                     "model-server",
		"imagePullSecrets[0].name":               "registry",
		"podAnnotations.team":                    "inference",
		"podSecurityContext.fsGroup":             "2000",
		"securityContext.readOnlyRootFilesystem": "false",
		"affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[0].matchExpressions[0].key":      "gpu",
		"affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[0].matchExpressions[0].operator": "Exists",
		"gpu.enabled":                       "true",
		"resources.limits.nvidia\\.com/gpu": "4",
	}), "templates/statefulset.yaml"), &deployment)

	spec := deployment.Spec.Template.Spec
	s.Equal("model-server", spec.ServiceAccountName)
	s.Equal("registry", spec.ImagePullSecrets[0].Name)
	s.Equal("inference", deployment.Spec.Template.Annotations["team"])
	s.Equal(int64(2000), *spec.SecurityContext.FSGroup)
	s.False(*spec.Containers[0].SecurityContext.ReadOnlyRootFilesystem)
	// Added to the chart's own, which stay
	s.True(*spec.SecurityContext.RunAsNonRoot)
	s.False(*spec.Containers[0].SecurityContext.AllowPrivilegeEscalation)
	s.Equal("gpu", spec.Affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms[0].MatchExpressions[0].Key)
	// gpu.count wins over a count set in resources
	s.Equal(resource.MustParse("1"), spec.Containers[0].Resources.Limits["nvidia.com/gpu"])
}

// Not root by default, with no privilege escalation and no capabilities,
// whatever user the image names. Your values merge into the defaults, and
// null drops one, such as on a platform that assigns its own UID.
func (s *modelServerTemplateTest) TestNotRootByDefault() {
	var set appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(nil), "templates/statefulset.yaml"), &set)
	pod := set.Spec.Template.Spec.SecurityContext
	s.True(*pod.RunAsNonRoot)
	s.Equal(int64(1000), *pod.RunAsUser)
	s.Equal(int64(1000), *pod.RunAsGroup)
	s.Equal(int64(1000), *pod.FSGroup)
	s.Equal(corev1.SeccompProfileTypeRuntimeDefault, pod.SeccompProfile.Type)
	container := set.Spec.Template.Spec.Containers[0].SecurityContext
	s.False(*container.AllowPrivilegeEscalation)
	s.Equal([]corev1.Capability{"ALL"}, container.Capabilities.Drop)

	var own appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{
		"podSecurityContext.runAsUser":           "null",
		"podSecurityContext.runAsGroup":          "null",
		"securityContext.readOnlyRootFilesystem": "true",
	}), "templates/statefulset.yaml"), &own)
	pod = own.Spec.Template.Spec.SecurityContext
	s.Nil(pod.RunAsUser)
	s.Nil(pod.RunAsGroup)
	s.True(*pod.RunAsNonRoot)
	s.Equal(int64(1000), *pod.FSGroup)
	container = own.Spec.Template.Spec.Containers[0].SecurityContext
	s.True(*container.ReadOnlyRootFilesystem)
	s.False(*container.AllowPrivilegeEscalation)
}

// A node drain stops one box at a time, so the others keep serving
func (s *modelServerTemplateTest) TestDisruptionBudget() {
	var set appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(nil), "templates/statefulset.yaml"), &set)
	var budget policyv1.PodDisruptionBudget
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(nil), "templates/pdb.yaml"), &budget)
	s.Equal("model-server", budget.Name)
	s.Equal(1, budget.Spec.MaxUnavailable.IntValue())
	s.Equal(set.Spec.Selector.MatchLabels, budget.Spec.Selector.MatchLabels)

	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{"podDisruptionBudget.maxUnavailable": "25%"}), "templates/pdb.yaml"), &budget)
	s.Equal("25%", budget.Spec.MaxUnavailable.String())

	_, err := helm.RenderTemplateE(s.T(), &helm.Options{SetValues: minimal(map[string]string{"podDisruptionBudget.enabled": "false"})}, s.chartPath, s.releaseName, []string{"templates/pdb.yaml"})
	s.ErrorContains(err, "could not find template")
}

func (s *modelServerTemplateTest) TestInTheReleaseNamespace() {
	options := &helm.Options{SetValues: minimal(map[string]string{
		"weights.persistence.enabled": "true",
		"autoscaling.enabled":         "true",
		"resources.requests.cpu":      "4",
		"token.value":                 "test-model-server-token",
	})}
	for _, template := range []string{"templates/configmap.yaml", "templates/statefulset.yaml", "templates/service.yaml", "templates/networkpolicy.yaml", "templates/hpa.yaml", "templates/secret.yaml", "templates/pdb.yaml"} {
		output := helm.RenderTemplate(s.T(), options, s.chartPath, s.releaseName, []string{template}, "--namespace", s.namespace)
		var object corev1.ConfigMap
		helm.UnmarshalK8SYaml(s.T(), output, &object)
		s.Equal(s.namespace, object.Namespace, template)
	}
}

func (s *modelServerTemplateTest) TestWeightsOnAClaimPerPod() {
	var set appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{
		"weights.persistence.enabled": "true",
		"replicas":                    "3",
	}), "templates/statefulset.yaml"), &set)

	// weights-<name>-<i>, one per pod, from the template
	s.Len(set.Spec.VolumeClaimTemplates, 1)
	claim := set.Spec.VolumeClaimTemplates[0]
	s.Equal("weights", claim.Name)
	// A claim template cannot change, so its labels hold no chart version
	s.Equal(set.Spec.Selector.MatchLabels, claim.Labels)
	s.NotContains(claim.Labels, "helm.sh/chart")
	s.Equal([]corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce}, claim.Spec.AccessModes)
	s.Equal(resource.MustParse("30Gi"), claim.Spec.Resources.Requests[corev1.ResourceStorage])
	s.Nil(claim.Spec.StorageClassName)
	s.Empty(set.Spec.Template.Spec.Volumes)
	s.Equal("weights", set.Spec.Template.Spec.Containers[0].VolumeMounts[0].Name)

	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{
		"weights.persistence.enabled":      "true",
		"weights.persistence.storageClass": "premium-rwo",
	}), "templates/statefulset.yaml"), &set)
	s.Equal("premium-rwo", *set.Spec.VolumeClaimTemplates[0].Spec.StorageClassName)

	// An existing claim, for one pod
	existing := minimal(map[string]string{
		"weights.persistence.enabled":       "true",
		"weights.persistence.existingClaim": "shared-weights",
	})
	var one appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(existing, "templates/statefulset.yaml"), &one)
	s.Equal("shared-weights", one.Spec.Template.Spec.Volumes[0].PersistentVolumeClaim.ClaimName)
	s.Empty(one.Spec.VolumeClaimTemplates)

	// A ReadWriteOnce claim cannot be shared
	existing["replicas"] = "2"
	_, err := helm.RenderTemplateE(s.T(), &helm.Options{SetValues: existing}, s.chartPath, s.releaseName, []string{})
	s.ErrorContains(err, "weights.persistence.existingClaim takes one pod")

	// Nor shared by the pods an autoscaler may start
	existing["replicas"] = "1"
	existing["autoscaling.enabled"] = "true"
	existing["autoscaling.maxReplicas"] = "2"
	_, err = helm.RenderTemplateE(s.T(), &helm.Options{SetValues: existing}, s.chartPath, s.releaseName, []string{})
	s.ErrorContains(err, "weights.persistence.existingClaim takes one pod")
}

// Autoscaled, the HorizontalPodAutoscaler owns the pod count, and every pod
// it may start has its Service ready
func (s *modelServerTemplateTest) TestAutoscaling() {
	values := minimal(map[string]string{
		"autoscaling.enabled":     "true",
		"autoscaling.minReplicas": "2",
		"autoscaling.maxReplicas": "5",
		"replicas":                "1",
		"resources.requests.cpu":  "4",
	})
	var set appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(values, "templates/statefulset.yaml"), &set)
	s.Nil(set.Spec.Replicas)
	s.Len(s.services(values), 5+1)

	var hpa autoscalingv2.HorizontalPodAutoscaler
	helm.UnmarshalK8SYaml(s.T(), s.render(values, "templates/hpa.yaml"), &hpa)
	s.Equal("StatefulSet", hpa.Spec.ScaleTargetRef.Kind)
	s.Equal(set.Name, hpa.Spec.ScaleTargetRef.Name)
	s.Equal(int32(2), *hpa.Spec.MinReplicas)
	s.Equal(int32(5), hpa.Spec.MaxReplicas)
	s.Equal(corev1.ResourceCPU, hpa.Spec.Metrics[0].Resource.Name)
	s.Equal(int32(70), *hpa.Spec.Metrics[0].Resource.Target.AverageUtilization)

	// The default CPU target needs a CPU request to measure against
	noRequest := minimal(map[string]string{"autoscaling.enabled": "true"})
	_, err := helm.RenderTemplateE(s.T(), &helm.Options{SetValues: noRequest}, s.chartPath, s.releaseName, []string{})
	s.ErrorContains(err, "autoscaling.targetCPUUtilizationPercentage needs a CPU request")

	// Metrics of its own replace CPU, and need no CPU request
	custom := &helm.Options{SetValues: noRequest, SetJsonValues: map[string]string{
		"autoscaling.metrics": `[{"type":"Pods","pods":{"metric":{"name":"busy_runs"},"target":{"type":"AverageValue","averageValue":"2"}}}]`,
	}}
	var own autoscalingv2.HorizontalPodAutoscaler
	helm.UnmarshalK8SYaml(s.T(), helm.RenderTemplate(s.T(), custom, s.chartPath, s.releaseName, []string{"templates/hpa.yaml"}), &own)
	s.Len(own.Spec.Metrics, 1)
	s.Equal("busy_runs", own.Spec.Metrics[0].Pods.Metric.Name)

	// Off, none is rendered
	_, err = helm.RenderTemplateE(s.T(), &helm.Options{SetValues: minimal(nil)}, s.chartPath, s.releaseName, []string{"templates/hpa.yaml"})
	s.ErrorContains(err, "could not find template")

	// Not a load balancer per pod it may start
	lb := minimal(map[string]string{
		"autoscaling.enabled":                 "true",
		"resources.requests.cpu":              "4",
		"service.type":                        "LoadBalancer",
		"token.value":                         "test-model-server-token",
		"service.loadBalancerSourceRanges[0]": "10.0.0.0/8",
	})
	_, err = helm.RenderTemplateE(s.T(), &helm.Options{SetValues: lb}, s.chartPath, s.releaseName, []string{})
	s.ErrorContains(err, "autoscaling with a LoadBalancer")

	// A range the autoscaler cannot keep
	values["autoscaling.maxReplicas"] = "1"
	_, err = helm.RenderTemplateE(s.T(), &helm.Options{SetValues: values}, s.chartPath, s.releaseName, []string{})
	s.ErrorContains(err, "autoscaling.maxReplicas must be at least autoscaling.minReplicas")
}

// A stopping pod finishes its runs, and leaves DNS before it stops serving
func (s *modelServerTemplateTest) TestDrain() {
	var set appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(nil), "templates/statefulset.yaml"), &set)
	s.Equal(int64(600), *set.Spec.Template.Spec.TerminationGracePeriodSeconds)
	s.Equal(int64(45), set.Spec.Template.Spec.Containers[0].Lifecycle.PreStop.Sleep.Seconds)

	var immediate appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{"drain.preStopSeconds": "0"}), "templates/statefulset.yaml"), &immediate)
	s.Nil(immediate.Spec.Template.Spec.Containers[0].Lifecycle)
}

// Each pod is a box with its own Service
func (s *modelServerTemplateTest) TestOneServicePerPod() {
	for _, replicas := range []int{1, 3} {
		var set appsv1.StatefulSet
		values := minimal(map[string]string{"replicas": strconv.Itoa(replicas)})
		helm.UnmarshalK8SYaml(s.T(), s.render(values, "templates/statefulset.yaml"), &set)
		s.Equal(int32(replicas), *set.Spec.Replicas)

		services := s.services(values)
		s.Len(services, replicas+1)
		headless := services[0]
		s.Equal("model-server-headless", headless.Name)
		s.Equal(corev1.ClusterIPNone, headless.Spec.ClusterIP)
		s.Equal(set.Spec.ServiceName, headless.Name)
		s.Equal(set.Spec.Selector.MatchLabels, headless.Spec.Selector)
		for i, service := range services[1:] {
			name := "model-server-" + strconv.Itoa(i)
			s.Equal(name, service.Name)
			s.Equal(name, service.Spec.Selector["statefulset.kubernetes.io/pod-name"])
			s.Equal("model-server", service.Spec.Selector["app.kubernetes.io/instance"])
			s.Equal(int32(8080), service.Spec.Ports[0].Port)
			s.Equal(corev1.ServiceTypeClusterIP, service.Spec.Type)
		}

		// The NetworkPolicy covers every pod
		var policy networkingv1.NetworkPolicy
		helm.UnmarshalK8SYaml(s.T(), s.render(values, "templates/networkpolicy.yaml"), &policy)
		s.Equal(set.Spec.Selector.MatchLabels, policy.Spec.PodSelector.MatchLabels)
		for key, value := range policy.Spec.PodSelector.MatchLabels {
			s.Equal(value, set.Spec.Template.Labels[key], key)
		}
	}

	// Room for the pod index and the revision hash in label values
	var long appsv1.StatefulSet
	options := &helm.Options{SetValues: minimal(map[string]string{"nameOverride": strings.Repeat("a", 70)})}
	helm.UnmarshalK8SYaml(s.T(), helm.RenderTemplate(s.T(), options, s.chartPath, s.releaseName, []string{"templates/statefulset.yaml"}), &long)
	s.Len(long.Name, 52)

	// The schema refuses no pod at all
	_, err := helm.RenderTemplateE(s.T(), &helm.Options{SetValues: minimal(map[string]string{"replicas": "0"})}, s.chartPath, s.releaseName, []string{})
	s.ErrorContains(err, "/replicas")
	s.ErrorContains(err, "minimum")
}

// nameOverride names every object, including the ones the inference chart
// finds by name: the per-pod Services, the headless Service and the token
// Secret
func (s *modelServerTemplateTest) TestNameOverrideNamesEveryObject() {
	values := minimal(map[string]string{
		"nameOverride":            "boxes",
		"replicas":                "2",
		"token.value":             "test-model-server-token",
		"autoscaling.enabled":     "true",
		"autoscaling.maxReplicas": "2",
		"resources.requests.cpu":  "4",
	})

	var set appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(values, "templates/statefulset.yaml"), &set)
	s.Equal("boxes", set.Name)
	s.Equal("boxes-headless", set.Spec.ServiceName)
	container := set.Spec.Template.Spec.Containers[0]
	s.Equal("boxes", container.EnvFrom[0].ConfigMapRef.Name)
	s.Equal("boxes-token", container.Env[0].ValueFrom.SecretKeyRef.Name)

	var names []string
	for _, service := range s.services(values) {
		names = append(names, service.Name)
	}
	s.Equal([]string{"boxes-headless", "boxes-0", "boxes-1"}, names)

	var configMap corev1.ConfigMap
	helm.UnmarshalK8SYaml(s.T(), s.render(values, "templates/configmap.yaml"), &configMap)
	s.Equal("boxes", configMap.Name)
	var secret corev1.Secret
	helm.UnmarshalK8SYaml(s.T(), s.render(values, "templates/secret.yaml"), &secret)
	s.Equal("boxes-token", secret.Name)
	var hpa autoscalingv2.HorizontalPodAutoscaler
	helm.UnmarshalK8SYaml(s.T(), s.render(values, "templates/hpa.yaml"), &hpa)
	s.Equal("boxes", hpa.Name)
	s.Equal("boxes", hpa.Spec.ScaleTargetRef.Name)
}

func (s *modelServerTemplateTest) TestReachableFromAnotherCluster() {
	// A load balancer per pod
	services := s.services(minimal(map[string]string{
		"replicas":                            "2",
		"service.type":                        "LoadBalancer",
		"token.value":                         "test-model-server-token",
		"service.loadBalancerSourceRanges[0]": "10.68.0.0/17",
		"service.annotations.networking\\.gke\\.io/load-balancer-type": "Internal",
	}))
	s.Len(services, 3)
	// The headless Service is in-cluster only
	s.Equal(corev1.ClusterIPNone, services[0].Spec.ClusterIP)
	s.Empty(services[0].Spec.Type)
	for i, service := range services[1:] {
		s.Equal(corev1.ServiceTypeLoadBalancer, service.Spec.Type)
		s.Equal([]string{"10.68.0.0/17"}, service.Spec.LoadBalancerSourceRanges)
		s.Equal("Internal", service.Annotations["networking.gke.io/load-balancer-type"])
		s.Equal("model-server-"+strconv.Itoa(i), service.Spec.Selector["statefulset.kubernetes.io/pod-name"])
		s.Equal(corev1.ServiceExternalTrafficPolicyLocal, service.Spec.ExternalTrafficPolicy)
	}

	// The NetworkPolicy admits the same ranges, or the callers it is for
	// would be dropped
	var policy networkingv1.NetworkPolicy
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{
		"service.type":                        "LoadBalancer",
		"token.value":                         "test-model-server-token",
		"service.loadBalancerSourceRanges[0]": "10.68.0.0/17",
	}), "templates/networkpolicy.yaml"), &policy)
	peers := policy.Spec.Ingress[0].From
	s.Len(peers, 2)
	s.Equal("inference", peers[0].PodSelector.MatchLabels["app"])
	s.Equal("10.68.0.0/17", peers[1].IPBlock.CIDR)

	// Load balancer callers only
	only := &helm.Options{
		SetValues: minimal(map[string]string{
			"service.type":                        "LoadBalancer",
			"token.value":                         "test-model-server-token",
			"service.loadBalancerSourceRanges[0]": "10.68.0.0/17",
		}),
		SetJsonValues: map[string]string{"networkPolicy.from": "[]"},
	}
	helm.UnmarshalK8SYaml(s.T(), helm.RenderTemplate(s.T(), only, s.chartPath, s.releaseName, []string{"templates/networkpolicy.yaml"}), &policy)
	s.Len(policy.Spec.Ingress[0].From, 1)
	s.Equal("10.68.0.0/17", policy.Spec.Ingress[0].From[0].IPBlock.CIDR)
}

func (s *modelServerTemplateTest) TestOnlyInClusterByDefault() {
	service := s.services(minimal(map[string]string{
		"service.loadBalancerSourceRanges[0]": "10.68.0.0/17",
	}))[1]

	s.Equal(corev1.ServiceTypeClusterIP, service.Spec.Type)
	// The port the inference service's URL names
	s.Equal(int32(8080), service.Spec.Ports[0].Port)
	s.Equal("http", service.Spec.Ports[0].TargetPort.StrVal)
	s.Empty(service.Spec.LoadBalancerSourceRanges)
	s.Empty(service.Spec.ExternalTrafficPolicy)

	var policy networkingv1.NetworkPolicy
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{
		"service.loadBalancerSourceRanges[0]": "10.68.0.0/17",
	}), "templates/networkpolicy.yaml"), &policy)
	s.Len(policy.Spec.Ingress[0].From, 1)
}

func (s *modelServerTemplateTest) TestOnlyInferenceMayCall() {
	var policy networkingv1.NetworkPolicy
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(nil), "templates/networkpolicy.yaml"), &policy)

	s.Equal("model-server", policy.Spec.PodSelector.MatchLabels["app.kubernetes.io/instance"])
	s.Equal("inference", policy.Spec.Ingress[0].From[0].PodSelector.MatchLabels["app"])
	s.Equal(int32(8080), policy.Spec.Ingress[0].Ports[0].Port.IntVal)

	// Off, with a token
	_, err := helm.RenderTemplateE(s.T(), &helm.Options{SetValues: minimal(map[string]string{"networkPolicy.enabled": "false", "token.value": "test-model-server-token"})}, s.chartPath, s.releaseName, []string{"templates/networkpolicy.yaml"})
	s.ErrorContains(err, "could not find template templates/networkpolicy.yaml in chart")

	// Not without one, which would leave the box open to every pod
	_, err = helm.RenderTemplateE(s.T(), &helm.Options{SetValues: minimal(map[string]string{"networkPolicy.enabled": "false"})}, s.chartPath, s.releaseName, []string{})
	s.ErrorContains(err, "Turning off networkPolicy needs a token")
}

func (s *modelServerTemplateTest) TestRollsWhenTheSettingsChange() {
	checksum := func(values map[string]string) string {
		var deployment appsv1.StatefulSet
		helm.UnmarshalK8SYaml(s.T(), s.render(values, "templates/statefulset.yaml"), &deployment)
		return deployment.Spec.Template.Annotations["checksum/config"]
	}

	s.NotEqual(checksum(minimal(nil)), checksum(minimal(map[string]string{"preload[1]": "qwen3-vl-embedding-2b-torch"})))
	s.NotEqual(checksum(minimal(nil)), checksum(minimal(map[string]string{"gpu.enabled": "true"})))
	s.Equal(checksum(minimal(nil)), checksum(minimal(map[string]string{"gpu.count": "2"})))

	// The ConfigMap's labels, which carry the chart version and the release,
	// restart nothing
	var other appsv1.StatefulSet
	output := helm.RenderTemplate(s.T(), &helm.Options{SetValues: minimal(nil)}, s.chartPath, "other-release", []string{"templates/statefulset.yaml"})
	helm.UnmarshalK8SYaml(s.T(), output, &other)
	s.Equal(checksum(minimal(nil)), other.Spec.Template.Annotations["checksum/config"])

	// Nor does a new chart version: the pods carry none
	s.NotContains(other.Spec.Template.Labels, "helm.sh/chart")
	s.Equal(other.Spec.Selector.MatchLabels, other.Spec.Template.Labels)
}

// An optional bearer token, from a Secret
func (s *modelServerTemplateTest) TestOptionalToken() {
	tokenOf := func(values map[string]string) *corev1.EnvVar {
		var set appsv1.StatefulSet
		helm.UnmarshalK8SYaml(s.T(), s.render(minimal(values), "templates/statefulset.yaml"), &set)
		for _, variable := range set.Spec.Template.Spec.Containers[0].Env {
			if variable.Name == "MODEL_SERVER_TOKEN" {
				return &variable
			}
		}
		return nil
	}

	// None by default, and no Secret
	s.Nil(tokenOf(nil))
	_, err := helm.RenderTemplateE(s.T(), &helm.Options{SetValues: minimal(nil)}, s.chartPath, s.releaseName, []string{"templates/secret.yaml"})
	s.ErrorContains(err, "could not find template templates/secret.yaml in chart")

	// From a value: the chart's Secret
	var secret corev1.Secret
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{"token.value": "test-model-server-token"}), "templates/secret.yaml"), &secret)
	s.Equal("model-server-token", secret.Name)
	s.Equal("test-model-server-token", secret.StringData["token"])
	token := tokenOf(map[string]string{"token.value": "test-model-server-token"})
	s.Equal("model-server-token", token.ValueFrom.SecretKeyRef.Name)
	s.Equal("token", token.ValueFrom.SecretKeyRef.Key)

	// A token of digits, which --set reads as a number, stays the same text
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{"token.value": "123456"}), "templates/secret.yaml"), &secret)
	s.Equal("123456", secret.StringData["token"])

	// From your own Secret, which the chart does not create
	token = tokenOf(map[string]string{"token.secretName": "mine", "token.value": "ignored-value"})
	s.Equal("mine", token.ValueFrom.SecretKeyRef.Name)
	_, err = helm.RenderTemplateE(s.T(), &helm.Options{SetValues: minimal(map[string]string{"token.secretName": "mine", "token.value": "ignored-value"})}, s.chartPath, s.releaseName, []string{"templates/secret.yaml"})
	s.ErrorContains(err, "could not find template templates/secret.yaml in chart")

	// A new token restarts the pods, which read it at start only
	checksum := func(values map[string]string) string {
		var set appsv1.StatefulSet
		helm.UnmarshalK8SYaml(s.T(), s.render(minimal(values), "templates/statefulset.yaml"), &set)
		return set.Spec.Template.Annotations["checksum/token"]
	}
	s.NotEqual(checksum(map[string]string{"token.value": "a"}), checksum(map[string]string{"token.value": "b"}))
	// A value your own Secret overrides changes nothing, so restarts nothing
	s.Empty(checksum(map[string]string{"token.secretName": "mine", "token.value": "ignored-value"}))

	// The probes stay open: no credential on them
	var set appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(map[string]string{"token.value": "a"}), "templates/statefulset.yaml"), &set)
	container := set.Spec.Template.Spec.Containers[0]
	s.Equal("/healthz", container.LivenessProbe.HTTPGet.Path)
	s.Empty(container.LivenessProbe.HTTPGet.HTTPHeaders)
	s.Equal("/readyz", container.ReadinessProbe.HTTPGet.Path)
	s.Empty(container.ReadinessProbe.HTTPGet.HTTPHeaders)
}

// A busy box gets time to answer, so it is not restarted or dropped from its
// Service mid-run
func (s *modelServerTemplateTest) TestProbesWaitForABusyBox() {
	var set appsv1.StatefulSet
	helm.UnmarshalK8SYaml(s.T(), s.render(minimal(nil), "templates/statefulset.yaml"), &set)
	container := set.Spec.Template.Spec.Containers[0]

	s.Equal(int32(10), container.StartupProbe.PeriodSeconds)
	s.Equal(int32(5), container.StartupProbe.TimeoutSeconds)
	s.Equal(int32(90), container.StartupProbe.FailureThreshold)
	s.Equal(int32(30), container.LivenessProbe.PeriodSeconds)
	s.Equal(int32(5), container.LivenessProbe.TimeoutSeconds)
	s.Equal(int32(3), container.LivenessProbe.FailureThreshold)
	s.Equal(int32(10), container.ReadinessProbe.PeriodSeconds)
	s.Equal(int32(5), container.ReadinessProbe.TimeoutSeconds)
	s.Equal(int32(3), container.ReadinessProbe.FailureThreshold)
}
