<!-- markdownlint-disable no-inline-html line-length -->
<!-- markdownlint-disable-next-line first-line-heading -->
<div align="center">
<p align="center">

<img alt="Voxel51 Logo" src="https://user-images.githubusercontent.com/25985824/106288517-2422e000-6216-11eb-871d-26ad2e7b1e59.png" height="55px"> &nbsp;
<img alt="Voxel51 FiftyOne" src="https://user-images.githubusercontent.com/25985824/106288518-24bb7680-6216-11eb-8f10-60052c519586.png" height="50px">

</p>
</div>
<!-- markdownlint-enable no-inline-html line-length -->

---

# fiftyone-teams-app

<!-- markdownlint-disable line-length -->
![Version: 2.27.1](https://img.shields.io/badge/Version-2.27.1-informational?style=flat-square) ![Type: application](https://img.shields.io/badge/Type-application-informational?style=flat-square) ![AppVersion: v2.27.1](https://img.shields.io/badge/AppVersion-v2.27.1-informational?style=flat-square)

FiftyOne Enterprise is the enterprise version of the open source [FiftyOne](https://github.com/voxel51/fiftyone) project.
The FiftyOne Enterprise Helm chart is the recommended way to install and configure FiftyOne Enterprise on Kubernetes.

<!-- markdownlint-enable line-length -->

This page assumes general knowledge of FiftyOne Enterprise and how to use it.
Please contact Voxel51 for more information regarding FiftyOne Enterprise.

## Important

### Version 2.25+

#### Activity Core

Activity Core is the basis for activity tracking across FiftyOne Enterprise
2.25+. It records operator runs, annotation and review decisions, and
sample/label mutations, and rolls them up into the data that the features
built on it read — annotation metrics, the Audit Log, the Jobs pages, and
more to come.

Activity Core is on by default. The chart renders the activity workers and
a queue Redis, and tells the existing workloads to emit. To turn it off,
set both
`activitySettings.enabled` (the producer env and worker `Deployment`s) and
`fiftyoneMq.enabled` (the queue Redis carrying events between them) to
`false`. Turning off only the queue fails the render.

The bundled queue Redis claims a `PersistentVolumeClaim` by default, so a
default `StorageClass` is required unless you disable persistence or supply
your own claim.
Please refer to

- [upgrade documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/upgrading.md#fiftyone-enterprise-v225-activity-core)
  for what changes on upgrade, cluster requirements, and resource impact
- [configuring activity core](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/configuring-activity-core.md)
  for full details, including external Redis and multi-organization
  deployments

### Version 2.23+

#### Service Orchestrators and Auto-registration

FiftyOne Enterprise 2.23+ introduces service orchestrators: delegated-operator
workers that host long-lived services (always-on model servers)
rather than tasks that exit.
Two builtin services (requiring GPU(s)) are provided:
`annotation-ai` (SAM2) and `agentic-labeler` (few-shot VLM labeling).

- Orchestrators (`delegatedOperatorJobTemplates.jobs.*` and
  `delegatedOperatorJobTemplates.serviceOrchestrators.*`) are automatically
  registered and are available within the FiftyOne Enterprise UI under
  *Settings* -> *Orchestrators*.
  - Registration is triggered via Helm hooks (`post-install` and `post-upgrade`).
    Every `helm install` or `helm upgrade` runs a job that connects to MongoDB
    (with the deployment's existing secrets) and registers the orchestrators.
    - This replaces the previously required
      [manual registration process](../../docs/orchestrators/configuring-kubernetes-orchestrator.md).
- The chart provides two service orchestrators
  (`cpuServiceOrc` and `gpuServiceOrc`), both registered by default,
  so both builtin services appear under *Settings* -> *Services*.
  - Both services are created stopped and neither starts on its own.

On clusters without GPU nodes, disable the GPU orchestrator.
Please refer to

- [upgrade documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/upgrading.md#fiftyone-enterprise-v223-service-orchestrators-and-auto-registration)
  for what changes on upgrade
- [configuring service orchestrators](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/docs/configuring-service-orchestrator.md)
  for GPU requirements and accelerator sizing

### Version 2.22+

#### Multimodal Datasets

FiftyOne Enterprise 2.22+ introduces multimodal dataset support, storing large
modalities as Parquet-backed Iceberg tables rather than as fields on the sample
document, ingested and compacted by a background delegated-operator pipeline.

This requires the `VFF_MULTIMODAL` feature flag on several components, along
with additional `ephemeral-storage` for delegated-operator workloads and
additional memory for `fiftyone-app`.
Please refer to the
[upgrade documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/upgrading.md#fiftyone-enterprise-v222-multimodal-datasets)
for the required configuration, and
[configuring multimodal datasets](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/configuring-multimodal.md)
for full details.

### Version 2.19+

#### Telemetry Sidecars

FiftyOne Enterprise 2.19+ adds observability features viewable by admins
directly in the FiftyOne UI.
These are powered by a `telemetry-sidecar` container injected into the
`teams-api`, `fiftyone-app`, `teams-plugins`, and delegated-operator workloads,
plus an in-cluster Redis `Deployment` and `Service` that buffers the streamed
metrics and logs.

Telemetry is enabled by default and increases the resources a default deploy
requires by roughly `850m` CPU and `2Gi` memory.
Please refer to the
[upgrade documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/upgrading.md#fiftyone-enterprise-v219-telemetry-sidecars)
for the resource impact, cluster requirements, pointing at an external Redis,
and how to opt out.

### Version 2.16+

#### Additional Cloud Credential HTTP Endpoints

FiftyOne Enterprise 2.16+ introduces new routes for the `teams-api`.
If using Path-Based routing, please see the new routes in the
[ingress documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/expose-teams-api.md#path-based-routing).

### Version 2.15+

#### Additional RPC HTTP Endpoints

FiftyOne Enterprise 2.15+ introduces new routes for the `teams-api`.
If using Path-Based routing, please see the new routes in the
[ingress documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/expose-teams-api.md#path-based-routing).

### Version 2.14+

#### RBAC Changes

FiftyOne Enterprise 2.14+ introduces custom roles and role bindings to allow the
`teams-api` deployment to create, update, and remove batch jobs and pods for
kubernetes-based
[on-demand delegated operations](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/docs/configuring-on-demand-orchestrator.md).
An additional service account is now created by the helm chart to utilize these
roles and is attached to the `teams-api` deployment object.

The
[on-demand delegated operations](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/docs/configuring-on-demand-orchestrator.md).
are currently in beta and can be used by early adopters.

#### Delegated Operator Changes

FiftyOne Enterprise 2.14+ pre-populates a `teams-do-cpu-default`
delegated operator `Deployment` by default.
Please see
[configuring delegated operations](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/configuring-delegated-operators.md).
for steps on advanced configuration and enabling it.

### Version 2.11+ On-Demand Delegated Operator Executors

FiftyOne Enterprise v2.11 introduces support for on-demand delegated operator
executors for Databricks and Anyscale. Please refer to the
[configuration documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/docs/configuring-on-demand-orchestrator.md).

### Version 2.9+ Startup Probe Changes

FiftyOne Enterprise v2.9 introduces some changes to startup probe configuration.
Please refer to the
[upgrade documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/upgrading.md#fiftyone-enterprise-v29-startup-probe-changes)
for steps on how to upgrade your startup probe configurations.

### Version 2.9+ Delegated Operator Changes

<!-- Differs from docker-compose docs -->

FiftyOne Enterprise v2.9 introduces some changes to delegated operators.
Please refer to the
[upgrade documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/upgrading.md#fiftyone-enterprise-v29-delegated-operator-changes)
for steps on how to upgrade your delegated operators.

### Version 2.9+ Installation Changes

FiftyOne Enterprise v2.9 no longer requires that operators set the
following `FIFTYONE_DATABASE_ADMIN` variable while doing an initial installation:

```yaml
# Required prior to 2.8.0
appSettings:
  env:
    FIFTYONE_DATABASE_ADMIN: true
```

### Version 2.8+ `initContainer` Changes

FiftyOne Enterprise v2.8.2 introduces changes to the default settings for each
component's `initContainers`.
They now default to a container security context that prevents privilege
escalation and runs the initialization processes as a non-root user (UID 1000),
and to small resource requests and limits (`10m` CPU and `128Mi` memory)
instead of a cluster's defaults.
Please refer to the
[upgrade documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/upgrading.md#fiftyone-enterprise-v28-initcontainer-changes)
for the new default values.

### Version 2.7+ Delegated Operator Changes

FiftyOne Enterprise v2.7 introduces some changes to delegated operators.
Please refer to the
[upgrade documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/upgrading.md#fiftyone-enterprise-v27-delegated-operator-changes)
for steps on how to upgrade your delegated operators.

### Version 2.5+ Delegated Operator Changes

FiftyOne Enterprise v2.5 introduces some changes to delegated operators.
Please refer to the
[upgrade documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/upgrading.md#fiftyone-enterprise-v25-delegated-operator-changes)
for steps on how to upgrade your delegated operators.

### Version 2.2+ Delegated Operator Changes

FiftyOne Enterprise v2.2 introduces some changes to delegated operators.
Please refer to the
[upgrade documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/upgrading.md#fiftyone-enterprise-v22-delegated-operator-changes)
for steps on how to upgrade your delegated operators.

### Version 2.0+ License File Requirement

FiftyOne Enterprise v2.0 introduces a new requirement for a license file.
This license file should be obtained from your Customer Success Team
before upgrading to FiftyOne Enterprise 2.0 or beyond.

Please refer to the
[upgrade documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/upgrading.md#from-fiftyone-enterprise-versions-160-to-171)
for steps on how to add your license file.

## Table of Contents

<!-- toc -->

- [Prerequisites Skills and Knowledge](#prerequisites-skills-and-knowledge)
- [Technical Requirements](#technical-requirements)
  - [Kubernetes Cluster And Kubectl](#kubernetes-cluster-and-kubectl)
  - [Helm](#helm)
- [Estimated Completion Time](#estimated-completion-time)
- [Sizing](#sizing)
- [Usage](#usage)
- [Recommended Next Steps](#recommended-next-steps)
- [Upgrades](#upgrades)
- [Advanced Configuration](#advanced-configuration)
  - [Backup And Recovery](#backup-and-recovery)
  - [Builtin Delegated Operator Orchestrator](#builtin-delegated-operator-orchestrator)
  - [Central Authentication Service](#central-authentication-service)
  - [FiftyOne Enterprise Authenticated API](#fiftyone-enterprise-authenticated-api)
  - [GPU Enabled Workloads](#gpu-enabled-workloads)
  - [Highly Available FiftyOne `teams-api` Deployments](#highly-available-fiftyone-teams-api-deployments)
  - [Plugins](#plugins)
  - [Proxies](#proxies)
  - [Secrets And Sensitive Data](#secrets-and-sensitive-data)
  - [Snapshot Archival](#snapshot-archival)
  - [Storage Credentials and `FIFTYONE_ENCRYPTION_KEY`](#storage-credentials-and-fiftyone_encryption_key)
  - [Static Banner Configuration](#static-banner-configuration)
  - [Terms of Service, Privacy, and Imprint URLs](#terms-of-service-privacy-and-imprint-urls)
  - [Text Similarity](#text-similarity)
  - [Workload Identity Federation](#workload-identity-federation)
- [Validating](#validating)
- [Health Checks And Monitoring](#health-checks-and-monitoring)
  - [Basic Health Assessment](#basic-health-assessment)
  - [Troubleshooting Unhealthy Pods](#troubleshooting-unhealthy-pods)
- [Values](#values)

<!-- tocstop -->

## Prerequisites Skills and Knowledge

The following prerequisites skills & knowledge
are required for a successful and properly secured
deployment of FiftyOne Enterprise.

A knowledge of:

1. Kubernetes.

1. Installing helm charts to deploy kubernetes applications.

1. MongoDB.

1. DNS and the ability to generate, modify, and delete DNS records.

1. TLS/SSL and the ability to generate TLS/SSL certificates.

1. Network file systems (NFS) (optional).

## Technical Requirements

The following technical requirements
are required for a successful and properly secured
deployment of FiftyOne Enterprise.

1. [Kubernetes Cluster And Kubectl](#kubernetes-cluster-and-kubectl)

1. [Helm](#helm)

1. A MongoDB Database that meets FiftyOne's
   [version constraints](https://docs.voxel51.com/user_guide/config.html#using-a-different-mongodb-version).

1. A DNS record or records for ingress.

1. A TLS/SSL certificate or certificates for HTTPS ingress.

1. (optional) An NFS server or `ReadWriteMany` compatible storage medium for
   [delegated operators](#builtin-delegated-operator-orchestrator),
   [plugins](#plugins),
   and
   [API high-availability](#highly-available-fiftyone-teams-api-deployments)

### Kubernetes Cluster And Kubectl

A kubernetes cluster and `kubectl` installation are required.
The following kubernetes/kubectl versions are required:

Kubernetes: `>=1.31-0`

However, it is recommended to use a
[supported kubernetes version](https://kubernetes.io/releases/).
Please refer to the
[kubernetes installation documentation](https://kubernetes.io/docs/tasks/tools/)
for steps on installing kubernetes and kubectl.

### Helm

Helm version >= 3.14 is required.

Please refer to the
[helm installation documentation](https://helm.sh/docs/intro/install/)
for steps on installing helm.

## Estimated Completion Time

The estimated time to deploy FiftyOne Enterprise is approximately 2 hours.

## Sizing

Voxel51 recommends the following resource sizing:

- MongoDB: 4 CPU, 16GB RAM, 256GB Storage
- FiftyOne App: 1 CPU, 6GB RAM, 1GB Storage per pod
- Teams API: 1 CPU, 2GB RAM, 1GB Storage per pod
- Teams App: 500 mCPU, 512MB RAM, 512MB Storage per pod
- Teams CAS: 500 mCPU, 512MB RAM, 512MB Storage per pod
- Delegated Operators: 8 CPU, 16GB RAM, 1GB Storage per pod
- Dedicated Plugins (optional): 8 CPU, 16GB RAM, 1GB Storage per pod

Voxel51 also recommends monitoring resource consumption across
the applications.
Resource usage varies dramatically with operations, use cases,
and dataset sizes.

## Usage

FiftyOne Enterprise v2.0 introduces a new requirement for a license file.  This
license file should be obtained from your Customer Success Team before
upgrading to FiftyOne Enterprise 2.0 or beyond.

The license file now contains all of the Auth0 configuration that was
previously provided through kubernetes secrets; you may remove those secrets
from your `values.yaml` and from any secrets created outside of the Voxel51
install process.

Use the license file provided by the Voxel51 Customer Success Team to create
a new license file secret:

```shell
kubectl create namespace your-namespace-here
kubectl --namespace your-namespace-here create secret generic fiftyone-license \
--from-file=license=./your-license-file
```

> **NOTE**: To ensure that the new license values take effect
> immediately, you must to restart the `teams-cas` and `teams-api` services.
> You may delete the pods, or run
>
> ```shell
> kubectl rollout restart deploy \
>   -n your-namespace \
>   teams-cas \
>   teams-api
> ```

We publish the following FiftyOne Enterprise private images to Docker Hub:

- `voxel51/fiftyone-app`
- `voxel51/fiftyone-app-gpt`
- `voxel51/fiftyone-app-torch`
- `voxel51/fiftyone-teams-api`
- `voxel51/fiftyone-teams-app`
- `voxel51/fiftyone-teams-cas`
- `voxel51/fiftyone-teams-cv-full`

For Docker Hub credentials, please contact your Voxel51 support team.

If you are using the Voxel51 DockerHub registry to install your
container images, use these Voxel51-provided DockerHub credentials to
create an Image Pull Secret, and uncomment the `imagePullSecrets`
section of your `values.yaml`

```shell
kubectl --namespace your-namespace-here create secret generic \
  regcred --from-file=.dockerconfigjson=./voxel51-docker.json \
  --type kubernetes.io/dockerconfigjson
```

To use the Helm chart, add the FiftyOne helm repository and
check that you have access to the chart:

```shell
helm repo add voxel51 https://helm.fiftyone.ai
helm repo update voxel51
```

Finally, edit your `values.yaml` file and install FiftyOne Enterprise:

> **NOTE**: This chart uses `namespace.name` from your `values.yaml` to set the
> namespace for all chart resources. The Helm `--namespace` flag alone does
> **not** control where resources are created. You **must** set `namespace.name`
> in your `values.yaml` to match your target namespace. If deploying to a
> namespace other than the default `fiftyone-teams`, add the following to your
> `values.yaml`:
>
> ```yaml
> namespace:
>   # Set to true to have the chart create the namespace, or false if it
>   # already exists
>   create: false
>   name: your-namespace-here
> ```

```shell
helm install fiftyone-teams-app voxel51/fiftyone-teams-app \
  --namespace your-namespace-here \
  -f ./values.yaml
```

A minimal example `values.yaml` may be found
[in the repository](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/values.yaml).

## Recommended Next Steps

The base installation enables FiftyOne Enterprise with
**built-in only plugins** and **no delegated operator workers**.
For a production-ready deployment, we recommend enabling **dedicated plugins**
and **delegated operators** after completing the install above.

See [Recommended Post-Installation Configuration](../docs/post-install-recommended-configuration.md)
for step-by-step instructions.

## Upgrades

When performing an upgrade, please review
[Upgrading From Previous Versions](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/upgrading.md).

## Advanced Configuration

### Backup And Recovery

FiftyOne Enterprise data is stored in MongoDB.
It is recommended to periodically backup the MongoDB instance
according to
[MongoDB best practices](https://www.mongodb.com/docs/manual/tutorial/backup-and-restore-tools/).

If needed, it is recommended to restore the most-recent backup
according to
[MongoDB best practices](https://www.mongodb.com/docs/manual/tutorial/backup-and-restore-tools/).

### Builtin Delegated Operator Orchestrator

FiftyOne Enterprise v2.2 introduces a builtin orchestrator to run
[Delegated Operations](https://docs.voxel51.com/enterprise/plugins.html#delegated-operations),
instead of (or in addition to) configuring your own orchestrator such as Airflow.

For configuring your delegated operators, see
[Configuring Delegated Operators](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/configuring-delegated-operators.md).

### Central Authentication Service

FiftyOne Enterprise v1.6 introduces the Central Authentication Service (CAS).
CAS requires additional configurations and consumes additional resources.
Please review these notes, and the
[Pluggable Authentication](https://docs.voxel51.com/enterprise/pluggable_auth.html)
documentation before completing your upgrade.

The CAS service requires changes to your `values.yaml` files.
A brief summary of those changes include

- Add the `fiftyoneAuthSecret` secret to either
  - `secret.fiftyone`
  - secret specified in `secret.name`

When using path-based routing, update your `values.yaml`
to include the rule (add it before the `path: /` rule)

```yaml
- path: /cas
  pathType: Prefix
  serviceName: teams-cas
  servicePort: 80
```

### FiftyOne Enterprise Authenticated API

FiftyOne Enterprise v1.3 introduced the capability to connect FiftyOne
Enterprise SDKs through the FiftyOne Enterprise API (instead of direct
MongoDB connection).

To enable the FiftyOne Enterprise Authenticated API,
[expose the FiftyOne Enterprise API endpoint](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/expose-teams-api.md)
and
[configure your SDK](https://docs.voxel51.com/enterprise/api_connection.html).

### GPU Enabled Workloads

FiftyOne services can be scheduled on GPU-enabled hardware for more efficient
computation.

To schedule pods on GPU-enabled hardware, see the
[configuring GPU workloads documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/configuring-gpu-workloads.md).

### Highly Available FiftyOne `teams-api` Deployments

FiftyOne Enterprise v2.7 introduced support for running multiple `teams-api`
pods for high availability [HA].

Running multiple `teams-api` pods requires a read-write volume available to all
of the pods in the `teams-api` deployment to synchronize the API cache.

For configuring HA FiftyOne `teams-api` deployments see
[Configuring Highly Available FiftyOne `teams-api` Deployments](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/configure-ha-teams-api.md)

### Plugins

FiftyOne Enterprise v1.3 introduced significant enhancements for
[Plugins](https://docs.voxel51.com/plugins/index.html)
to customize and enhance functionality.

There are three modes for plugins

1. Builtin Plugins Only
    - This is the default mode
    - Users may only run the builtin plugins shipped with FiftyOne Enterprise
    - Cannot run custom plugins
1. Shared Plugins
    - Users may run builtin and custom plugins
    - Plugins run in the existing `fiftyone-app` deployment
      - Plugins resource consumption may starve `fiftyone-app`,
        causing the app to be slow or crash
1. Dedicated Plugins
    - Users may run builtin and custom plugins
    - Plugins run in a dedicated `teams-plugins` deployment
      - Plugins resource consumption does not affect `fiftyone-app`

To use plugins with custom dependencies, build and use
[Custom Plugins Images](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/docs/custom-plugins.md).

To use the FiftyOne Enterprise UI to deploy plugins,
navigate to `https://<DEPLOY_URL>/settings/plugins`.
Early-adopter plugins installed manually must
be redeployed using the FiftyOne Enterprise UI.

For configuring your plugins, see
[Configuring Plugins](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/configuring-plugins.md).

### Proxies

FiftyOne Enterprise supports routing traffic through proxy servers.
Please refer to the
[proxy configuration documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/configuring-proxies.md)
for information on how to configure proxies.

### Secrets And Sensitive Data

By default, database credentials, cookie secrets,
encryption keys, and authentication secrets are stored in a kubernetes secret.
This is configured by the following settings in `values.yaml`:

```yaml
secret:
  # -- Controls whether to create the secret named `secret.name`.
  create: true
  # -- Name of the secret (existing or to be created) in the namespace `namespace.name`.
  name: fiftyone-teams-secrets
  fiftyone:
    # -- MongoDB Database Name for FiftyOne Enterprise.
    fiftyoneDatabaseName: ""
    # -- MongoDB Connection String. [Reference][mongodb-connection-string].
    mongodbConnectionString: ""

    # -- Encryption key for storage credentials. [Reference][fiftyone-encryption-key].
    encryptionKey: ""
    # -- A randomly generated string for CAS Authentication.
    # This can be any string you care to use generated by any mechanism you
    #   prefer.
    # This is used for inter-service authentication and for the SuperUser to
    #  authenticate at the CAS UI to configure the Central Authentication Service.
    fiftyoneAuthSecret: ""
  # -- Additional labels for the generated secret. [Reference][labels-and-selectors].
  labels: {}
```

These secrets can be created, managed, and updated by an external secret manager
such as
[external-secrets][external-secrets-io].

FiftyOne Enterprise supports
[configuring secrets](https://docs.voxel51.com/enterprise/secrets.html#adding-secrets)
for the deployment to use.

Please see
[Storage Credentials and `FIFTYONE_ENCRYPTION_KEY`](#storage-credentials-and-fiftyone_encryption_key)
and
[adding secrets](https://docs.voxel51.com/enterprise/secrets.html#adding-secrets)
for questions regarding storage and encryption.

### Snapshot Archival

Since version v1.5, FiftyOne Enterprise supports
[archiving snapshots](https://docs.voxel51.com/enterprise/dataset_versioning.html#snapshot-archival)
to cold storage locations to prevent filling up the MongoDB database.
Supported locations are network mounted filesystems and cloud storage folders.

Please refer to the
[snapshot archival configuration documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/configuring-snapshot-archival.md)
for configuring snapshot archival.

### Storage Credentials and `FIFTYONE_ENCRYPTION_KEY`

Pods based on the `fiftyone-teams-api` and `fiftyone-app`
images must include the `FIFTYONE_ENCRYPTION_KEY` variable.
This key is used to encrypt storage credentials in the MongoDB database.

To generate a value for `secret.fiftyone.encryptionKey`, run this
Python code and add the output to your `values.yaml` override file,
or to your deployment's secret

```python
from cryptography.fernet import Fernet
print(Fernet.generate_key().decode())
```

Voxel51 does not have access to this encryption key and cannot reproduce it.
Please store this key in a safe place.
If the key is lost, you will need to

1. Schedule an outage window
    1. Drop the storage credentials collection
    1. Replace the encryption key
    1. Add the storage credentials via the UI again.

Users with `Admin` permissions may use the FiftyOne Enterprise UI to manage storage
credentials by navigating to `https://<DEPOY_URL>/settings/cloud_storage_credentials`.

If added via the UI, storage credentials no longer need to be
mounted into pods or provided via environment variables.

FiftyOne Enterprise continues to support the use of environment variables to set
storage credentials in the application context and is providing an alternate
configuration path.

### Static Banner Configuration

FiftyOne Enterprise v2.6 introduces the ability to add a static banner to the
application.

Banner text is configured with
`casSettings.env.FIFTYONE_APP_BANNER_TEXT` and
`teamsAppSettings.env.FIFTYONE_APP_BANNER_TEXT`.
Banner background color is configured with
`casSettings.env.FIFTYONE_APP_BANNER_COLOR` and
`teamsAppSettings.env.FIFTYONE_APP_BANNER_COLOR`.
Banner text color is configured with
`casSettings.env.FIFTYONE_APP_BANNER_TEXT_COLOR` and
`teamsAppSettings.env.FIFTYONE_APP_BANNER_TEXT_COLOR`.

Configure the Static Banner by setting the following environment variables in
your `values.yaml` like

```yaml
casSettings:
  env:
    FIFTYONE_APP_BANNER_COLOR: "green" # or "rgb(34,139,34)" or "#f1f1f1"
    FIFTYONE_APP_BANNER_TEXT_COLOR: "green" # or "rgb(34,139,34)" or "#f1f1f1"
    FIFTYONE_APP_BANNER_TEXT: "Internal Deployment"
teamsAppSettings:
  env:
    FIFTYONE_APP_BANNER_COLOR: "green" # or "rgb(34,139,34)" or "#f1f1f1"
    FIFTYONE_APP_BANNER_TEXT_COLOR: "green" # or "rgb(34,139,34)" or "#f1f1f1"
    FIFTYONE_APP_BANNER_TEXT: "Internal Deployment"
```

### Terms of Service, Privacy, and Imprint URLs

FiftyOne Enterprise v2.6 introduces the ability to override the Terms of
Service, Privacy, and Imprint (optional) links if required in the App.

Configure the URLs by setting the following environment variables in
your `values.yaml`.

Terms of Service URL is configured with
`teamsAppSettings.env.FIFTYONE_APP_TERMS_URL`.

Privacy URL is configured with
`teamsAppSettings.env.FIFTYONE_APP_PRIVACY_URL`.

Imprint/Impressum URL is configured with
`teamsAppSettings.env.FIFTYONE_APP_IMPRINT_URL`

```yaml
teamsAppSettings:
  env:
    FIFTYONE_APP_TERMS_URL: "https://abc.com/tos"
    FIFTYONE_APP_PRIVACY_URL: "https://abc.com/privacy"
    FIFTYONE_APP_IMPRINT_URL: "https://abc.com/imprint"
```

### Text Similarity

Since version v1.2, FiftyOne Enterprise supports using text similarity
searches for images that are indexed with a model that
[supports text queries](https://docs.voxel51.com/user_guide/brain.html#brain-similarity-text).
Use the Voxel51 provided image `fiftyone-app-torch` or
build your own base image including `torch` (PyTorch).

To override the default image, add
`appSettings.image.repository` to your `values.yaml`.
For example,

```yaml
appSettings:
  image:
    repository: voxel51/fiftyone-app-torch
```

### Workload Identity Federation

Voxel51 FiftyOne Enterprise supports Workload Identity Federation
when installing via Helm into various cloud providers.
Workload Identity is achieved using service account annotations
that can be defined in the `values.yaml` file when installing
or upgrading the application.

See
[configuring workload identity federation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/configure-workload-identity-federation.md)
for more information.

## Validating

After deploying FiftyOne Enterprise and configuring authentication, please
follow
[validating your deployment](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/docs/validating-deployment.md).

## Health Checks And Monitoring

[Liveness and readiness probes][probes]
are used to monitor each service deployed with FiftyOne Enterprise.

### Basic Health Assessment

Pods will report ready (`1/1`, `2/2`, etc.) in the output of `kubectl get pods`:

```shell
kubectl get pods
```

Expected output for a healthy deployment:

```shell
NAME                              READY   STATUS                   RESTARTS   AGE
fiftyone-app-fbcf6666d-crt6z      1/1     Running                  0          5h3m
fiftyone-app-fbcf6666d-wt9w6      1/1     Running                  0          102m
teams-api-64fbf96c96-2tgm9        1/1     Running                  0          5h3m
teams-api-64fbf96c96-b7jz5        1/1     Running                  0          5h3m
teams-api-64fbf96c96-m2dnk        1/1     Running                  0          5h3m
teams-app-fbdd4849f-bwmvt         1/1     Running                  0          116m
teams-app-fbdd4849f-skgb7         1/1     Running                  0          5h3m
teams-cas-68f95d68f-9dglm         1/1     Running                  0          5h3m
teams-cas-68f95d68f-fmq5g         1/1     Running                  0          41m
```

Note that number of pods and pod names may vary per deployment.

### Troubleshooting Unhealthy Pods

If pods show unhealthy states (e.g., `0/1`, `CrashLoopBackOff`, `Pending`):

1. **Get detailed pod information**:

    ```shell
    kubectl describe pod <pod-name>
    ```

1. **Check application logs**:

    ```shell
    kubectl logs <pod-name>
    # For previous container instance logs
    kubectl logs <pod-name> --previous
    ```

1. **Check events for issues**:

    ```shell
    kubectl get events --sort-by='.lastTimestamp'
    ```

## Values

<!-- markdownlint-disable MD060 -->

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| activitySettings.enabled | bool | `true` | Controls whether the Activity Core worker Deployments are rendered and whether the producer workloads (teams-api, fiftyone-app, teams-plugins, and the delegated operators) are told to emit. On by default: the Audit Log, the Jobs pages, and the annotation Metrics tab all read what it records. To turn Activity Core off, set both this and `fiftyoneMq.enabled` to `false`; the chart fails the render if this is on and the queue is off. |
| activitySettings.image.pullPolicy | string | `"IfNotPresent"` | Worker image pull policy. [Reference][image-pull-policy]. |
| activitySettings.image.repository | string | `"voxel51/fiftyone-activity"` | Worker image. |
| activitySettings.image.tag | string | `""` | Worker image tag. Defaults to the chart `appVersion`. |
| activitySettings.liveness.enabled | bool | `true` | Controls whether the worker containers get a liveness probe. Each worker refreshes a heartbeat file every few seconds while its queue poll loop is making progress (fiftyone-mq 0.0.7+); the probe restarts a worker that is running but no longer draining, such as one left wedged on a dead connection after the queue Redis pod was replaced. The probe passes while the file does not exist, so older worker images are unaffected. [Reference][probes]. |
| activitySettings.liveness.failureThreshold | int | `3` | Number of times to retry the liveness probe for the workers. [Reference][probes]. |
| activitySettings.liveness.heartbeatFile | string | `"/tmp/fiftyone-mq-heartbeat"` | Path of the heartbeat file, passed to the workers as `FIFTYONE_MQ_HEARTBEAT_FILE`. Must be writable by the container. |
| activitySettings.liveness.initialDelaySeconds | int | `30` | Seconds to wait before the first liveness probe for the workers. [Reference][probes]. |
| activitySettings.liveness.maxHeartbeatAgeSeconds | int | `180` | Seconds since the last heartbeat after which a probe attempt fails. Keep it above the workers' own stall timeout (`FIFTYONE_MQ_WORKER_STALL_TIMEOUT_S`, 120 by default) so the worker normally exits on its own first. |
| activitySettings.liveness.periodSeconds | int | `30` | How often (in seconds) to perform the liveness probe for the workers. [Reference][probes]. |
| activitySettings.liveness.timeoutSeconds | int | `5` | Number of seconds after which the liveness probe times out for the workers. [Reference][probes]. |
| activitySettings.mongo.database | string | `""` | Database holding the activity_* collections. When empty, they are co-located in the per-deployment FiftyOne database. Set a name to use a dedicated database. |
| activitySettings.orgId | string | `""` | Organization stamped on the events the workers record themselves (the database watch), which carry no request to take one from. This is the organization's `id` FIELD (its slug), not the Mongo `_id`. Per-request events and the dataset and sample counts (read by `teams-api` from CAS) carry the organization without it. |
| activitySettings.resources | object | `{"limits":{"cpu":"500m","memory":"512Mi"},"requests":{"cpu":"100m","memory":"128Mi"}}` | Resources for the worker containers. [Reference][resources]. |
| activitySettings.watch.enabled | bool | `true` | Controls whether the rollup worker watches the FiftyOne database's change stream, recording writes no service reported (such as direct database edits). Needs a replica set; on a standalone MongoDB it records nothing and logs why. |
| activitySettings.workers.ingest.command | list | `["fiftyone-activity-ingest-worker"]` | Entrypoint for the ingest worker. |
| activitySettings.workers.ingest.replicaCount | int | `2` | Number of ingest worker replicas. |
| activitySettings.workers.prune.command | list | `["fiftyone-activity-prune-worker"]` | Entrypoint for the prune worker, which enforces the event store size cap. Without it only the time-based TTL applies. |
| activitySettings.workers.prune.enabled | bool | `true` | Controls whether the prune worker Deployment is rendered. On by default now that the image pin carries the entrypoint: without this worker the storage size cap is never enforced and only the time-based TTL bounds the event store. |
| activitySettings.workers.prune.recreate | bool | `true` | Use the `Recreate` strategy. The prune worker owns a repeatable schedule, so only one replica may reconcile it. |
| activitySettings.workers.prune.replicaCount | int | `1` | Number of prune worker replicas. Keep at 1. |
| activitySettings.workers.rollup.command | list | `["fiftyone-activity-rollup-worker"]` | Entrypoint for the rollup worker. |
| activitySettings.workers.rollup.recreate | bool | `true` | Use the `Recreate` strategy. The rollup worker owns a repeatable schedule, so only one replica may reconcile it. |
| activitySettings.workers.rollup.replicaCount | int | `1` | Number of rollup worker replicas. Keep at 1. |
| apiSettings.affinity | object | `{}` | Affinity and anti-affinity for `teams-api`. [Reference][affinity]. |
| apiSettings.deploymentAnnotations | object | `{}` | Annotations for the `teams-api` deployment. [Reference][annotations]. |
| apiSettings.dnsName | string | `""` | Controls whether `teams-api` is added to the chart's ingress. When an empty string, a rule for `teams-api` is not added to the chart managed ingress. When not an empty string, becomes the value to the `host` in the ingress' rule and set `ingress.api` too. Additionally, the `apiSettings.dnsName` is used by `teams-api` to generate the `API_EXTERNAL_URL` environment variable for configuring external orchestrators. |
| apiSettings.env.FIFTYONE_DO_EXPIRATION_DAYS | int | `1` | Deprecated use `FIFTYONE_DO_LEGACY_EXPIRATION_MINUTES` instead. The amount of time in days that an unmonitored delegated operation can run before being automatically terminated. Overridden by `FIFTYONE_DO_LEGACY_EXPIRATION_MINUTES` if provided. |
| apiSettings.env.FIFTYONE_DO_EXPIRATION_MINUTES | int | `30` | The amount of time in minutes that a monitored delegated operation can run without reporting its status before being automatically terminated. If your executor was launched with the `-m` argument or is push based, then it is monitored. |
| apiSettings.env.FIFTYONE_DO_LEGACY_EXPIRATION_MINUTES | int | `nil` | The amount of time in minutes that an unmonitored delegated operation can run before being automatically terminated. Overrides `FIFTYONE_DO_EXPIRATION_DAYS` if provided. |
| apiSettings.env.FIFTYONE_DO_REQUEUE_DELAY_MINUTES | int | `30` | The number of minutes an operation can sit in a queued state before being requeued. Can be any positive number. |
| apiSettings.env.FIFTYONE_DO_REQUEUE_MAX_ATTEMPTS | int | `3` | The number of times an operation is requeued before being terminated. `-1` will never terminate. `0` will immediately terminate. |
| apiSettings.env.FIFTYONE_ENV | string | `"production"` | Controls FiftyOne GraphQL verbosity. When "production", debug mode is disabled and the default logging level is "INFO". When "development", debug mode is enabled and the default logging level is "DEBUG". Can be overridden by setting `apiSettings.env.LOGGING_LEVEL`. |
| apiSettings.env.FIFTYONE_INTERNAL_SERVICE | bool | `true` | Whether the SDK is running in an internal service context. When running in FiftyOne Enterprise, set to `true`. |
| apiSettings.env.FIFTYONE_LOGGING_FORMAT | string | `"text"` | The format to use for log messages. Can be one of `json` or `text`. |
| apiSettings.env.FIFTYONE_SERVICE_POD_READY_TIMEOUT_S | int | `1800` | The number of seconds to wait for service orchestrator pods to start passing their healthchecks before marking the service with an Error state. |
| apiSettings.env.GRAPHQL_DEFAULT_LIMIT | int | `10` | Default number of returned items when listing in GraphQL queries. Can be overridden in the request. |
| apiSettings.env.LOGGING_LEVEL | string | `"INFO"` | Logging level. Overrides the value of `FIFTYONE_ENV`. Can be one of "DEBUG", "INFO", "WARN", "ERROR", or "CRITICAL". |
| apiSettings.image.pullPolicy | string | `"Always"` | Instruct when the kubelet should pull (download) the specified image. One of `IfNotPresent`, `Always` or `Never`. [Reference][image-pull-policy]. |
| apiSettings.image.repository | string | `"voxel51/fiftyone-teams-api"` | Container image for the `teams-api`. |
| apiSettings.image.tag | string | `""` | Image tag for `teams-api`. Defaults to the chart version. |
| apiSettings.initContainers.containerSecurityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"runAsNonRoot":true,"runAsUser":1000}` | Container security configuration for `teams-api` `initContainers`. [Reference][container-security-context]. |
| apiSettings.initContainers.enabled | bool | `true` | Whether to enable init containers for `teams-api`. [Reference][init-containers]. |
| apiSettings.initContainers.image.repository | string | `"docker.io/busybox"` | Init container images repositories for `teams-api`. [Reference][init-containers]. |
| apiSettings.initContainers.image.tag | string | `"stable-glibc"` | Init container images tags for `teams-api`. [Reference][init-containers]. |
| apiSettings.initContainers.resources | object | `{"limits":{"cpu":"10m","ephemeral-storage":"64Mi","memory":"128Mi"},"requests":{"cpu":"10m","ephemeral-storage":"64Mi","memory":"128Mi"}}` | Container resource requests and limits for the `teams-api` `initContainers`. [Reference][resources]. |
| apiSettings.labels | object | `{}` | Additional labels for the `teams-api` related objects. [Reference][labels-and-selectors]. |
| apiSettings.liveness.failureThreshold | int | `5` | Number of times to retry the liveness probe for the `teams-api`. [Reference][probes]. |
| apiSettings.liveness.periodSeconds | int | `15` | How often (in seconds) to perform the liveness probe for `teams-api`. [Reference][probes]. |
| apiSettings.liveness.timeoutSeconds | int | `5` | Number of seconds after which the liveness probe times out for the `teams-api`. [Reference][probes]. |
| apiSettings.nodeSelector | object | `{}` | nodeSelector for `teams-api`. [Reference][node-selector]. |
| apiSettings.podAnnotations | object | `{}` | Annotations for pods for `teams-api`. [Reference][annotations]. |
| apiSettings.podDisruptionBudget | object | `{"enabled":false,"minAvailable":null}` | Pod Disruption Budget for pods for `teams-api`. [Reference][pod-disruption-budget]. |
| apiSettings.podDisruptionBudget.enabled | bool | `false` | Whether a pod disruption budget is enabled for `teams-api`. |
| apiSettings.podDisruptionBudget.minAvailable | string | `nil` | Sets the minimum available or maximum unavailable replicas for the deployment object. Either integers or percentages supported. `maxUnavailable` is also supported, however, only one setting can be used at a time. If both are set, `minAvailable` will be preferred. |
| apiSettings.podSecurityContext | object | `{"fsGroup":1000,"runAsGroup":1000,"runAsNonRoot":true,"runAsUser":1000}` | Pod-level security attributes and common container settings for `teams-api`. [Reference][security-context]. UID/GID 1000 matches the image; set explicitly to satisfy PSA `restricted`. |
| apiSettings.rbac | object | `{"create":true,"role":{"annotations":{},"labels":{},"name":""},"roleBinding":{"annotations":{},"create":true,"labels":{},"name":""},"serviceAccount":{"annotations":{},"create":true,"labels":{},"name":""}}` | RBAC roles, bindings, and service accounts which will be used to submit on-demand delegated operators to the kubernetes API. If `apiSettings.rbac.create=true`, these will be used by the `teams-api` pods. |
| apiSettings.rbac.create | bool | `true` | Controls whether to create the `Role`, `RoleBinding`, and `ServiceAccount` for on-demand delegated-operator submission. |
| apiSettings.rbac.role.annotations | object | `{}` | `Role` annotations. [Reference][annotations]. |
| apiSettings.rbac.role.labels | object | `{}` | Additional labels for the generated `Role`. [Reference][labels-and-selectors]. |
| apiSettings.rbac.role.name | string | `""` | Name of the `Role` (existing or to be created) in the namespace `namespace.name` used for DO management. Defaults to `release-name-fiftyone-teams-app-do-management`. |
| apiSettings.rbac.roleBinding.annotations | object | `{}` | `RoleBinding` annotations. [Reference][annotations]. |
| apiSettings.rbac.roleBinding.create | bool | `true` | Controls whether to create the `RoleBinding` named `apiSettings.rbac.roleBinding.name`. |
| apiSettings.rbac.roleBinding.labels | object | `{}` | Additional labels for the generated `RoleBinding`. [Reference][labels-and-selectors]. |
| apiSettings.rbac.roleBinding.name | string | `""` | Name of the `RoleBinding` (existing or to be created) in the namespace `namespace.name` used for DO management. Defaults to `release-name-fiftyone-teams-app-do-management`. |
| apiSettings.rbac.serviceAccount.annotations | object | `{}` | `ServiceAccount` annotations. [Reference][annotations]. |
| apiSettings.rbac.serviceAccount.create | bool | `true` | Controls whether to create the `ServiceAccount` named `apiSettings.rbac.serviceAccount.name`. |
| apiSettings.rbac.serviceAccount.labels | object | `{}` | Additional labels for the generated `ServiceAccount`. [Reference][labels-and-selectors]. |
| apiSettings.rbac.serviceAccount.name | string | `""` | Name of the `ServiceAccount` (existing or to be created) in the namespace `namespace.name` used for DO management. Defaults to `release-name-fiftyone-teams-app-teams-api`. |
| apiSettings.readiness.failureThreshold | int | `5` | Number of times to retry the readiness probe for the `teams-api`. [Reference][probes]. |
| apiSettings.readiness.periodSeconds | int | `15` | How often (in seconds) to perform the readiness probe for `teams-api`. [Reference][probes]. |
| apiSettings.readiness.timeoutSeconds | int | `5` | Number of seconds after which the readiness probe times out for the `teams-api`. [Reference][probes]. |
| apiSettings.replicaCount | int | `1` | Number of pods in the `teams-api` deployment's ReplicaSet. When > 1, you must also configure volumes, volumeMounts and set `apiSettings.env.FIFTYONE_SHARED_ROOT_DIR`. For more information see [the documentation][configure-ha-teams-api]. |
| apiSettings.resources | object | `{"limits":{},"requests":{}}` | Container resource requests and limits for `teams-api`. [Reference][resources]. |
| apiSettings.secretEnv | object | `{}` | Secret variables to be passed to the `teams-api` containers. |
| apiSettings.securityContext | object | `{}` | Container security configuration for `teams-api`. [Reference][container-security-context]. |
| apiSettings.service.annotations | object | `{}` | Service annotations for `teams-api`. [Reference][annotations]. |
| apiSettings.service.containerPort | int | `8000` | Service container port for `teams-api`. |
| apiSettings.service.name | string | `"teams-api"` | Service name. |
| apiSettings.service.nodePort | int | `nil` | Service nodePort set only when `apiSettings.service.type: NodePort` for `teams-api`. |
| apiSettings.service.port | int | `80` | Service port for `teams-api`. |
| apiSettings.service.shortname | string | `"teams-api"` | Port name (maximum length is 15 characters) for `teams-api`. [Reference][ports]. |
| apiSettings.service.type | string | `"ClusterIP"` | Service type for `teams-api`. [Reference][service-type]. |
| apiSettings.startup.failureThreshold | int | `5` | Number of times to retry the startup probe for the `teams-api`. [Reference][probes]. |
| apiSettings.startup.periodSeconds | int | `30` | How often (in seconds) to perform the startup probe for `teams-api`. [Reference][probes]. |
| apiSettings.startup.timeoutSeconds | int | `5` | Number of seconds after which the startup probe times out for the `teams-api`. [Reference][probes]. |
| apiSettings.tolerations | list | `[]` | Allow the k8s scheduler to schedule pods with matching taints for `teams-api`. [Reference][taints-and-tolerations]. |
| apiSettings.topologySpreadConstraints | list | `[]` | Control how pods are spread across your distributed footprint. Label selectors will be defaulted to those of the `teams-api` deployment. [Reference][topology-spread-constraints]. |
| apiSettings.updateStrategy | object | `{"type":"RollingUpdate"}` | Control how `teams-api` pods are redeployed during an upgrade. [Reference][upgrade-strategies] |
| apiSettings.volumeMounts | list | `[]` | Volume mounts for `teams-api`. [Reference][volumes]. |
| apiSettings.volumes | list | `[]` | Volumes for `teams-api`. [Reference][volumes]. |
| appSettings.affinity | object | `{}` | Affinity and anti-affinity for `fiftyone-app`. [Reference][affinity]. |
| appSettings.autoscaling.enabled | bool | `false` | Controls horizontal pod autoscaling for `fiftyone-app`. [Reference][autoscaling]. |
| appSettings.autoscaling.maxReplicas | int | `20` | Maximum replicas for horizontal pod autoscaling for `fiftyone-app`. |
| appSettings.autoscaling.minReplicas | int | `2` | Minimum Replicas for horizontal pod autoscaling for `fiftyone-app`. |
| appSettings.autoscaling.targetCPUUtilizationPercentage | int | `80` | Percent CPU utilization for autoscaling for `fiftyone-app`. |
| appSettings.autoscaling.targetMemoryUtilizationPercentage | int | `80` | Percent memory utilization for autoscaling for `fiftyone-app`. |
| appSettings.deploymentAnnotations | object | `{}` | Annotations for the `fiftyone-app` deployment. [Reference][annotations]. |
| appSettings.env.FIFTYONE_APP_DEFAULT_QUERY_PERFORMANCE | bool | `true` | Controls whether Query Performance mode is enabled by default for every dataset for the teams application. Set to false to set default mode to off. |
| appSettings.env.FIFTYONE_APP_ENABLE_QUERY_PERFORMANCE | bool | `true` | Controls whether Query Performance mode is enabled for the application. Set to false to disable Query Performance mode for entire application. |
| appSettings.env.FIFTYONE_DATABASE_ADMIN | bool | `false` | Controls whether the client is allowed to trigger database migrations. [Reference][fiftyone-config]. |
| appSettings.env.FIFTYONE_INTERNAL_SERVICE | bool | `true` | Whether the SDK is running in an internal service context. When running in FiftyOne Enterprise, set to `true`. |
| appSettings.env.FIFTYONE_MEDIA_CACHE_APP_IMAGES | bool | `false` | Controls whether cloud media images will be downloaded and added to the local cache upon viewing media in the app. |
| appSettings.env.FIFTYONE_MEDIA_CACHE_SIZE_BYTES | int | `-1` | Set the media cache size (in bytes) for the local FiftyOne App processes. When not set, the app's default value is 32 GiB. `-1` disables the media cache garbage collection (and cache size is unlimited). |
| appSettings.env.FIFTYONE_SIGNED_URL_EXPIRATION | int | `24` | Set the time-to-live for signed URLs generated by the application in hours |
| appSettings.image.pullPolicy | string | `"Always"` | Instruct when the kubelet should pull (download) the specified image. One of `IfNotPresent`, `Always` or `Never`. [Reference][image-pull-policy]. |
| appSettings.image.repository | string | `"voxel51/fiftyone-app"` | Container image for `fiftyone-app`. |
| appSettings.image.tag | string | `""` | Image tag for `fiftyone-app`. Defaults to the chart version. |
| appSettings.initContainers.containerSecurityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"runAsNonRoot":true,"runAsUser":1000}` | Container security configuration for `fiftyone-app` `initContainers`. [Reference][container-security-context]. |
| appSettings.initContainers.enabled | bool | `true` | Whether to enable init containers for `fiftyone-app`. [Reference][init-containers]. |
| appSettings.initContainers.image.repository | string | `"docker.io/busybox"` | Init container images repositories for `fiftyone-app`. [Reference][init-containers]. |
| appSettings.initContainers.image.tag | string | `"stable-glibc"` | Init container images tags for `fiftyone-app`. [Reference][init-containers]. |
| appSettings.initContainers.resources | object | `{"limits":{"cpu":"10m","ephemeral-storage":"64Mi","memory":"128Mi"},"requests":{"cpu":"10m","ephemeral-storage":"64Mi","memory":"128Mi"}}` | Container resource requests and limits for the `fiftyone-app` `initContainers`. [Reference][resources]. |
| appSettings.labels | object | `{}` | Additional labels for the `fiftyone-app` related objects. [Reference][labels-and-selectors]. |
| appSettings.liveness.failureThreshold | int | `5` | Number of times to retry the liveness probe for the `fiftyone-app`. [Reference][probes]. |
| appSettings.liveness.periodSeconds | int | `15` | How often (in seconds) to perform the liveness probe for `fiftyone-app`. [Reference][probes]. |
| appSettings.liveness.timeoutSeconds | int | `5` | Timeout for the liveness probe for the `fiftyone-app`. [Reference][probes]. |
| appSettings.nodeSelector | object | `{}` | nodeSelector for `fiftyone-app`. [Reference][node-selector]. |
| appSettings.podAnnotations | object | `{}` | Annotations for pods for `fiftyone-app`. [Reference][annotations]. |
| appSettings.podDisruptionBudget | object | `{"enabled":false,"minAvailable":null}` | Pod Disruption Budget for pods for `fiftyone-app`. [Reference][pod-disruption-budget]. |
| appSettings.podDisruptionBudget.enabled | bool | `false` | Whether a pod disruption budget is enabled for `fiftyone-app`. |
| appSettings.podDisruptionBudget.minAvailable | string | `nil` | Sets the minimum available or maximum unavailable replicas for the deployment object. Either integers or percentages supported. `maxUnavailable` is also supported, however, only one setting can be used at a time. If both are set, `minAvailable` will be preferred. |
| appSettings.podSecurityContext | object | `{"fsGroup":1000,"runAsGroup":1000,"runAsNonRoot":true,"runAsUser":1000}` | Pod-level security attributes and common container settings for `fiftyone-app`. [Reference][security-context]. UID/GID 1000 matches the image; set explicitly to satisfy PSA `restricted`. |
| appSettings.readiness.failureThreshold | int | `5` | Number of times to retry the readiness probe for the `fiftyone-app`. [Reference][probes]. |
| appSettings.readiness.periodSeconds | int | `15` | How often (in seconds) to perform the readiness probe for `fiftyone-app`. [Reference][probes]. |
| appSettings.readiness.timeoutSeconds | int | `5` | Timeout for the readiness probe for the `fiftyone-app`. [Reference][probes]. |
| appSettings.replicaCount | int | `2` | Number of pods in the `fiftyone-app` deployment's ReplicaSet. Ignored when `appSettings.autoscaling.enabled: true`. [Reference][deployment]. |
| appSettings.resources | object | `{"limits":{},"requests":{}}` | Container resource requests and limits for `fiftyone-app`. [Reference][resources]. |
| appSettings.secretEnv | object | `{}` | Secret variables to be passed to the `fiftyone-app` containers. |
| appSettings.securityContext | object | `{}` | Container security configuration for `fiftyone-app`. [Reference][container-security-context]. |
| appSettings.service.annotations | object | `{}` | Service annotations for `fiftyone-app`. [Reference][annotations]. |
| appSettings.service.containerPort | int | `5151` | Service container port for `fiftyone-app`. |
| appSettings.service.name | string | `"fiftyone-app"` | Service name. |
| appSettings.service.nodePort | int | `nil` | Service nodePort set only when `appSettings.service.type: NodePort` for `fiftyone-app`. |
| appSettings.service.port | int | `80` | Service port. |
| appSettings.service.shortname | string | `"fiftyone-app"` | Port name (maximum length is 15 characters) for `fiftyone-app`. [Reference][ports]. |
| appSettings.service.type | string | `"ClusterIP"` | Service type for `fiftyone-app`. [Reference][service-type]. |
| appSettings.startup.failureThreshold | int | `5` | Number of times to retry the startup probe for the `fiftyone-app`. [Reference][probes]. |
| appSettings.startup.periodSeconds | int | `30` | How often (in seconds) to perform the startup probe for `fiftyone-app`. [Reference][probes]. |
| appSettings.startup.timeoutSeconds | int | `5` | Timeout for the startup probe for the `fiftyone-app`. [Reference][probes]. |
| appSettings.tolerations | list | `[]` | Allow the k8s scheduler to schedule `fiftyone-app` pods with matching taints. [Reference][taints-and-tolerations]. |
| appSettings.topologySpreadConstraints | list | `[]` | Control how Pods are spread across your distributed footprint. Label selectors will be defaulted to those of the `fiftyone-app` deployment. [Reference][topology-spread-constraints]. |
| appSettings.updateStrategy | object | `{"type":"RollingUpdate"}` | Control how `fiftyone-app` pods are redeployed during an upgrade. [Reference][upgrade-strategies] |
| appSettings.volumeMounts | list | `[]` | Volume mounts for `fiftyone-app`. [Reference][volumes]. |
| appSettings.volumes | list | `[]` | Volumes for `fiftyone-app`. [Reference][volumes]. |
| casSettings.affinity | object | `{}` | Affinity and anti-affinity for `teams-cas`. [Reference][affinity]. |
| casSettings.deploymentAnnotations | object | `{}` | Annotations for the `teams-cas` deployment. [Reference][annotations]. |
| casSettings.enable_invitations | bool | `true` | Allow ADMINs to invite users by email |
| casSettings.env.CAS_AGENT_SCOPE_ENABLED | bool | `false` | Enable the agent scope (CLI and MCP access to operators via OAuth 2.1 + PKCE). Requires `CAS_DEVICE_AUTH_ENABLED: true`. |
| casSettings.env.CAS_DATABASE_NAME | string | `"cas"` | Provide the name for the CAS database. When multiple deployments use the same database instance, set `CAS_DATABASE_NAME` to a unique value for each deployment. |
| casSettings.env.CAS_DEFAULT_USER_ROLE | string | `"GUEST"` | Set the default user role for new users One of `GUEST`, `COLLABORATOR`, `MEMBER`, `ADMIN` |
| casSettings.env.CAS_DEVICE_AUTH_ENABLED | bool | `false` | Enable the device and OAuth 2.1 + PKCE authorization endpoints that `CAS_AGENT_SCOPE_ENABLED` depends on. |
| casSettings.env.CAS_MONGODB_URI_KEY | string | `"mongodbConnectionString"` | The key from `secret.fiftyone.name` that contains the CAS MongoDB Connection String. |
| casSettings.env.CAS_SERVICE_AUTH_ALLOWED | string | `""` | Comma-separated service names allowed to call CAS's internal key-resolution endpoint. Must include `teams-plugins` for the agent gateway (`pluginsSettings.enabled: true`) to work; empty disables the endpoint entirely. |
| casSettings.env.DEBUG | string | `"cas:*,-cas:*:debug"` | Set the log level for CAS examples: `DEBUG: cas:*` - shows all CAS logs `DEBUG: cas:*:info` - shows all CAS INFO logs `DEBUG: cas:*,-cas:*:debug` - shows all CAS logs except DEBUG logs |
| casSettings.image.pullPolicy | string | `"Always"` | Instruct when the kubelet should pull (download) the specified image. One of `IfNotPresent`, `Always` or `Never`. [Reference][image-pull-policy]. |
| casSettings.image.repository | string | `"voxel51/fiftyone-teams-cas"` | Container image for `teams-cas`. |
| casSettings.image.tag | string | `""` | Image tag for `teams-cas`. Defaults to the chart version. |
| casSettings.initContainers.containerSecurityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"runAsNonRoot":true,"runAsUser":1000}` | Container security configuration for `teams-cas` `initContainers`. [Reference][container-security-context]. |
| casSettings.initContainers.enabled | bool | `true` | Whether to enable init containers for `teams-cas`. [Reference][init-containers]. |
| casSettings.initContainers.image.repository | string | `"docker.io/busybox"` | Init container images repositories for `teams-cas`. [Reference][init-containers]. |
| casSettings.initContainers.image.tag | string | `"stable-glibc"` | Init container images tags for `teams-cas`. [Reference][init-containers]. |
| casSettings.initContainers.resources | object | `{"limits":{"cpu":"10m","ephemeral-storage":"64Mi","memory":"128Mi"},"requests":{"cpu":"10m","ephemeral-storage":"64Mi","memory":"128Mi"}}` | Container resource requests and limits for the `teams-cas` `initContainers`. [Reference][resources]. |
| casSettings.labels | object | `{}` | Additional labels for the `teams-cas` related objects. [Reference][labels-and-selectors]. |
| casSettings.liveness.failureThreshold | int | `5` | Number of times to retry the liveness probe for the `teams-cas`. [Reference][probes]. |
| casSettings.liveness.periodSeconds | int | `15` | How often (in seconds) to perform the liveness probe for `teams-cas`. [Reference][probes]. |
| casSettings.liveness.timeoutSeconds | int | `5` | Timeout for the liveness probe for the `teams-cas`. [Reference][probes]. |
| casSettings.nodeSelector | object | `{}` | nodeSelector for `teams-cas`. [Reference][node-selector]. |
| casSettings.podAnnotations | object | `{}` | Annotations for pods for `teams-cas`. [Reference][annotations]. |
| casSettings.podDisruptionBudget | object | `{"enabled":false,"minAvailable":null}` | Pod Disruption Budget for pods for `teams-cas`. [Reference][pod-disruption-budget]. |
| casSettings.podDisruptionBudget.enabled | bool | `false` | Whether a pod disruption budget is enabled for `teams-cas`. |
| casSettings.podDisruptionBudget.minAvailable | string | `nil` | Sets the minimum available or maximum unavailable replicas for the deployment object. Either integers or percentages supported. `maxUnavailable` is also supported, however, only one setting can be used at a time. If both are set, `minAvailable` will be preferred. |
| casSettings.podSecurityContext | object | `{}` | Pod-level security attributes and common container settings for `teams-cas`. [Reference][security-context]. |
| casSettings.readiness.failureThreshold | int | `5` | Number of times to retry the readiness probe for the `teams-cas`. [Reference][probes]. |
| casSettings.readiness.periodSeconds | int | `15` | How often (in seconds) to perform the readiness probe for `teams-cas`. [Reference][probes]. |
| casSettings.readiness.timeoutSeconds | int | `5` | Timeout for the readiness probe for the `teams-cas`. [Reference][probes]. |
| casSettings.replicaCount | int | `2` | Number of pods in the `teams-cas` deployment's ReplicaSet. [Reference][deployment]. |
| casSettings.resources | object | `{"limits":{},"requests":{}}` | Container resource requests and limits for `teams-cas`. [Reference][resources]. |
| casSettings.secretEnv | object | `{}` | Secret variables to be passed to the `teams-cas` containers. |
| casSettings.securityContext | object | `{}` | Container security configuration for `teams-cas`. [Reference][container-security-context]. |
| casSettings.service.annotations | object | `{}` | Service annotations for `teams-cas`. [Reference][annotations]. |
| casSettings.service.containerPort | int | `3000` | Service container port for `teams-cas`. |
| casSettings.service.name | string | `"teams-cas"` | Service name. |
| casSettings.service.nodePort | int | `nil` | Service nodePort set only when `casSettings.service.type: NodePort` for `teams-cas`. |
| casSettings.service.port | int | `80` | Service port. |
| casSettings.service.shortname | string | `"teams-cas"` | Port name (maximum length is 15 characters) for `teams-cas`. [Reference][ports]. |
| casSettings.service.type | string | `"ClusterIP"` | Service type for `teams-cas`. [Reference][service-type]. |
| casSettings.startup.failureThreshold | int | `5` | Number of times to retry the startup probe for the `teams-cas`. [Reference][probes]. |
| casSettings.startup.periodSeconds | int | `30` | How often (in seconds) to perform the startup probe for `teams-cas`. [Reference][probes]. |
| casSettings.startup.timeoutSeconds | int | `5` | Timeout for the startup probe for the `teams-cas`. [Reference][probes]. |
| casSettings.tolerations | list | `[]` | Allow the k8s scheduler to schedule `teams-cas` pods with matching taints. [Reference][taints-and-tolerations]. |
| casSettings.topologySpreadConstraints | list | `[]` | Control how Pods are spread across your distributed footprint. Label selectors will be defaulted to those of the `teams-cas` deployment. [Reference][topology-spread-constraints]. |
| casSettings.updateStrategy | object | `{"type":"RollingUpdate"}` | Control how `teams-cas` pods are redeployed during an upgrade. [Reference][upgrade-strategies] |
| casSettings.volumeMounts | list | `[]` | Volume mounts for `teams-cas`. [Reference][volumes]. |
| casSettings.volumes | list | `[]` | Volumes for `teams-cas`. [Reference][volumes]. |
| delegatedOperatorDeployments.deployments | object | `{"teamsDoCpuDefault":{"enabled":false,"env":{"FIFTYONE_MEDIA_CACHE_DIR":"/opt/media_cache","FIFTYONE_MEDIA_CACHE_SIZE_BYTES":"2147483648"},"replicaCount":1,"resources":{"limits":{"cpu":4,"ephemeral-storage":"1Gi","memory":"16Gi"},"requests":{"cpu":4,"ephemeral-storage":"1Gi","memory":"16Gi"}},"volumeMounts":[{"mountPath":"/dev/shm","name":"shm-vol"},{"mountPath":"/opt/media_cache","name":"memory-media-cache-vol"}],"volumes":[{"emptyDir":{"medium":"Memory","sizeLimit":"2Gi"},"name":"shm-vol"},{"emptyDir":{"medium":"Memory","sizeLimit":"2.5Gi"},"name":"memory-media-cache-vol"}]}}` | Additional deployments to configure. Each template will use .Values.delegatedOperatorDeployments.template as a base. Each template value may be overridden. Maps/dictionaries will be merged key-wise, with the deployment instance taking precedence. List values will not be merged, but be overridden completely by the deployment instance. |
| delegatedOperatorDeployments.deployments.teamsDoCpuDefault | object | `{"enabled":false,"env":{"FIFTYONE_MEDIA_CACHE_DIR":"/opt/media_cache","FIFTYONE_MEDIA_CACHE_SIZE_BYTES":"2147483648"},"replicaCount":1,"resources":{"limits":{"cpu":4,"ephemeral-storage":"1Gi","memory":"16Gi"},"requests":{"cpu":4,"ephemeral-storage":"1Gi","memory":"16Gi"}},"volumeMounts":[{"mountPath":"/dev/shm","name":"shm-vol"},{"mountPath":"/opt/media_cache","name":"memory-media-cache-vol"}],"volumes":[{"emptyDir":{"medium":"Memory","sizeLimit":"2Gi"},"name":"shm-vol"},{"emptyDir":{"medium":"Memory","sizeLimit":"2.5Gi"},"name":"memory-media-cache-vol"}]}` | Default (CPU-only) delegated operator runner. Defaults to an 4vCPU, 16Gi RAM runner. The deployment is backed with a 2.5Gi in-memory volume for caching media and an extra 2Gi of shared memory. |
| delegatedOperatorDeployments.template | object | `{"affinity":{},"deploymentAnnotations":{},"description":"","env":{"FIFTYONE_DELEGATED_OPERATION_LOG_PATH":"","FIFTYONE_INTERNAL_SERVICE":true,"FIFTYONE_MEDIA_CACHE_SIZE_BYTES":-1},"image":{"pullPolicy":"Always","repository":"voxel51/fiftyone-teams-cv-full","tag":""},"labels":{},"liveness":{"failureThreshold":5,"periodSeconds":30,"timeoutSeconds":30},"nodeSelector":{},"podAnnotations":{},"podDisruptionBudget":{"enabled":false,"minAvailable":null},"podSecurityContext":{"fsGroup":1000,"runAsGroup":1000,"runAsNonRoot":true,"runAsUser":1000},"readiness":{"failureThreshold":5,"periodSeconds":30,"timeoutSeconds":30},"replicaCount":3,"resources":{"limits":{},"requests":{}},"secretEnv":{},"securityContext":{},"startup":{"failureThreshold":5,"periodSeconds":30,"timeoutSeconds":30},"tolerations":[],"topologySpreadConstraints":[],"updateStrategy":{"type":"RollingUpdate"},"volumeMounts":[],"volumes":[]}` | A common template applied to all deployments. Each deployment can then override individual fields as needed by the operator. |
| delegatedOperatorDeployments.template.affinity | object | `{}` | Affinity and anti-affinity for `delegated-operator-executor`. [Reference][affinity]. |
| delegatedOperatorDeployments.template.deploymentAnnotations | object | `{}` | Annotations for the `teams-do` deployment. [Reference][annotations]. |
| delegatedOperatorDeployments.template.description | string | `""` | A description for the delegated operator instance. This is unused in the template context. Each operator should either set their own description or, optionally, use the default. If unset at the operator context, it will be defaulted to `Long running operations delegated to $name` where `$name` is the name of the Deployment object. |
| delegatedOperatorDeployments.template.env.FIFTYONE_DELEGATED_OPERATION_LOG_PATH | string | `""` | Full path to a network-mounted file system or a cloud storage path to use for storing logs generated by delegated operation runs, one file per job. The default `""` means log upload is disabled. |
| delegatedOperatorDeployments.template.env.FIFTYONE_INTERNAL_SERVICE | bool | `true` | Whether the SDK is running in an internal service context. When running in FiftyOne Enterprise, set to `true`. |
| delegatedOperatorDeployments.template.env.FIFTYONE_MEDIA_CACHE_SIZE_BYTES | int | `-1` | Set the media cache size (in bytes) for the local FiftyOne Delegated Operator Executor processes. When not set, the app's default value is 32 GiB. `-1` disables the media cache garbage collection (and cache size is unlimited). |
| delegatedOperatorDeployments.template.image.pullPolicy | string | `"Always"` | Instruct when the kubelet should pull (download) the specified image. One of `IfNotPresent`, `Always` or `Never`. [Reference][image-pull-policy]. |
| delegatedOperatorDeployments.template.image.repository | string | `"voxel51/fiftyone-teams-cv-full"` | Container image for `delegated-operator-executor`. |
| delegatedOperatorDeployments.template.image.tag | string | `""` | Image tag for `delegated-operator-executor`. Defaults to the chart version. |
| delegatedOperatorDeployments.template.labels | object | `{}` | Additional labels for the `delegated-operator-executor` related objects. [Reference][labels-and-selectors]. |
| delegatedOperatorDeployments.template.liveness.failureThreshold | int | `5` | Number of times to retry the liveness probe for the `teams-do`. [Reference][probes]. |
| delegatedOperatorDeployments.template.liveness.periodSeconds | int | `30` | How often (in seconds) to perform the liveness probe for `teams-do`. [Reference][probes]. |
| delegatedOperatorDeployments.template.liveness.timeoutSeconds | int | `30` | Timeout for the liveness probe for the `teams-do`. [Reference][probes]. |
| delegatedOperatorDeployments.template.nodeSelector | object | `{}` | nodeSelector for `delegated-operator-executor`. [Reference][node-selector]. |
| delegatedOperatorDeployments.template.podAnnotations | object | `{}` | Annotations for delegated-operator-executor pods. [Reference][annotations]. |
| delegatedOperatorDeployments.template.podDisruptionBudget.enabled | bool | `false` | Whether a pod disruption budget is enabled for `teams-plugins`. |
| delegatedOperatorDeployments.template.podDisruptionBudget.minAvailable | string | `nil` | Sets the minimum available or maximum unavailable replicas for the deployment object. Either integers or percentages supported. `maxUnavailable` is also supported, however, only one setting can be used at a time. If both are set, `minAvailable` will be preferred. |
| delegatedOperatorDeployments.template.podSecurityContext | object | `{"fsGroup":1000,"runAsGroup":1000,"runAsNonRoot":true,"runAsUser":1000}` | Pod-level security attributes and common container settings for `delegated-operator-executor`. [Reference][security-context]. UID/GID 1000 matches the image; set explicitly to satisfy PSA `restricted`. |
| delegatedOperatorDeployments.template.readiness.failureThreshold | int | `5` | Number of times to retry the readiness probe for the `teams-do`. [Reference][probes]. |
| delegatedOperatorDeployments.template.readiness.periodSeconds | int | `30` | How often (in seconds) to perform the readiness probe for `teams-do`. [Reference][probes]. |
| delegatedOperatorDeployments.template.readiness.timeoutSeconds | int | `30` | Timeout for the readiness probe for the `teams-do`. [Reference][probes]. |
| delegatedOperatorDeployments.template.replicaCount | int | `3` | Number of pods in the delegated-operator-executor deployment's ReplicaSet. This should not exceed the value set in the deployment's license file for  max concurrent delegated operators, which defaults to 3. |
| delegatedOperatorDeployments.template.resources | object | `{"limits":{},"requests":{}}` | Container resource requests and limits for `delegated-operator-executor`. [Reference][resources]. |
| delegatedOperatorDeployments.template.secretEnv | object | `{}` | Secret variables to be passed to the delegated-operator-executor containers. |
| delegatedOperatorDeployments.template.securityContext | object | `{}` | Container security configuration for `delegated-operator-executor`. [Reference][container-security-context]. |
| delegatedOperatorDeployments.template.startup.failureThreshold | int | `5` | Number of times to retry the startup probe for the `teams-do`. [Reference][probes]. |
| delegatedOperatorDeployments.template.startup.periodSeconds | int | `30` | How often (in seconds) to perform the startup probe for `teams-do`. [Reference][probes]. |
| delegatedOperatorDeployments.template.startup.timeoutSeconds | int | `30` | Timeout for the startup probe for the `teams-do`. [Reference][probes]. |
| delegatedOperatorDeployments.template.tolerations | list | `[]` | Allow the k8s scheduler to schedule delegated-operator-executor pods with matching taints. [Reference][taints-and-tolerations]. |
| delegatedOperatorDeployments.template.topologySpreadConstraints | list | `[]` | Control how Pods are spread across your distributed footprint. Label selectors will be defaulted to those of the `teams-do` deployment(s). [Reference][topology-spread-constraints]. |
| delegatedOperatorDeployments.template.updateStrategy | object | `{"type":"RollingUpdate"}` | Control how `teams-do` pods are redeployed during an upgrade. [Reference][upgrade-strategies] |
| delegatedOperatorDeployments.template.volumeMounts | list | `[]` | Volume mounts for delegated-operator-executor pods. [Reference][volumes]. |
| delegatedOperatorDeployments.template.volumes | list | `[]` | Volumes for `delegated-operator-executor`. [Reference][volumes]. |
| delegatedOperatorJobTemplates.configMap.annotations | object | `{}` | ConfigMap annotations. [Reference][annotations]. |
| delegatedOperatorJobTemplates.configMap.create | bool | `true` | Controls whether to create the `ConfigMap` named `delegatedOperatorJobTemplates.configMap.name`. |
| delegatedOperatorJobTemplates.configMap.labels | object | `{}` | Additional labels for the generated `ConfigMap`. [Reference][labels-and-selectors]. |
| delegatedOperatorJobTemplates.configMap.name | string | `""` | Name of the `ConfigMap` (existing or to be created) in the namespace `namespace.name` used for DO templates. Defaults to `release-name-fiftyone-teams-app-do-templates`. |
| delegatedOperatorJobTemplates.jobs | object | `{}` | On-Demand Delegated Operator Jobs. |
| delegatedOperatorJobTemplates.serviceOrchestrators | object | two chart-managed orchestrators (see values.yaml) | On-Demand Service Orchestrators for the `kubernetes-service` environment (long-lived push services). Each entry renders a jinja2 `Pod` manifest into the same `ConfigMap` as `jobs`, merged over `template` with the same logic (job-only fields do not apply). Entries also accept `description`, `registerOrchestrator`, and a `services` map of the service definitions the orchestrator runs, whose identity fields are derived from the map keys. @schema type: object properties: {} @schema |
| delegatedOperatorJobTemplates.template | object | `{"activeDeadlineSeconds":null,"affinity":{},"backoffLimit":null,"completions":null,"containerSecurityContext":{},"env":{"FIFTYONE_DELEGATED_OPERATION_LOG_PATH":"","FIFTYONE_MEDIA_CACHE_SIZE_BYTES":-1},"image":{"pullPolicy":"Always","repository":"voxel51/fiftyone-teams-cv-full","tag":""},"jobAnnotations":{},"labels":{},"nodeSelector":{},"podAnnotations":{},"podSecurityContext":{"fsGroup":1000,"runAsGroup":1000,"runAsNonRoot":true,"runAsUser":1000},"registerOrchestrator":true,"resources":{"limits":{},"requests":{}},"secretEnv":{},"tolerations":[],"ttlSecondsAfterFinished":null,"volumeMounts":[],"volumes":[]}` | A common template applied to all deployments. Each deployment can then override individual fields as needed by the operator. |
| delegatedOperatorJobTemplates.template.activeDeadlineSeconds | optional | `nil` | Maximum of seconds a job should be able to run. [Reference][job-termination-and-cleanup]. |
| delegatedOperatorJobTemplates.template.affinity | object | `{}` | Affinity and anti-affinity for `delegated-operator-executor`. [Reference][affinity]. |
| delegatedOperatorJobTemplates.template.backoffLimit | optional | `nil` | Amount of retries for the job to try before being marked as "Failed". [Reference][job-backoff-failure-policy]. |
| delegatedOperatorJobTemplates.template.completions | optional | `nil` | Number of completions to run before marking the job as "Completed". [Reference][job-termination-and-cleanup]. |
| delegatedOperatorJobTemplates.template.containerSecurityContext | object | `{}` | Container security configuration for generated delegated-operator containers. [Reference][container-security-context]. |
| delegatedOperatorJobTemplates.template.env.FIFTYONE_DELEGATED_OPERATION_LOG_PATH | string | `""` | Full path to a network-mounted file system or a cloud storage path to use for storing logs generated by delegated operation runs, one file per job. The default `""` means log upload is disabled. |
| delegatedOperatorJobTemplates.template.env.FIFTYONE_MEDIA_CACHE_SIZE_BYTES | int | `-1` | Set the media cache size (in bytes) for the local FiftyOne Delegated Operator Executor processes. When not set, the app's default value is 32 GiB. `-1` disables the media cache garbage collection (and cache size is unlimited). |
| delegatedOperatorJobTemplates.template.image.pullPolicy | string | `"Always"` | Instruct when the kubelet should pull (download) the specified image. One of `IfNotPresent`, `Always` or `Never`. [Reference][image-pull-policy]. |
| delegatedOperatorJobTemplates.template.image.repository | string | `"voxel51/fiftyone-teams-cv-full"` | Container image for `delegated-operator-executor`. |
| delegatedOperatorJobTemplates.template.image.tag | string | `""` | Image tag for `delegated-operator-executor`. Defaults to the chart version. |
| delegatedOperatorJobTemplates.template.jobAnnotations | object | `{}` | Annotations for the `teams-do` deployment. [Reference][annotations]. |
| delegatedOperatorJobTemplates.template.labels | object | `{}` | Additional labels for the `delegated-operator-executor` related objects. [Reference][labels-and-selectors]. |
| delegatedOperatorJobTemplates.template.nodeSelector | object | `{}` | nodeSelector for `delegated-operator-executor`. [Reference][node-selector]. |
| delegatedOperatorJobTemplates.template.podAnnotations | object | `{}` | Annotations for delegated-operator-executor pods. [Reference][annotations]. |
| delegatedOperatorJobTemplates.template.podSecurityContext | object | `{"fsGroup":1000,"runAsGroup":1000,"runAsNonRoot":true,"runAsUser":1000}` | Pod-level security attributes and common container settings for `delegated-operator-executor`. [Reference][security-context]. UID/GID 1000 matches the image; set explicitly to satisfy PSA `restricted`. |
| delegatedOperatorJobTemplates.template.registerOrchestrator | bool | `true` | Controls whether a post-install/post-upgrade hook seeding Job registers an orchestrator in MongoDB for each entry under `jobs` and `services` Individual entries may override this with their own `registerOrchestrator` key. See `./templates/seed-orchestrators-job.yaml` and `./files/seed_orchestrators.py`. |
| delegatedOperatorJobTemplates.template.resources | object | `{"limits":{},"requests":{}}` | Container resource requests and limits for `delegated-operator-executor`. [Reference][resources]. |
| delegatedOperatorJobTemplates.template.secretEnv | object | `{}` | Secret variables to be passed to the delegated-operator-executor containers. |
| delegatedOperatorJobTemplates.template.tolerations | list | `[]` | Allow the k8s scheduler to schedule delegated-operator-executor pods with matching taints. [Reference][taints-and-tolerations]. |
| delegatedOperatorJobTemplates.template.ttlSecondsAfterFinished | optional | `nil` | Number of seconds for a job to sit idle before being automatically removed. [Reference][job-termination-and-cleanup]. |
| delegatedOperatorJobTemplates.template.volumeMounts | list | `[]` | Volume mounts for delegated-operator-executor pods. [Reference][volumes]. |
| delegatedOperatorJobTemplates.template.volumes | list | `[]` | Volumes for `delegated-operator-executor`. [Reference][volumes]. |
| fiftyoneLicenseSecrets | list | `["fiftyone-license"]` | List of secrets for FiftyOne Enterprise Licenses (one per org) |
| fiftyoneMq.enabled | bool | `true` | Controls whether the queue Redis and the `FIFTYONE_MQ_REDIS_URL` environment variable are rendered. On by default, paired with `activitySettings.enabled`. |
| fiftyoneMq.redis.containerSecurityContext | object | `{}` | Security context for the Redis container. [Reference][container-security-context]. |
| fiftyoneMq.redis.enabled | bool | `true` | Controls whether the bundled Redis Deployment and Service are rendered. Set to `false` when using `fiftyoneMq.redis.external.url`. |
| fiftyoneMq.redis.external.url | string | `""` | URL of an external Redis. When set, the bundled Redis is not rendered and the workloads are wired to this URL instead. The instance must use the `noeviction` maxmemory policy. An evicting policy drops queued jobs. |
| fiftyoneMq.redis.image | string | `"redis:8-alpine"` | Redis image for the bundled queue backend. |
| fiftyoneMq.redis.maxmemory | string | `"200mb"` | Memory limit for the bundled Redis. |
| fiftyoneMq.redis.persistence.enabled | bool | `true` | Whether to provision a `PersistentVolumeClaim` for the bundled queue Redis `/data` directory, where its append-only file (AOF) lives. Defaults to `true` to prevent queued activities from being lost on pod reschedules. Disabling it writes the AOF to an `emptyDir`, which survives a container restart but is lost on a pod reschedule (node drain, eviction, `kubectl delete pod`, chart upgrade). Requires a default `StorageClass`, or set `storageClass` / `existingClaim`.  When overriding `fiftyoneMq.redis.podSecurityContext`, keep `fsGroup` set to the image's redis GID so the mounted `/data` stays writable.  This bounds one loss window rather than making the pipeline durable end to end: the in-process emit buffer is cleared when an enqueue fails, and enqueuing is not atomic with the domain change the event describes. Tracked as `FOEPD-4411`. |
| fiftyoneMq.redis.persistence.existingClaim | string | `""` | Name of an existing `PersistentVolumeClaim` (in `namespace.name`) to bind the queue Redis to. When set, `size` and `storageClass` are ignored. Has no effect when `persistence.enabled` is `false`. |
| fiftyoneMq.redis.persistence.size | string | `"1Gi"` | Storage size for the queue Redis `PersistentVolumeClaim`. The AOF holds in-flight jobs rather than event history, so this only needs to cover the queue's peak backlog. |
| fiftyoneMq.redis.persistence.storageClass | string | `""` | `StorageClass` name for the queue Redis `PersistentVolumeClaim`. Leave unset to use the cluster's default `StorageClass`. |
| fiftyoneMq.redis.podSecurityContext | object | `{"fsGroup":999,"runAsGroup":999,"runAsNonRoot":true,"runAsUser":999}` | Pod-level security attributes for the queue Redis. UID 999 matches the `redis` user in the `redis:8-alpine` image; `runAsGroup` and `fsGroup` set GID 999 so the mounted `/data` volume is group-writable. The `redis:8` entrypoint no longer chowns a data directory holding anything besides `*.rdb` and `appendonlydir`, so a fresh volume with `lost+found` stays root-owned without these. `fsGroup` only takes effect when the volume's storage driver applies it; CSI drivers with `fsGroupPolicy: None` do not, so on such storage make `/data` writable by UID 999 before Redis starts. [Reference][security-context]. |
| fiftyoneMq.redis.resources | object | `{}` | Resources for the Redis container. [Reference][resources]. |
| imagePullSecrets | list | `[]` | Container image registry keys. [Reference][image-pull-secrets]. |
| ingress.annotations | object | `{}` | Ingress annotations. [Reference][annotations]. |
| ingress.api | object | `{"path":"/*","pathType":"ImplementationSpecific"}` | The ingress rule values for teams-api, when `apiSettings.dnsName` is not empty. [Reference][ingress-rules]. |
| ingress.className | string | `""` | Name of the ingress class.  When empty, a default Ingress class should be defined. When not empty, this value will be the Ingress class name. [Reference][ingress-default-ingress-class] |
| ingress.enabled | bool | `true` | Controls whether to create the ingress. When `false`, uses a pre-existing ingress. [Reference][ingress]. |
| ingress.labels | object | `{}` | Additional labels for the ingress. [Reference][labels-and-selectors]. |
| ingress.paths | list | `[{"path":"/cas","pathType":"Prefix","serviceName":"teams-cas","servicePort":80},{"path":"/*","pathType":"ImplementationSpecific","serviceName":"teams-app","servicePort":80}]` | Additional ingress rules for the host `teamsAppSettings.dnsName` for the chart managed ingress (when `ingress.enabled: true`). [Reference][ingress-rules]. |
| ingress.paths[0] | object | `{"path":"/cas","pathType":"Prefix","serviceName":"teams-cas","servicePort":80}` | Ingress path for teams-cas |
| ingress.paths[0].pathType | string | `"Prefix"` | Ingress path type |
| ingress.paths[0].serviceName | string | `"teams-cas"` | Ingress path service name |
| ingress.paths[0].servicePort | int | `80` | Ingress path service port |
| ingress.paths[1] | object | `{"path":"/*","pathType":"ImplementationSpecific","serviceName":"teams-app","servicePort":80}` | Ingress path for teams-app |
| ingress.paths[1].pathType | string | `"ImplementationSpecific"` | Ingress path type |
| ingress.paths[1].serviceName | string | `"teams-app"` | Ingress path service name |
| ingress.paths[1].servicePort | int | `80` | Ingress path service port |
| ingress.tlsEnabled | bool | `true` | Controls whether the chart managed ingress contains a `spec.tls` stanza. |
| ingress.tlsSecretName | string | `"fiftyone-teams-tls-secret"` | Name of secret containing TLS certificate for `teams-app`. Certificate should contain the host names `apiSettings.dnsName` and `teamsAppSettings.dnsName`. When `ingress.tlsEnabled=True`, sets's the value of ingress' `spec.tls[0].secretName`. |
| namespace.create | bool | `false` | Controls whether to create the namespace. When `false`, the namespace must already exists. |
| namespace.name | string | `"fiftyone-teams"` | The namespace name used for chart resources. |
| pluginsSettings.affinity | object | `{}` | Affinity and anti-affinity for `teams-plugins`. [Reference][affinity]. |
| pluginsSettings.autoscaling.enabled | bool | `false` | Controls horizontal pod autoscaling for `teams-plugins`. [Reference][autoscaling]. |
| pluginsSettings.autoscaling.maxReplicas | int | `20` | Maximum replicas for horizontal pod autoscaling for `teams-plugins`. |
| pluginsSettings.autoscaling.minReplicas | int | `2` | Minimum Replicas for horizontal pod autoscaling for `teams-plugins`. |
| pluginsSettings.autoscaling.targetCPUUtilizationPercentage | int | `80` | Percent CPU utilization for autoscaling for `teams-plugins`. |
| pluginsSettings.autoscaling.targetMemoryUtilizationPercentage | int | `80` | Percent memory utilization for autoscaling for `teams-plugins`. |
| pluginsSettings.deploymentAnnotations | object | `{}` | Annotations for the `teams-plugins` deployment. [Reference][annotations]. |
| pluginsSettings.enabled | bool | `false` | Controls whether to create a dedicated `teams-plugins` deployment. |
| pluginsSettings.env.FIFTYONE_CAS_SERVICE_AUTH_MODE | string | `"insecure-dev"` | How `teams-plugins` authenticates to CAS's internal key-resolution endpoint (used when the agent gateway resolves an agent-scoped token). `insecure-dev` is the only option that works without a GCP service account, and the default; it accepts a self-asserted service name, so deployments relying on it must restrict network access to CAS's internal endpoint at the cluster or network layer. |
| pluginsSettings.env.FIFTYONE_INTERNAL_SERVICE | bool | `true` | Whether the SDK is running in an internal service context. When running in FiftyOne Enterprise, set to `true`. |
| pluginsSettings.env.FIFTYONE_MEDIA_CACHE_APP_IMAGES | bool | `false` | Controls whether cloud media images will be downloaded and added to the local cache upon viewing media in the app. |
| pluginsSettings.env.FIFTYONE_MEDIA_CACHE_SIZE_BYTES | int | `-1` | Set the media cache size (in bytes) for the local FiftyOne Plugins processes. When not set, the app's default value is 32 GiB. `-1` disables the media cache garbage collection (and cache size is unlimited). |
| pluginsSettings.image.pullPolicy | string | `"Always"` | Instruct when the kubelet should pull (download) the specified image. One of `IfNotPresent`, `Always` or `Never`. [Reference][image-pull-policy]. |
| pluginsSettings.image.repository | string | `"voxel51/fiftyone-app"` | Container image for `teams-plugins`. |
| pluginsSettings.image.tag | string | `""` | Image tag for `teams-plugins`. Defaults to the chart version. |
| pluginsSettings.initContainers.containerSecurityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"runAsNonRoot":true,"runAsUser":1000}` | Container security configuration for `teams-plugins` `initContainers`. [Reference][container-security-context]. |
| pluginsSettings.initContainers.enabled | bool | `true` | Whether to enable init containers for `teams-plugins`. [Reference][init-containers]. |
| pluginsSettings.initContainers.image.repository | string | `"docker.io/busybox"` | Init container images repositories for `teams-plugins`. [Reference][init-containers]. |
| pluginsSettings.initContainers.image.tag | string | `"stable-glibc"` | Init container images tags for `teams-plugins`. [Reference][init-containers]. |
| pluginsSettings.initContainers.resources | object | `{"limits":{"cpu":"10m","ephemeral-storage":"64Mi","memory":"128Mi"},"requests":{"cpu":"10m","ephemeral-storage":"64Mi","memory":"128Mi"}}` | Container resource requests and limits for the `teams-plugins` `initContainers`. [Reference][resources]. |
| pluginsSettings.labels | object | `{}` | Additional labels for the `teams-plugins` related objects. [Reference][labels-and-selectors]. |
| pluginsSettings.liveness.failureThreshold | int | `5` | Number of times to retry the liveness probe for the `teams-plugins`. [Reference][probes]. |
| pluginsSettings.liveness.periodSeconds | int | `15` | How often (in seconds) to perform the liveness probe for `teams-plugins`. [Reference][probes]. |
| pluginsSettings.liveness.timeoutSeconds | int | `5` | Timeout for the liveness probe for the `teams-plugins`. [Reference][probes]. |
| pluginsSettings.nodeSelector | object | `{}` | nodeSelector for `teams-plugins`. [Reference][node-selector]. |
| pluginsSettings.podAnnotations | object | `{}` | Annotations for `teams-plugins` pods. [Reference][annotations]. |
| pluginsSettings.podDisruptionBudget | object | `{"enabled":false,"minAvailable":null}` | Pod Disruption Budget for pods for `teams-plugins`. [Reference][pod-disruption-budget]. |
| pluginsSettings.podDisruptionBudget.enabled | bool | `false` | Whether a pod disruption budget is enabled for `teams-plugins`. |
| pluginsSettings.podDisruptionBudget.minAvailable | string | `nil` | Sets the minimum available or maximum unavailable replicas for the deployment object. Either integers or percentages supported. `maxUnavailable` is also supported, however, only one setting can be used at a time. If both are set, `minAvailable` will be preferred. |
| pluginsSettings.podSecurityContext | object | `{"fsGroup":1000,"runAsGroup":1000,"runAsNonRoot":true,"runAsUser":1000}` | Pod-level security attributes and common container settings for `teams-plugins`. [Reference][security-context]. UID/GID 1000 matches the image; set explicitly to satisfy PSA `restricted`. |
| pluginsSettings.readiness.failureThreshold | int | `5` | Number of times to retry the readiness probe for the `teams-plugins`. [Reference][probes]. |
| pluginsSettings.readiness.periodSeconds | int | `15` | How often (in seconds) to perform the readiness probe for `teams-plugins`. [Reference][probes]. |
| pluginsSettings.readiness.timeoutSeconds | int | `5` | Timeout for the readiness probe for the `teams-plugins`. [Reference][probes]. |
| pluginsSettings.replicaCount | int | `2` | Number of pods in the `teams-plugins` deployment's ReplicaSet. Ignored when `pluginsSettings.autoscaling.enabled: true`. [Reference][deployment]. |
| pluginsSettings.resources | object | `{"limits":{},"requests":{}}` | Container resource requests and limits for `teams-plugins`. [Reference][resources]. |
| pluginsSettings.secretEnv | object | `{}` | Secret variables to be passed to the `teams-plugins` containers. |
| pluginsSettings.securityContext | object | `{}` | Container security configuration for `teams-plugins`. [Reference][container-security-context]. |
| pluginsSettings.service.annotations | object | `{}` | Service annotations for `teams-plugins`. [Reference][annotations]. |
| pluginsSettings.service.containerPort | int | `5151` | Service container port for `teams-plugins`. |
| pluginsSettings.service.name | string | `"teams-plugins"` | Service name. |
| pluginsSettings.service.nodePort | int | `nil` | Service nodePort set only when `pluginsSettings.service.type: NodePort` for `teams-plugins`. |
| pluginsSettings.service.port | int | `80` | Service port. |
| pluginsSettings.service.shortname | string | `"teams-plugins"` | Port name (maximum length is 15 characters) for `teams-plugins`. [Reference][ports]. |
| pluginsSettings.service.type | string | `"ClusterIP"` | Service type for `teams-plugins`. [Reference][service-type]. |
| pluginsSettings.startup.failureThreshold | int | `5` | Number of times to retry the startup probe for the `teams-plugins`. [Reference][probes]. |
| pluginsSettings.startup.periodSeconds | int | `30` | How often (in seconds) to perform the startup probe for `teams-plugins`. [Reference][probes]. |
| pluginsSettings.startup.timeoutSeconds | int | `5` | Timeout for the startup probe for the `teams-plugins`. [Reference][probes]. |
| pluginsSettings.tolerations | list | `[]` | Allow the k8s scheduler to schedule `teams-plugins` pods with matching taints. [Reference][taints-and-tolerations]. |
| pluginsSettings.topologySpreadConstraints | list | `[]` | Control how Pods are spread across your distributed footprint. Label selectors will be defaulted to those of the `teams-plugins` deployment. [Reference][topology-spread-constraints]. |
| pluginsSettings.updateStrategy | object | `{"type":"RollingUpdate"}` | Control how `teams-plugins` pods are redeployed during an upgrade. [Reference][upgrade-strategies] |
| pluginsSettings.volumeMounts | list | `[]` | Volume mounts for `teams-plugins` pods. [Reference][volumes]. |
| pluginsSettings.volumes | list | `[]` | Volumes for `teams-plugins`. [Reference][volumes]. |
| secret.create | bool | `true` | Controls whether to create the secret named `secret.name`. |
| secret.fiftyone.encryptionKey | string | `""` | Encryption key for storage credentials. [Reference][fiftyone-encryption-key]. |
| secret.fiftyone.fiftyoneAuthSecret | string | `""` | A randomly generated string for CAS Authentication. This can be any string you care to use generated by any mechanism you   prefer. This is used for inter-service authentication and for the SuperUser to  authenticate at the CAS UI to configure the Central Authentication Service. |
| secret.fiftyone.fiftyoneDatabaseName | string | `""` | MongoDB Database Name for FiftyOne Enterprise. |
| secret.fiftyone.mongodbConnectionString | string | `""` | MongoDB Connection String. [Reference][mongodb-connection-string]. |
| secret.labels | object | `{}` | Additional labels for the generated secret. [Reference][labels-and-selectors]. |
| secret.name | string | `"fiftyone-teams-secrets"` | Name of the secret (existing or to be created) in the namespace `namespace.name`. |
| serviceAccount.annotations | object | `{}` | Service Account annotations. [Reference][annotations]. |
| serviceAccount.create | bool | `true` | Controls whether to create the service account named `serviceAccount.name`. |
| serviceAccount.labels | object | `{}` | Additional labels for the generated service account. [Reference][labels-and-selectors]. |
| serviceAccount.name | string | `"fiftyone-teams"` | Name of the service account (existing or to be created) in the namespace `namespace.name` used for deployments. [Reference][service-account]. |
| teamsAppSettings.affinity | object | `{}` | Affinity and anti-affinity for `teams-app`.  [Reference][affinity]. |
| teamsAppSettings.autoscaling.enabled | bool | `false` | Controls horizontal pod autoscaling for `teams-app`.  [Reference][autoscaling]. |
| teamsAppSettings.autoscaling.maxReplicas | int | `5` | Maximum Replicas for horizontal autoscaling for `teams-app`. |
| teamsAppSettings.autoscaling.minReplicas | int | `2` | Minimum Replicas for horizontal autoscaling for `teams-app`. |
| teamsAppSettings.autoscaling.targetCPUUtilizationPercentage | int | `80` | Percent CPU utilization for autoscaling for `teams-app`. |
| teamsAppSettings.autoscaling.targetMemoryUtilizationPercentage | int | `80` | Percent memory utilization for autoscaling for `teams-app`. |
| teamsAppSettings.deploymentAnnotations | object | `{}` | Annotations for the `teams-app` `Deployment`. [Reference][annotations]. |
| teamsAppSettings.dnsName | string | `""` | DNS Name for the `teams-app` service. Used in the chart managed ingress (`spec.tls.hosts` and `spec.rules[0].host`) |
| teamsAppSettings.env.APP_USE_HTTPS | bool | `true` | Controls the protocol of the `teams-app`.  Configure your ingress to match. When `true`, uses the https protocol. When `false`, uses the http protocol. |
| teamsAppSettings.env.FIFTYONE_APP_ALLOW_MEDIA_EXPORT | bool | `true` | When `false`, disables media export options |
| teamsAppSettings.env.FIFTYONE_APP_ANONYMOUS_ANALYTICS_ENABLED | bool | `true` | Controls whether anonymous analytics are captured for the application. Set to false to opt-out of anonymous analytics. |
| teamsAppSettings.env.FIFTYONE_APP_DEPLOYMENT_CHARACTERISTICS | string | `"kubernetes"` | Deployment characteristics for the `teams-app`. `kubernetes`: Indicates the app is running in a Kubernetes environment. `docker`: Indicates the app is running in a Docker environment. `kubernetes,managed`: Indicates the app is running in a managed Kubernetes environment |
| teamsAppSettings.env.FIFTYONE_APP_TEAMS_SDK_RECOMMENDED_VERSION | string | `"2.27.1"` | The recommended fiftyone SDK version that will be displayed in the install modal (i.e. `pip install ... fiftyone==2.27.1`). |
| teamsAppSettings.env.FIFTYONE_APP_THEME | string | `"dark"` | The default theme configuration. `dark`: Theme will be dark when user visits for the first time. `light`: Theme will be light theme when user visits for the first time. `always-dark`: Sets dark theme on each refresh (overrides user theme changes in the app). `always-light`: Sets light theme on each refresh (overrides user theme changes in the app). |
| teamsAppSettings.env.RECOIL_DUPLICATE_ATOM_KEY_CHECKING_ENABLED | bool | `false` | Disable duplicate atom/selector key checking that generated false-positive errors. [Reference][recoil-env]. |
| teamsAppSettings.fiftyoneApiOverride | string | `""` | Overrides the `FIFTYONE_API_URI` environment variable. When set `FIFTYONE_API_URI` controls the value shown in the API Key Modal providing guidance for connecting to the FiftyOne Enterprise API. `FIFTYONE_API_URI` uses the value from apiSettings.dnsName if it is set, or uses the teamsAppSettings.dnsName |
| teamsAppSettings.image.pullPolicy | string | `"Always"` | Instruct when the kubelet should pull (download) the specified image. One of `IfNotPresent`, `Always` or `Never`. Reference][image-pull-policy]. |
| teamsAppSettings.image.repository | string | `"voxel51/fiftyone-teams-app"` | Container image for `teams-app`. |
| teamsAppSettings.image.tag | string | `""` | Image tag for `teams-app`.  Defaults to the chart version. |
| teamsAppSettings.initContainers.containerSecurityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"runAsNonRoot":true,"runAsUser":1000}` | Container security configuration for `teams-app` `initContainers`. [Reference][container-security-context]. |
| teamsAppSettings.initContainers.enabled | bool | `true` | Whether to enable init containers for `teams-app`.  [Reference][init-containers]. |
| teamsAppSettings.initContainers.image.repository | string | `"docker.io/busybox"` | Init container images repositories for `teams-app`.  [Reference][init-containers]. |
| teamsAppSettings.initContainers.image.tag | string | `"stable-glibc"` | Init container images tags for `teams-app`.  [Reference][init-containers]. |
| teamsAppSettings.initContainers.resources | object | `{"limits":{"cpu":"10m","ephemeral-storage":"64Mi","memory":"128Mi"},"requests":{"cpu":"10m","ephemeral-storage":"64Mi","memory":"128Mi"}}` | Container resource requests and limits for the `teams-app` `initContainers`. [Reference][resources]. |
| teamsAppSettings.labels | object | `{}` | Additional labels for the `teams-app` related objects. [Reference][labels-and-selectors]. |
| teamsAppSettings.liveness.failureThreshold | int | `5` | Number of times to retry the liveness probe for the `teams-app`.  [Reference][probes]. |
| teamsAppSettings.liveness.periodSeconds | int | `15` | How often (in seconds) to perform the liveness probe for `teams-app`.  [Reference][probes]. |
| teamsAppSettings.liveness.timeoutSeconds | int | `5` | Timeout for the liveness probe for the `fiftyone-app`. [Reference][probes]. |
| teamsAppSettings.nodeSelector | object | `{}` | nodeSelector for `teams-app`.  [Reference][node-selector]. |
| teamsAppSettings.podAnnotations | object | `{}` | Annotations for `teams-app` pods. [Reference][annotations]. |
| teamsAppSettings.podDisruptionBudget | object | `{"enabled":false,"minAvailable":null}` | Pod Disruption Budget for pods for `teams-app`. [Reference][pod-disruption-budget]. |
| teamsAppSettings.podDisruptionBudget.enabled | bool | `false` | Whether a pod disruption budget is enabled for `teams-app`. |
| teamsAppSettings.podDisruptionBudget.minAvailable | string | `nil` | Sets the minimum available or maximum unavailable replicas for the deployment object. Either integers or percentages supported. `maxUnavailable` is also supported, however, only one setting can be used at a time. If both are set, `minAvailable` will be preferred. |
| teamsAppSettings.podSecurityContext | object | `{}` | Pod-level security attributes and common container settings for `teams-app`.  [Reference][security-context]. |
| teamsAppSettings.readiness.failureThreshold | int | `5` | Number of times to retry the readiness probe for the `teams-app`.  [Reference][probes]. |
| teamsAppSettings.readiness.periodSeconds | int | `15` | How often (in seconds) to perform the readiness probe for `teams-app`.  [Reference][probes]. |
| teamsAppSettings.readiness.timeoutSeconds | int | `5` | Timeout for the readiness probe for the `fiftyone-app`. [Reference][probes]. |
| teamsAppSettings.replicaCount | int | `2` | Number of pods in the `teams-app` deployment's ReplicaSet. Ignored when `teamsAppSettings.autoscaling.enabled: true`. [Reference][deployment]. |
| teamsAppSettings.resources | object | `{"limits":{},"requests":{}}` | Container resource requests and limits for `teams-app`.  [Reference][resources]. |
| teamsAppSettings.secretEnv | object | `{}` | Secret variables to be passed to the `teams-app` containers. |
| teamsAppSettings.securityContext | object | `{}` | Container security configuration for `teams-app`.  [Reference][container-security-context]. |
| teamsAppSettings.service.annotations | object | `{}` | Service annotations for `teams-app`.  [Reference][annotations]. |
| teamsAppSettings.service.containerPort | int | `3000` | Service container port for `teams-app`. |
| teamsAppSettings.service.name | string | `"teams-app"` | Service name. |
| teamsAppSettings.service.nodePort | int | `nil` | Service nodePort set only when `teamsAppSettings.service.type: NodePort` for `teams-app`. |
| teamsAppSettings.service.port | int | `80` | Service port. |
| teamsAppSettings.service.shortname | string | `"teams-app"` | Port name (maximum length is 15 characters) for `teams-app`.  [Reference][ports]. |
| teamsAppSettings.service.type | string | `"ClusterIP"` | Service type for `teams-app`.  [Reference][service-type]. |
| teamsAppSettings.startup.failureThreshold | int | `5` | Number of times to retry the startup probe for the `teams-app`.  [Reference][probes]. |
| teamsAppSettings.startup.periodSeconds | int | `30` | How often (in seconds) to perform the startup probe for `teams-app`.  [Reference][probes]. |
| teamsAppSettings.startup.timeoutSeconds | int | `5` | Timeout for the startup probe for the `fiftyone-app`. [Reference][probes]. |
| teamsAppSettings.tolerations | list | `[]` | Allow the k8s scheduler to schedule `teams-app` pods with matching taints. [Reference][taints-and-tolerations]. |
| teamsAppSettings.topologySpreadConstraints | list | `[]` | Control how Pods are spread across your distributed footprint. Label selectors will be defaulted to those of the `teams-app` deployment. [Reference][topology-spread-constraints]. |
| teamsAppSettings.updateStrategy | object | `{"type":"RollingUpdate"}` | Control how `teams-app` pods are redeployed during an upgrade. [Reference][upgrade-strategies] |
| teamsAppSettings.volumeMounts | list | `[]` | Volume mounts for `teams-app` pods. [Reference][volumes]. |
| teamsAppSettings.volumes | list | `[]` | Volumes for `teams-app` pods. [Reference][volumes]. |
| telemetry.enabled | bool | `true` | When `false`, no telemetry resources or sidecars are rendered and the FiftyOne UI's delegated-operator log viewer will be empty. |
| telemetry.rbac.create | bool | `true` | When `false`, the telemetry `Role`/`RoleBinding` granting the sidecar `pods/log` read access are not rendered. Set `false` only when the install identity cannot create namespaced RBAC AND `serviceAccounts` points at an existing account that already carries `pods/log` (e.g. the teams-api RBAC SA). On Kubernetes the sidecar tails container logs via the `pods/log` API; without this grant those calls return `403`, so the delegated-operator log viewer stays empty. The Settings → Monitoring → System Health dashboard is unaffected — metrics use the pod's shared process namespace, not the Kubernetes API. |
| telemetry.redis.containerSecurityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"readOnlyRootFilesystem":true}` | Container-level security attributes for the telemetry Redis. `readOnlyRootFilesystem` is safe because writes go to the `/data` volume. [Reference][container-security-context]. |
| telemetry.redis.external.url | string | `""` | URL of an external Redis to use instead of the bundled one (e.g. `redis://my-redis.example.com:6379`). |
| telemetry.redis.image | string | `"redis:8-alpine"` | Container image for the telemetry Redis Deployment. |
| telemetry.redis.maxmemory | string | `"400mb"` | `--maxmemory` flag passed to `redis-server`. |
| telemetry.redis.persistence.enabled | bool | `false` | Whether to provision a `PersistentVolumeClaim` for the bundled telemetry Redis. Defaults to `false` (emptyDir) so the chart installs without a default `StorageClass`. Archives flush to MongoDB every ~10 minutes, so a Redis pod restart only drops the in-window dashboard backscroll and any live op buffers. |
| telemetry.redis.persistence.existingClaim | string | `""` | Name of an existing `PersistentVolumeClaim` (in `namespace.name`) to bind the telemetry Redis to. When set, `size` and `storageClass` above are ignored. Has no effect when `persistence.enabled` is `false`. |
| telemetry.redis.persistence.size | string | `"1Gi"` | Storage size for the telemetry Redis `PersistentVolumeClaim`. |
| telemetry.redis.persistence.storageClass | string | `""` | `StorageClass` name for the telemetry Redis `PersistentVolumeClaim`. Leave unset to use the cluster's default `StorageClass`. |
| telemetry.redis.podSecurityContext | object | `{"fsGroup":999,"runAsGroup":999,"runAsNonRoot":true,"runAsUser":999}` | Pod-level security attributes for the telemetry Redis. UID 999 matches the `redis` user in the `redis:8-alpine` image (whose primary GID is 1000); `runAsGroup` and `fsGroup` set GID 999 so the mounted `/data` volume is group-writable. [Reference][security-context]. |
| telemetry.redis.resources | object | `{"limits":{"cpu":"250m","memory":"512Mi"},"requests":{"cpu":"250m","memory":"512Mi"}}` | Resource requests/limits for the telemetry Redis container. [Reference][resources]. |
| telemetry.serviceAccounts | list | `[]` | ServiceAccount names (in `namespace.name`) bound to the telemetry pod-logs Role. When empty, the RoleBinding binds the chart's main app service account. The teams-api sidecar uses the teams-api RBAC service account, which already grants `pods/log` GET via `api-role.yaml`. |
| telemetry.sidecar.extraVolumeMounts | list | `[]` | Additional volume mounts for the `telemetry-sidecar` container, e.g. to mount the same CA certs the app containers use. [Reference][volumes]. |
| telemetry.sidecar.extraVolumes | list | `[]` | Additional pod volumes available to the `telemetry-sidecar`. Omit any volume already defined on the workload (`*.volumes`) to avoid name collisions. [Reference][volumes]. |
| telemetry.sidecar.image.pullPolicy | string | `"Always"` | Instruct when the kubelet should pull (download) the specified image. One of `IfNotPresent`, `Always` or `Never`. [Reference][image-pull-policy]. |
| telemetry.sidecar.image.repository | string | `"voxel51/telemetry-sidecar"` | Container image for `telemetry-sidecar`. |
| telemetry.sidecar.image.tag | string | `""` | Image tag for `telemetry-sidecar`. Defaults to `Chart.AppVersion`. |
| telemetry.sidecar.resources | object | `{"limits":{"cpu":"200m","memory":"512Mi"},"requests":{"cpu":"200m","memory":"512Mi"}}` | Resource requests/limits for each `telemetry-sidecar` container. |
| telemetry.sidecar.stackSampling | bool | `true` | Set `false` if your cluster's admission policy won't permit the `SYS_PTRACE` capability that the delegated-operator sidecar uses for `py-spy` stack sampling; the rest of telemetry keeps working without it. |
| voxel51ApiSettings.affinity | object | `{}` | Affinity and anti-affinity for `voxel51-api`. [Reference][affinity]. |
| voxel51ApiSettings.deploymentAnnotations | object | `{}` | Annotations for the `voxel51-api` deployment. [Reference][annotations]. |
| voxel51ApiSettings.enabled | bool | `false` | Controls whether the `voxel51-api` Deployment and Service are rendered, and whether the chart managed ingress routes `/api/v1` to it. Off by default. |
| voxel51ApiSettings.env | object | `{"V51_LOG_LEVEL":"info","V51_QUOTAS_MODE":"off","V51_STORAGE_MANAGED_ROOT_FROM_SETTINGS":"1","V51_STORAGE_REGISTERED_ROOTS":"1","V51_TASKS_MODE":"direct","V51_TENANCY_MODE":"static"}` | Non-sensitive environment variables for the `voxel51-api` containers. The database, its name, the auth secret, the encryption key and the addresses of CAS, `teams-api` (`V51_MANAGEMENT_GRAPHQL_URL`), the app (`V51_APP_URL`) and the queue of Activity (`V51_ACTIVITY_REDIS_URL`) are set by the chart from the values of those services. A variable named here replaces the one the chart would set. |
| voxel51ApiSettings.env.V51_LOG_LEVEL | string | `"info"` | Log level of `voxel51-api`: `debug`, `info`, `warn` or `error`. |
| voxel51ApiSettings.env.V51_QUOTAS_MODE | string | `"off"` | Plan quotas. `off` outside FiftyOne Cloud. |
| voxel51ApiSettings.env.V51_STORAGE_MANAGED_ROOT_FROM_SETTINGS | string | `"1"` | Take the managed storage root, where the SDK and the CLI upload local media, from the organization's settings in the app. |
| voxel51ApiSettings.env.V51_STORAGE_REGISTERED_ROOTS | string | `"1"` | Sign for storage with the cloud credentials saved in the app (Settings > Cloud storage credentials). Clients never receive them. |
| voxel51ApiSettings.env.V51_TASKS_MODE | string | `"direct"` | How tasks are queued. `direct` writes delegated operations to the database, where the delegated operators of this deployment pick them up. |
| voxel51ApiSettings.env.V51_TENANCY_MODE | string | `"static"` | Tenant routing. `static` serves the one organization of this deployment from its database. |
| voxel51ApiSettings.image.pullPolicy | string | `"Always"` | Instruct when the kubelet should pull (download) the specified image. One of `IfNotPresent`, `Always` or `Never`. [Reference][image-pull-policy]. |
| voxel51ApiSettings.image.repository | string | `"voxel51/voxel51-api"` | Container image for `voxel51-api`. |
| voxel51ApiSettings.image.tag | string | `""` | Image tag for `voxel51-api`. Defaults to the chart version. |
| voxel51ApiSettings.ingress.enabled | bool | `true` | Controls whether the chart managed ingress (when `ingress.enabled: true`) routes `voxel51ApiSettings.ingress.path` on the host `teamsAppSettings.dnsName` to `voxel51-api`. The rule is placed before the rules of `ingress.paths`. Set this to `false` when `ingress.paths` already has a rule for the path, or to route it elsewhere. When the ingress is managed outside the chart, add the same rule there. |
| voxel51ApiSettings.ingress.path | string | `"/api/v1"` | Ingress path for `voxel51-api`. The SDK and the CLI expect `/api/v1` on the host of the app. |
| voxel51ApiSettings.ingress.pathType | string | `"Prefix"` | Ingress path type for `voxel51-api`. |
| voxel51ApiSettings.labels | object | `{}` | Additional labels for the `voxel51-api` related objects. [Reference][labels-and-selectors]. |
| voxel51ApiSettings.liveness.failureThreshold | int | `3` | Number of times to retry the liveness probe for `voxel51-api`. [Reference][probes]. |
| voxel51ApiSettings.liveness.periodSeconds | int | `10` | How often (in seconds) to perform the liveness probe for `voxel51-api`. [Reference][probes]. |
| voxel51ApiSettings.liveness.timeoutSeconds | int | `5` | Number of seconds after which the liveness probe times out for `voxel51-api`. [Reference][probes]. |
| voxel51ApiSettings.metrics.containerPort | int | `9090` | Container port of the Prometheus metrics of `voxel51-api`. It is not part of the Service: metrics are never served on the public port. |
| voxel51ApiSettings.nodeSelector | object | `{}` | nodeSelector for `voxel51-api`. [Reference][node-selector]. |
| voxel51ApiSettings.podAnnotations | object | `{}` | Annotations for pods for `voxel51-api`. [Reference][annotations]. |
| voxel51ApiSettings.podDisruptionBudget | object | `{"enabled":false,"minAvailable":null}` | Pod Disruption Budget for pods for `voxel51-api`. [Reference][pod-disruption-budget]. |
| voxel51ApiSettings.podDisruptionBudget.enabled | bool | `false` | Whether a pod disruption budget is enabled for `voxel51-api`. |
| voxel51ApiSettings.podDisruptionBudget.minAvailable | string | `nil` | Sets the minimum available or maximum unavailable replicas for the deployment object. Either integers or percentages supported. `maxUnavailable` is also supported, however, only one setting can be used at a time. If both are set, `minAvailable` will be preferred. |
| voxel51ApiSettings.podSecurityContext | object | `{"runAsNonRoot":true,"runAsUser":65532,"seccompProfile":{"type":"RuntimeDefault"}}` | Pod-level security attributes and common container settings for `voxel51-api`. [Reference][security-context]. |
| voxel51ApiSettings.postgres.maxConns | int | `20` | Most connections each `voxel51-api` pod opens to PostgreSQL. Keep `replicaCount` times this under the connection limit of the server. |
| voxel51ApiSettings.postgres.secretKey | string | `""` | Key of `voxel51ApiSettings.postgres.secretName` that holds the PostgreSQL connection URI (`postgres://user:password@host:5432/db`). |
| voxel51ApiSettings.postgres.secretName | string | `""` | Name of an existing Secret with the connection URI of a PostgreSQL server for datasets created with `backend: postgres`. The chart does not install PostgreSQL. Empty: such datasets cannot be created, and every dataset is stored in MongoDB. |
| voxel51ApiSettings.readiness.failureThreshold | int | `3` | Number of times to retry the readiness probe for `voxel51-api`. [Reference][probes]. |
| voxel51ApiSettings.readiness.periodSeconds | int | `10` | How often (in seconds) to perform the readiness probe for `voxel51-api`. [Reference][probes]. |
| voxel51ApiSettings.readiness.timeoutSeconds | int | `5` | Number of seconds after which the readiness probe times out for `voxel51-api`. [Reference][probes]. |
| voxel51ApiSettings.redis.secretKey | string | `""` | Key of `voxel51ApiSettings.redis.secretName` that holds the Redis URL (`redis://` or `rediss://`). |
| voxel51ApiSettings.redis.secretName | string | `""` | Name of an existing Secret with the URL of a Redis that the `voxel51-api` pods share for rate limits and idempotency keys. Empty: each pod keeps its own, so a limit is per pod. Not the queue of `fiftyoneMq`: that one must never evict, and this one is a cache. |
| voxel51ApiSettings.replicaCount | int | `2` | Number of pods in the `voxel51-api` deployment's ReplicaSet. [Reference][deployment]. |
| voxel51ApiSettings.resources | object | `{"limits":{"memory":"1Gi"},"requests":{"cpu":"250m","memory":"256Mi"}}` | Container resource requests and limits for `voxel51-api`. [Reference][resources]. |
| voxel51ApiSettings.secretEnv | object | `{}` | Secret variables to be passed to the `voxel51-api` containers. |
| voxel51ApiSettings.securityContext | object | `{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]},"readOnlyRootFilesystem":true}` | Container security configuration for `voxel51-api`. [Reference][container-security-context]. |
| voxel51ApiSettings.service.annotations | object | `{}` | Service annotations for `voxel51-api`. [Reference][annotations]. |
| voxel51ApiSettings.service.containerPort | int | `8080` | Service container port for `voxel51-api`. |
| voxel51ApiSettings.service.name | string | `"voxel51-api"` | Service name. |
| voxel51ApiSettings.service.nodePort | int | `nil` | Service nodePort set only when `voxel51ApiSettings.service.type: NodePort` for `voxel51-api`. |
| voxel51ApiSettings.service.port | int | `80` | Service port. |
| voxel51ApiSettings.service.type | string | `"ClusterIP"` | Service type for `voxel51-api`. [Reference][service-type]. |
| voxel51ApiSettings.shutdown.delaySeconds | int | `10` | Seconds a `voxel51-api` pod keeps serving after it is told to stop, while the ingress takes it out of rotation. |
| voxel51ApiSettings.shutdown.timeoutSeconds | int | `40` | Seconds the requests in flight get to finish after that. |
| voxel51ApiSettings.startup.failureThreshold | int | `30` | Number of times to retry the startup probe for `voxel51-api`. [Reference][probes]. |
| voxel51ApiSettings.startup.periodSeconds | int | `2` | How often (in seconds) to perform the startup probe for `voxel51-api`. [Reference][probes]. |
| voxel51ApiSettings.startup.timeoutSeconds | int | `5` | Number of seconds after which the startup probe times out for `voxel51-api`. [Reference][probes]. |
| voxel51ApiSettings.terminationGracePeriodSeconds | int | `60` | Seconds the kubelet waits for a `voxel51-api` pod to stop. At least `shutdown.delaySeconds` plus `shutdown.timeoutSeconds`. |
| voxel51ApiSettings.tolerations | list | `[]` | Allow the k8s scheduler to schedule `voxel51-api` pods with matching taints. [Reference][taints-and-tolerations]. |
| voxel51ApiSettings.topologySpreadConstraints | list | `[]` | Control how Pods are spread across your distributed footprint. Label selectors will be defaulted to those of the `voxel51-api` deployment. [Reference][topology-spread-constraints]. |
| voxel51ApiSettings.updateStrategy | object | `{"type":"RollingUpdate"}` | The strategy used to replace old pods with new ones for `voxel51-api`. [Reference][upgrade-strategies]. |
| voxel51ApiSettings.volumeMounts | list | `[]` | Volume mounts for `voxel51-api`. [Reference][volumes]. |
| voxel51ApiSettings.volumes | list | `[]` | Volumes for `voxel51-api`. [Reference][volumes]. |
| workflowSettings.schedules.enabled | bool | `false` | Controls whether workflows can run on a schedule. When `true`, `teams-api` runs the sweep that fires the workflows *On Schedule* stage, posting each due tick to the in-cluster plugin server (`FIFTYONE_WORKFLOW_SCHEDULE_API_URI`: `teams-plugins` when `pluginsSettings.enabled`, otherwise `fiftyone-app`), and `fiftyone-app` and `teams-plugins` offer that stage (`FIFTYONE_WORKFLOW_SCHEDULE_ENABLED`). When `false`, the stage is not offered and nothing is swept. Requires `fiftyone-app`, `teams-api` and `teams-cas` images that include the feature. No additional secret is needed: each tick runs as the user who started the workflow. |

<!-- markdownlint-enable MD060 -->

<!-- Reference Links -->
[affinity]: https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/
[annotations]: https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations/
[autoscaling]: https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale/
[configure-ha-teams-api]: #highly-available-fiftyone-teams-api-deployments
[container-security-context]: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/#set-the-security-context-for-a-container
[deployment]: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
[job-backoff-failure-policy]: https://kubernetes.io/docs/concepts/workloads/controllers/job/#pod-backoff-failure-policy
[job-termination-and-cleanup]: https://kubernetes.io/docs/concepts/workloads/controllers/job/#job-termination-and-cleanup
[external-secrets-io]: https://external-secrets.io/latest/
[fiftyone-config]: https://docs.voxel51.com/user_guide/config.html
[fiftyone-encryption-key]: https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/fiftyone-teams-app/#storage-credentials-and-fiftyone_encryption_key
[image-pull-policy]: https://kubernetes.io/docs/concepts/containers/images/#image-pull-policy
[image-pull-secrets]: https://kubernetes.io/docs/concepts/containers/images/#specifying-imagepullsecrets-on-a-pod
[ingress-default-ingress-class]: https://kubernetes.io/docs/concepts/services-networking/ingress/#default-ingress-class
[ingress-rules]: https://kubernetes.io/docs/concepts/services-networking/ingress/#ingress-rules
[ingress]: https://kubernetes.io/docs/concepts/services-networking/ingress/
[init-containers]: https://kubernetes.io/docs/concepts/workloads/pods/init-containers/
[labels-and-selectors]: https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/
[mongodb-connection-string]: https://www.mongodb.com/docs/manual/reference/connection-string/
[node-selector]: https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/#nodeselector
[pod-disruption-budget]: https://kubernetes.io/docs/concepts/workloads/pods/disruptions/
[ports]: https://kubernetes.io/docs/concepts/services-networking/service/#field-spec-ports
[probes]: https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/
[recoil-env]: https://recoiljs.org/docs/api-reference/core/RecoilEnv/
[resources]: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
[security-context]: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
[service-account]: https://kubernetes.io/docs/concepts/security/service-accounts/
[service-type]: https://kubernetes.io/docs/concepts/services-networking/service/#publishing-services-service-types
[taints-and-tolerations]: https://kubernetes.io/docs/concepts/scheduling-eviction/taint-and-toleration/
[topology-spread-constraints]: https://kubernetes.io/docs/concepts/scheduling-eviction/topology-spread-constraints/
[upgrade-strategies]: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/#strategy
[volumes]: https://kubernetes.io/docs/concepts/storage/volumes/
