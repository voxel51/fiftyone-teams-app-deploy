# fiftyone-model-server

<!-- markdownlint-disable-next-line line-length -->
![Version: 0.1.0](https://img.shields.io/badge/Version-0.1.0-informational?style=flat-square) ![Type: application](https://img.shields.io/badge/Type-application-informational?style=flat-square)

The FiftyOne model server: the GPU boxes the FiftyOne inference service
sends embeddings, predictions and segmentation to. One pod is one box, in
the same cluster as FiftyOne Enterprise or in a separate GPU cluster.
Preview: the image is not published yet.

The FiftyOne inference service routes embeddings, predictions
and segmentation to model servers.
This chart deploys them,
one box per pod.
The inference service reaches a box only by URL,
so a box can run in a separate GPU cluster.

## What to know before installing

- **The model server checks no token by default.**
  To require one, set either:
  - `token.value`
  - `token.secretName`, for your own Secret with the key `token`

  Every call then needs `Authorization: Bearer <token>`,
  except the probes (`/healthz` and `/readyz`).
  This includes `/metrics`,
  so anything that scrapes it must send the token.
  Give the same Secret to the fiftyone-inference chart
  in `modelServer.tokenSecret`,
  and it sends the token for you.

  To change the token, change the Secret.
  Then restart the model servers and the inference service.
  Both read the token only at start.
  A change to `token.value` restarts only the model servers.

  The chart refuses `networkPolicy.enabled: false` without a token.
  If your cluster doesn't enforce NetworkPolicies,
  set a token.

  With or without a token,
  only the inference service should reach the model server:
  - **Same cluster.**
    The default NetworkPolicy admits only pods labeled `app: inference`
    in this namespace.
    For an inference service in another namespace,
    add a `namespaceSelector` to the peer in `networkPolicy.from`.
  - **Another cluster.**
    Set `service.type: LoadBalancer`
    and set `service.loadBalancerSourceRanges`
    to the calling cluster's pod range.
    A LoadBalancer also needs a token,
    or the chart refuses to render.
    The model server serves plain HTTP,
    so the token crosses the network unencrypted.
    Keep the load balancer internal,
    or put a TLS proxy or service mesh in front of it.
    Add your cloud's annotation for an internal load balancer.
    Each pod gets its own load balancer.
    The NetworkPolicy then admits those ranges too.
    Set `service.externalTrafficPolicy: Local`
    so the NetworkPolicy sees the caller's real address.
- **One box per pod.**
  `replicas` sets how many pods run
  (default 1).
  The inference service limits how many video runs each box takes,
  and it keeps a run on the box that started it.
  So pods don't share one URL.
  Each pod has its own Service, `<name>-<i>`,
  with `i` counting from 0.
  `<name>` is the release name or `nameOverride`.
  For example, release `model-server` with `replicas: 3` gives
  `http://model-server-0:8080`,
  `http://model-server-1:8080`
  and `http://model-server-2:8080`.
  List them all in the fiftyone-inference chart
  with `modelServer.replicas` or `modelServer.urls`.
  `replicas` doesn't autoscale pods.
  To autoscale, see [Autoscaling](#autoscaling).
- **You must set `preload`.**
  The pod reports Ready only after a model loads.
  Nothing answers until preload finishes,
  so the first start includes downloading the weights.
- **Preload the models your users call.**
  A model that isn't in `preload` loads on its first call.
  On CPU, that can take longer than the App waits,
  so the first call fails and the next one works.
  For example, preload SAM2 if your users click to segment.
- **Weights.**
  By default, the weights go to an `emptyDir`:
  - A new pod downloads them again.
  - They count toward the pod's ephemeral storage,
    so request enough of it.
    GKE Autopilot gives 1Gi otherwise.

  To keep the weights on a claim instead,
  set `weights.persistence.enabled`.
  Each pod gets one claim,
  `weights-<name>-<i>`:
  - When you scale in,
    the claims of the removed pods stay.
    When you scale out again,
    new pods reuse them.
    Delete a claim yourself once you no longer need it.
  - `helm uninstall` keeps the claims too,
    and a reinstall uses them again.
  - `weights.persistence.existingClaim` supports one pod only,
    because pods can't share a ReadWriteOnce claim.
  - After install,
    you can't change `weights.persistence.size` or `storageClass`.
    You also can't add or remove the claim per pod,
    which `enabled` and `existingClaim` turn on and off.
    Swapping one `existingClaim` for another works.
    To make the other changes, run
    `kubectl delete statefulset <name> --cascade=orphan`,
    then upgrade.
    Existing claims keep their old size until you resize them yourself.
- **Not root.**
  By default, the pods run as user and group 1000,
  with no privilege escalation and no Linux capabilities,
  whatever user the image names.
  `fsGroup: 1000` lets them write the weights volume.
  Your `podSecurityContext` and `securityContext` values
  merge into these defaults.
  To drop a default, set it to `null`,
  such as `runAsUser` on a platform that assigns its own UID.
- **GPU.**
  `gpu.enabled` requests `gpu.count` GPUs.
  Use `nodeSelector` and `tolerations` to place pods on your GPU nodes.
  On GKE Autopilot with a compute class,
  set only the `cloud.google.com/compute-class` node selector,
  not a `cloud.google.com/gke-accelerator` one.
  On any cluster, `gpu.enabled` sets `LD_LIBRARY_PATH`
  to `/usr/local/nvidia/lib64`, where GKE mounts the NVIDIA driver.
  It replaces any `LD_LIBRARY_PATH` the image sets.
  To use another path, set `env.LD_LIBRARY_PATH`.
  To drop it, set it to `null`.
  Small models such as SigLIP work on CPU.
  SAM2 and video models are too slow on CPU
  for the inference service's timeouts.

## Install

```shell
helm install model-server ./helm/fiftyone-model-server \
  --namespace fiftyone-teams \
  --set image.repository=<repository> \
  --set image.tag=<tag> \
  --set 'preload[0]=siglip-base-patch16-224-torch'
```

## Autoscaling

Set `autoscaling.enabled`
to let a HorizontalPodAutoscaler set the number of pods.
It keeps the count between `autoscaling.minReplicas`
and `autoscaling.maxReplicas`.
By default, it scales on CPU use,
so set a CPU request in `resources`.
Without one, the chart refuses to render.
To scale on other metrics, set `autoscaling.metrics`.

Point the inference chart at the pods by DNS
with `modelServer.dns`.
The inference service resolves the headless Service `<name>-headless`,
which lists the ready pods.
New pods join its pool and stopping pods leave it,
with no change to its values.

When a pod stops,
because it scaled in or got replaced:

1. It waits `drain.preStopSeconds`
   while callers stop sending it new work.
1. It finishes its current work,
   for up to `drain.terminationGracePeriodSeconds`.

Turning on `autoscaling.enabled`
for a release that ran with `replicas`
stops every pod but the first.
The upgrade removes the StatefulSet's replica count,
which then defaults to 1.
The other pods drain and restart,
and their models load again.
Set `autoscaling.minReplicas` to at least the old `replicas`
to bring them back as soon as they stop,
rather than when load calls for them.
Upgrade at a quiet time.

Rollouts replace one pod at a time,
and each pod waits for its runs.
So give `helm upgrade --wait` a longer `--timeout`
than its default 5 minutes.

## Serve another zoo model

The image declares the models it ships with.
To serve another zoo model:

1. Declare it in `declarations`.
1. If you set `allowedModels`, add it there too.
   A model left out of that list drops out of the catalog.

The inference service adds the model to its catalog within about a minute,
and the App lists it.
You don't need to rebuild the image.
This example adds CLIP as an embedding model
next to the image's models:

```yaml
allowedModels:
  - clip-vit-base32-torch
  - qwen3-vl-embedding-2b-torch
  - segment-anything-2-hiera-large-image-torch
  - segment-anything-2-hiera-large-video-torch
  - siglip-base-patch16-224-torch
declarations:
  - name: clip-vit-base32-torch
    tasks: [embedding, prediction]
    dimensions: 512
    maxMediaPerRequest: 32
    supportsText: true
    supportsLogits: true
    modelKwargs: [classes, text_prompt]
    tags: [embeddings, zero-shot]
```

This works for zoo models that meet both conditions:

- The model server runs the model's task:
  embedding, prediction or propagation.
- The image contains the model's packages.

The model server won't start
if a name isn't in the zoo
or a task isn't one it runs.

## Requirements

Kubernetes: `>=1.31-0`

## Values

<!-- markdownlint-disable MD060 -->

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| affinity | object | `{}` | Affinity. |
| allowedMediaPrefixes | list | `[]` | The only media locations this box fetches from, as scheme and host prefixes such as `gs://my-bucket`. Empty means any URL, including internal addresses. |
| allowedModelKwargs | list | `[]` | The only model arguments this box passes to the zoo loader. Empty means any. Set it when anything besides the inference service can reach the box, because some loader arguments are filesystem paths. |
| allowedModels | list | `[]` | The only models this box serves. Empty means any zoo model, which lets a caller fill the disk with weights. Set it to the models that the inference service declares for this box. |
| automountServiceAccountToken | bool | `false` | Mount the service account token. The model server calls no Kubernetes API, so this is off by default. |
| autoscaling.enabled | bool | `false` | Scale the pods with a HorizontalPodAutoscaler instead of `replicas`. Have the inference chart find them by DNS, with `modelServer.dns`, so boxes join and leave its pool as they start and stop. |
| autoscaling.maxReplicas | int | `4` | Maximum number of pods. The chart creates a Service `<name>-<i>` for each one, ready for when its pod starts. |
| autoscaling.metrics | list | `[]` | Metrics to scale on instead, in the format of the HorizontalPodAutoscaler's `metrics` field (autoscaling/v2). Pod or external metrics, such as GPU use, need a metrics adapter in the cluster. |
| autoscaling.minReplicas | int | `1` | Minimum number of pods. |
| autoscaling.targetCPUUtilizationPercentage | int | `70` | Target average CPU use across pods, as a percent of each pod's CPU request. Set a CPU request in `resources` to use it. The autoscaler uses this target when `metrics` is empty. |
| declarations | list | `[]` | Zoo models the image doesn't declare, with the fields of the model server's `catalog.py`, such as `name` and `tasks`. The inference service adds them to its catalog and the App lists them, with no image rebuild. A declaration with a built-in model's name replaces that model. When you set `allowedModels`, add each model there too. See the README for an example. |
| drain.preStopSeconds | int | `45` | Seconds a stopping pod keeps serving before it stops taking new connections. This gives callers that find boxes by DNS time to stop sending it new work. Set it longer than the inference service's DNS refresh (10 s) plus the cluster DNS cache (often 30 s). |
| drain.terminationGracePeriodSeconds | int | `600` | Seconds a stopping pod gets to finish its running work, including video propagations, before Kubernetes stops it. It counts from the start of `preStopSeconds`, so it must be longer. |
| env | object | `{"FIFTYONE_SAM2_FEATURE_CACHE_SIZE":"16","FIFTYONE_SAM2_LAZY_FRAMES":"1","FIFTYONE_SAM2_PROPAGATION_CONCURRENCY":"4","FIFTYONE_SAM2_VIDEO_CACHE_SIZE":"4"}` | Environment variables, by name. The defaults are the SAM2 video settings of the SaaS boxes. They decode frames on demand instead of the whole clip, and size propagation and caches for a 48 GB GPU. Set a variable to `null` to remove it. The chart refuses the variables it sets from other values, such as `MODEL_SERVER_PORT` and `HF_HOME`. |
| gpu.count | int | `1` | GPUs requested when `gpu.enabled`. |
| gpu.enabled | bool | `false` | Request GPUs. When off, the box runs on CPU. CPU is enough for small models such as SigLIP, but too slow for SAM2 or video. When on, the chart also sets `LD_LIBRARY_PATH` to GKE's NVIDIA driver path, unless `env.LD_LIBRARY_PATH` is set. |
| image.pullPolicy | string | `"IfNotPresent"` | Image pull policy. |
| image.repository | string | `nil` | Container image repository. Required, because the image isn't published yet. |
| image.tag | string | `nil` | Container image tag. Required. |
| imagePullSecrets | list | `[]` | Image pull secrets for a private registry. |
| maxLoadedModels | int | `6` | Most models to keep loaded at once. The box unloads the least recently used model first. |
| nameOverride | string | `""` | Overrides the release name in every object's name. |
| networkPolicy.enabled | bool | `true` | Admit only `networkPolicy.from` to the box. Without a `token`, the model server checks no token, so the chart refuses to turn this off unless you set a token. |
| networkPolicy.from | list | `[{"podSelector":{"matchLabels":{"app":"inference"}}}]` | NetworkPolicy peers that can call the box. By default, the inference service's pods in this namespace. For an inference service in another namespace, add a `namespaceSelector` to the peer. With a LoadBalancer, the policy also admits `service.loadBalancerSourceRanges`. |
| nodeSelector | object | `{}` | Node selector, for GPU nodes for example. |
| podAnnotations | object | `{}` | Pod annotations. |
| podDisruptionBudget.enabled | bool | `true` | Limit how many pods a voluntary disruption, such as a node drain or upgrade, stops at once. Each stopped box drains, and reloads its models when it starts again. |
| podDisruptionBudget.maxUnavailable | int | `1` | Most pods a voluntary disruption stops at once, as a number or a percentage. |
| podSecurityContext | object | `{"fsGroup":1000,"runAsGroup":1000,"runAsNonRoot":true,"runAsUser":1000,"seccompProfile":{"type":"RuntimeDefault"}}` | Pod security context. [Reference][security-context]. UID/GID 1000 matches the image's base. `fsGroup` lets the pod write the weights volume. The defaults satisfy the Pod Security Standard `restricted`. Your values merge into these. To drop a default, set it to `null`. |
| preload | list | `[]` | Zoo models to load at startup. Required, because `/readyz` answers 503 until the box loads a model. With none, the pod never becomes Ready. List the models that the inference service sends to this box. |
| replicas | int | `1` | Number of model server pods. Each pod is its own box, with its own Service `<name>-<i>` at `http://<name>-<i>:8080`, where i starts at 0. Give the inference chart the same `modelServer.replicas`, or list every URL in its `modelServer.urls`. The chart ignores this with `autoscaling.enabled`. |
| resources | object | `{"limits":{},"requests":{}}` | Container resources. With `gpu.enabled`, `nvidia.com/gpu` is set to `gpu.count` in requests and limits. |
| securityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]}}` | Container security context. [Reference][container-security-context]. The defaults satisfy the Pod Security Standard `restricted`. Your values merge into these. To drop a default, set it to `null`. |
| service.annotations | object | `{}` | Service annotations, such as `networking.gke.io/load-balancer-type: Internal`. |
| service.externalTrafficPolicy | string | `"Local"` | `externalTrafficPolicy` of a LoadBalancer. `Local` keeps the caller's address, which the NetworkPolicy needs to admit callers by range. |
| service.loadBalancerSourceRanges | list | `[]` | Source ranges a LoadBalancer admits, such as the calling cluster's pod range. Without a `token`, the model server checks no token, so these ranges are its only access control. The NetworkPolicy admits the same ranges. |
| service.type | string | `"ClusterIP"` | Use `ClusterIP` for callers in this cluster. Use `LoadBalancer` for an inference service in another cluster, and set `service.loadBalancerSourceRanges` and a `token` with it. |
| serviceAccountName | string | `nil` | Service account the pod runs as. |
| startupProbe.failureThreshold | int | `90` | Startup probe attempts, 10 s apart. The box doesn't listen until it downloads and loads `preload`, so the default allows 15 minutes. |
| token.secretName | string | `""` | Existing Secret that contains a bearer token under the key `token`. With a token, every call except `/healthz` and `/readyz` needs `Authorization: Bearer <token>`, including `/metrics`. Give the same Secret to the fiftyone-inference chart in `modelServer.tokenSecret`. |
| token.value | string | `""` | The token. When `token.secretName` is empty, the chart creates the Secret `<name>-token` from it. If both are empty, the box checks no token. |
| tolerations | list | `[]` | Tolerations, for tainted GPU nodes for example. |
| weights.persistence.enabled | bool | `false` | Keep downloaded weights on a PersistentVolumeClaim per pod. Then a restart doesn't download them again, and they don't fill the node's disk. When off, the chart uses an emptyDir. |
| weights.persistence.existingClaim | string | `nil` | Existing claim to use instead of a claim per pod. Needs `enabled`. Use it only with `replicas: 1`, because pods can't share a ReadWriteOnce claim. |
| weights.persistence.size | string | `"30Gi"` | Size of the created claim. |
| weights.persistence.storageClass | string | `nil` | Storage class of the created claim. Empty uses the cluster default. |
| weights.sizeLimit | string | `nil` | emptyDir size limit, when persistence is off. |

<!-- markdownlint-enable MD060 -->

<!-- Reference Links -->
[container-security-context]: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/#set-the-security-context-for-a-container
[security-context]: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
