<!-- markdownlint-disable no-inline-html line-length -->
<!-- markdownlint-disable-next-line first-line-heading -->
<div align="center">
<p align="center">

<img alt="Voxel51 Logo" src="https://user-images.githubusercontent.com/25985824/106288517-2422e000-6216-11eb-871d-26ad2e7b1e59.png" height="55px">
&nbsp;
<img alt="Voxel51 FiftyOne" src="https://user-images.githubusercontent.com/25985824/106288518-24bb7680-6216-11eb-8f10-60052c519586.png" height="50px">

</p>
</div>
<!-- markdownlint-enable no-inline-html line-length -->

---

# FiftyOne Enterprise: Docker Deployment Guide

FiftyOne Enterprise is the enterprise version of the open source
[FiftyOne](https://github.com/voxel51/fiftyone) project.

The FiftyOne Enterprise Docker Compose files are the recommended way to install
and configure FiftyOne Enterprise on Docker.

This guide walks you through the steps for installing FiftyOne Enterprise using
Docker Compose. It also includes advanced configuration, environment variables,
and upgrade considerations. This page assumes general knowledge of FiftyOne
Enterprise and how to use it. Please contact Voxel51 for more information
regarding FiftyOne Enterprise.

## Table of Contents

<!-- toc -->

- [:green_book: Prerequisites Skills and Knowledge](#green_book-prerequisites-skills-and-knowledge)
- [:white_check_mark: Technical Requirements](#white_check_mark-technical-requirements)
- [:clock10: Estimated Completion Time](#clock10-estimated-completion-time)
- [:floppy_disk: Sizing](#floppy_disk-sizing)
- [:wrench: Step 1: Set Up MongoDB Database](#wrench-step-1-set-up-mongodb-database)
- [:closed_lock_with_key: Step 2: Prepare License File](#closed_lock_with_key-step-2-prepare-license-file)
- [:gear: Step 3: Configure Environment](#gear-step-3-configure-environment)
  - [1. Copy the template `.env` file](#1-copy-the-template-env-file)
  - [2. Fill out required values in `.env`](#2-fill-out-required-values-in-env)
  - [3. Create a `compose.override.yaml` to override configuration](#3-create-a-composeoverrideyaml-to-override-configuration)
  - [:package: Official Docker Images](#package-official-docker-images)
- [:rocket: Step 4: Initial Deployment](#rocket-step-4-initial-deployment)
  - [1. Database admin mode](#1-database-admin-mode)
  - [2. Launch the application](#2-launch-the-application)
- [:globe_with_meridians: Step 5: Configure SSL & Reverse Proxy (Nginx / Load Balancer)](#globe_with_meridians-step-5-configure-ssl--reverse-proxy-nginx--load-balancer)
  - [:compass: Routing Overview (Path-Based Proxy)](#compass-routing-overview-path-based-proxy)
  - [:open_file_folder: Nginx Configuration](#open_file_folder-nginx-configuration)
  - [:memo: Notes](#memo-notes)
- [Step 6: Identity Provider (IdP) and Authentication (CAS)](#step-6-identity-provider-idp-and-authentication-cas)
  - [:information_source: IdP configuration (Air-Gapped Only)](#information_source-idp-configuration-air-gapped-only)
  - [:hammer_and_wrench: Optional: CAS Customization Instructions](#hammer_and_wrench-optional-cas-customization-instructions)
- [Step 7: Initial CAS Setup](#step-7-initial-cas-setup)
  - [Add First Admin User](#add-first-admin-user)
  - [Enable Auto Join](#enable-auto-join)
- [Step 8: Test End User Login](#step-8-test-end-user-login)
- [Advanced DO Settings](#advanced-do-settings)
  - [:desktop_computer: GPU-Enabled Workloads](#desktop_computer-gpu-enabled-workloads)
  - [:robot: Agentic Labeler Service](#robot-agentic-labeler-service)
  - [:bricks: Custom Plugin Images](#bricks-custom-plugin-images)
  - [:on: On-Demand Delegated Operator Executors](#on-on-demand-delegated-operator-executors)
- [Upgrades](#upgrades)
- [Known Issues](#known-issues)
- [Advanced Configuration](#advanced-configuration)
  - [Backup And Recovery](#backup-and-recovery)
  - [Secrets And Sensitive Data](#secrets-and-sensitive-data)
  - [Telemetry](#telemetry)
  - [Activity Analytics](#activity-analytics)
  - [Inference Service](#inference-service)
    - [Add an LLM and the agentic labeler](#add-an-llm-and-the-agentic-labeler)
    - [Things to know](#things-to-know)
  - [Model Server](#model-server)
  - [Snapshot Archival](#snapshot-archival)
  - [Static Banner Configuration](#static-banner-configuration)
  - [Storage Credentials and `FIFTYONE_ENCRYPTION_KEY`](#storage-credentials-and-fiftyone_encryption_key)
  - [Terms of Service, Privacy, and Imprint URLs](#terms-of-service-privacy-and-imprint-urls)
- [Validating](#validating)
- [Health Checks And Monitoring](#health-checks-and-monitoring)
  - [Basic Health Assessment](#basic-health-assessment)
  - [Troubleshooting Unhealthy Containers](#troubleshooting-unhealthy-containers)
- [Environment Variables](#environment-variables)

<!-- tocstop -->

## :green_book: Prerequisites Skills and Knowledge

The following prerequisites skills & knowledge
are required for a successful and properly secured
deployment of FiftyOne Enterprise.

A knowledge of:

1. Docker compose.

1. MongoDB.

1. DNS and the ability to generate, modify, and delete DNS records.

1. TLS/SSL and the ability to generate TLS/SSL certificates.

## :white_check_mark: Technical Requirements

1. [Docker][docker-install]
   and
   [Docker Compose][docker-compose-install]
   installed.

1. License file from Voxel51.

1. [Docker Hub][docker-hub]
   credentials from Voxel51.

1. A MongoDB Database that meets FiftyOne's
  [version constraints](https://docs.voxel51.com/user_guide/config.html#using-a-different-mongodb-version).

1. A DNS record or records for ingress.

1. A TLS/SSL certificate or certificates for HTTPS ingress.

## :clock10: Estimated Completion Time

The estimated time to deploy FiftyOne Enterprise is approximately 2 hours.

## :floppy_disk: Sizing

Voxel51 recommends the following resource sizing:

- MongoDB: 4 CPU, 16GB RAM, 256GB Storage
- Docker Compose Server: 8 CPU, 32GB RAM, 256GB Storage

Voxel51 also recommends monitoring resource consumption across
the applications.
Resource usage varies dramatically with operations, use cases,
and dataset sizes.

## :wrench: Step 1: Set Up MongoDB Database

Before deploying FiftyOne Enterprise, you must have a running MongoDB database.
FiftyOne Enterprise supports:

- **MongoDB Atlas** (managed cloud)
- **MongoDB Community Edition** (self-hosted, open source)
- **MongoDB Enterprise** (self-hosted, commercial)

Ensure your MongoDB version meets FiftyOne's
[version constraints](https://docs.voxel51.com/user_guide/config.html#using-a-different-mongodb-version).
MongoDB 8.0+ is recommended.

Once your database is running, record your MongoDB connection URI.
You will need it in Step 3 when configuring your `.env` file.
The URI follows this format:

```dotenv
FIFTYONE_DATABASE_URI="mongodb://username:password@mongodb-example.fiftyone.ai:27017/?authSource=admin"
```

## :closed_lock_with_key: Step 2: Prepare License File

> Required for **v2.0+**

1. Set `LOCAL_LICENSE_FILE_DIR` in your `.env`
2. Place the license file there and rename it to `license`
3. Ensure the license directory is volume-mounted into the containers
   (e.g., `/opt/data/licenses/`)
4. Set read permissions on the license file: `chmod 644 license`

```bash
# Set this to match the LOCAL_LICENSE_FILE_DIR value in your .env file
LOCAL_LICENSE_FILE_DIR="/path/to/your/licenses"
mkdir -p "${LOCAL_LICENSE_FILE_DIR}"
mv license.key "${LOCAL_LICENSE_FILE_DIR}/license"
chmod 644 "${LOCAL_LICENSE_FILE_DIR}/license"
```

> [!TIP]
> When rotating the license, to ensure that the new license values are
> picked up immediately, you may need to restart the `teams-cas` and `teams-api`
> services.

## :gear: Step 3: Configure Environment

### 1. Copy the template `.env` file

From the `docker` directory, copy the template:

```bash
cp env.template .env
```

### 2. Fill out required values in `.env`

At minimum, configure:

- `BASE_URL` - Your WebApp URL
- `FIFTYONE_API_URI` - Your API URL (can be the same as webApp URL if using
  path-based routing)
- `FIFTYONE_DATABASE_URI` – Your MongoDB connection URI
- `FIFTYONE_ENCRYPTION_KEY` – Used to encrypt storage credentials

> :key: To generate a key:

```bash
from cryptography.fernet import Fernet
print(Fernet.generate_key().decode())
```

- `LOCAL_LICENSE_FILE_DIR` – Path where the license is mounted
- `FIFTYONE_AUTH_SECRET` – Shared secret for CAS and App auth
- Any other variables noted in the `.env.template` or listed in the
  [Environment Variables](#environment-variables) section

### 3. Create a `compose.override.yaml` to override configuration

Create an overrides file (`compose.override.yaml`) and add overrides there.
Avoid changing the `yaml` files in this directory and instead use overrides.

For example, adding a variable to the `fiftyone-app` service would look like:

```yaml
services:
  fiftyone-app:
    environment:
      EXAMPLE_VARIABLE: example-value
```

### :package: Official Docker Images

Voxel51 publishes the following private FiftyOne Enterprise images to Docker
Hub:

- `voxel51/agentic-labeler` ← Agentic Labeler service (VLM inference)
- `voxel51/agentic-labeler-cpu` ← Agentic Labeler through the inference service
- `voxel51/fiftyone-app`
- `voxel51/fiftyone-app-gpt`
- `voxel51/fiftyone-app-torch` ← for text similarity / PyTorch support
- `voxel51/fiftyone-teams-api`
- `voxel51/fiftyone-teams-app`
- `voxel51/fiftyone-teams-cas`
- `voxel51/fiftyone-teams-cv-full` ← full CV/ML environment
- `voxel51/inference` ← inference service
- `voxel51/telemetry-sidecar` ← supports logs and metrics throughout the deployment

> :closed_lock_with_key: For access, contact your Voxel51 support team to obtain
> Docker Hub credentials.

You can override the default image used by any service in
`compose.override.yaml`. For example:

```yaml
services:
  fiftyone-app:
    image: voxel51/fiftyone-app-torch:v2.27.0
```

> [!NOTE]
> Default images and versions for all services are defined
> in `compose.yaml` and the overlay files next to it.
> To override an image or version,
> set the value in `compose.override.yaml`.
> For example, instead of using the `fiftyone-app` image,
> you may instead the `fiftyone-app-gpt` image.
> Always include a version tag when overriding images (e.g., `:vX.Y.Z`).
> Omitting the tag will result in a **not found** error.

## :rocket: Step 4: Initial Deployment

### 1. Database admin mode

A fresh install does **not** require database admin mode (as of v2.9+) — a new
database automatically initializes to the connecting client's version, so no
migration is needed. Keep `FIFTYONE_DATABASE_ADMIN: false` (the default) in
`compose.override.yaml`:

```yaml
services:
  fiftyone-app:
    environment:
      FIFTYONE_DATABASE_ADMIN: false
```

### 2. Launch the application

FiftyOne Enterprise is deployed with **Dedicated Plugins** and
**Delegated Operators** enabled by default.
Dedicated Plugins run in an isolated `teams-plugins` container.
Delegated Operators offload plugin execution to **worker containers**,
enabling scalable and reliable long-running operations.

```shell
docker compose \
  -f compose.yaml \
  -f compose.dedicated-plugins.yaml \
  -f compose.delegated-operators.yaml \
  -f compose.override.yaml \
  up -d
```

This will start the following containers. As a sanity check, you should see
each of them in `docker compose ps` — here is what each one does:

<!-- markdownlint-disable line-length -->
| Container | Default port | What it does |
| --------- | ------------ | ------------ |
| `fiftyone-app` | `5151` | The core App server — the same visualization engine as open source FiftyOne's `launch_app()`: samples grid, sample modal, filters and aggregations, media serving. It is only reached through `teams-app`'s authenticated proxy, which is why the reverse proxy in Step 5 needs no route to it. |
| `teams-app` | `3000` | The web UI your users browse — dataset listing, settings, runs, and history pages — which embeds the core App by proxying `fiftyone-app`. |
| `teams-api` | `8000` | The control plane — users, roles, dataset permissions, plugin management, delegated operation orchestration, and the MongoDB proxy that SDK connections tunnel through (`/_pymongo`, `/graphql/v1`, `/file`, `/health`). |
| `teams-cas` | `3030` (container port `3000`) | The Central Authentication Service — every login flows through it. Also handles license validation and serves the super admin console at `/cas`. |
| `teams-plugins` | — | A dedicated instance of the App server for executing plugin operators in isolation, so heavy plugins cannot impact the main App. |
| `teams-do-n` | — | Delegated operator workers, where `n` is the number of VPUs in your deployment — they poll the queue and run background jobs (embeddings, exports, brain runs). |
| `*-telemetry`, `telemetry-redis` | — | Telemetry sidecars paired with each service, plus a local Redis, collecting deployment metrics and logs. |
<!-- markdownlint-enable line-length -->

How the services fit together:

```mermaid
flowchart LR
    browser["Browser"] -->|"/"| proxy["Reverse proxy"]
    sdk["Python SDK"] -->|"/_pymongo, /graphql/v1"| proxy
    proxy -->|"/"| teamsapp["teams-app :3000"]
    proxy -->|"/cas"| cas["teams-cas :3000"]
    proxy -->|"API paths"| api["teams-api :8000"]
    teamsapp -->|"internal proxy"| app["fiftyone-app :5151"]
    cas --> mongo[("MongoDB")]
    api --> mongo
    app --> mongo
    do["teams-do workers"] --> mongo
    plugins["teams-plugins"] --> mongo
```

You can ensure that all your containers are up and healthy through:

```shell
docker compose ps
```

For HTTP-based health checks, run the following `curl` commands:

```shell
curl -Iv http://localhost:3030/cas/api
# Expected: HTTP/1.1 200 OK

curl -Iv http://localhost:8000/health
# Expected: HTTP/1.1 200 OK

curl -Iv http://localhost:3000/api/hello
# Expected: HTTP/1.1 200 OK
```

For a full health assessment, see
[Basic Health Assessment](#basic-health-assessment).

## :globe_with_meridians: Step 5: Configure SSL & Reverse Proxy (Nginx / Load Balancer)

Next, you will need to place a **reverse proxy or SSL endpoint** in front of
your FiftyOne Enterprise services. This can be a tool like:

- **Nginx**
- **HAProxy**
- **Cloud Load Balancer** (e.g., AWS ALB, GCP Load Balancer)

These proxies will:

- Route traffic to the correct services (`teams-app`, `teams-api`, `teams-cas`)
- Terminate HTTPS/SSL (if using TLS)
- Optionally apply authentication headers, logging, or load balancing

### :compass: Routing Overview (Path-Based Proxy)

| Path                 | Proxied To  | Description                          |
|----------------------| ----------- |--------------------------------------|
| `/`                  | `teams-app` | Main web UI                          |
| `/cas`               | `teams-cas` | Central Authentication Service (CAS) |
| `/cloud_credentials` | `teams-api` | Cloud credentials API endpoint       |
| `/graphql/v1`        | `teams-api` | GraphQL API endpoint                 |
| `/rpc`               | `teams-api` | RPC API endpoint                     |
| `/file`              | `teams-api` | File import handling                 |
| `/_pymongo`          | `teams-api` | MongoDB requests via SDK             |
| `/health`            | `teams-api` | Health check endpoint                |

### :open_file_folder: Nginx Configuration

All services are routed based on URL path using a
single hostname via path based routing.
See a full example configuration in
[`example-nginx-path-routing.conf`](./example-nginx-path-routing.conf)

### :memo: Notes

- FiftyOne Enterprise supports routing traffic through proxy servers. Please
  refer to the
  [proxy configuration documentation](./docs/configuring-proxies.md) for
  information on how to configure proxies.
- To validate your deployments api connection, see
  [Validating Your Deployment](../docs/validating-deployment.md)

## Step 6: Identity Provider (IdP) and Authentication (CAS)

FiftyOne Enterprise uses a Central Authentication Service (CAS) introduced in
v1.6. This enables centralized login, roles, and user management.

### :information_source: IdP configuration (Air-Gapped Only)

> [!NOTE]
> Custom identity providers are supported only in air-gapped deployments.
> Other deployments sign in through the identity provider Voxel51
> configures for them, so skip to
> [CAS Customization](#hammer_and_wrench-optional-cas-customization-instructions).

You can refer to the following docs to set up your Identity Provider with
FiftyOne.

- [Pluggable authentication docs](https://docs.voxel51.com/enterprise/pluggable_auth.html#pluggable-authentication)
  includes information on configuring CAS.
- [Getting started documentation](https://docs.voxel51.com/enterprise/pluggable_auth.html#getting-started)
  for setting up authentication.

### :hammer_and_wrench: Optional: CAS Customization Instructions

1. Update CAS variables in `.env`:
   - `CAS_BASE_URL`
   - `CAS_BIND_ADDRESS`
   - `CAS_BIND_PORT`
   - `CAS_DEBUG`
   - `CAS_DEFAULT_USER_ROLE`
1. Update `compose.override.yaml` with any needed `teams-cas` service changes.
1. Use `docker compose` from the `docker` directory
   to bring up services.
1. Ensure your proxy (e.g., nginx) forwards `/cas` to the CAS service port.

## Step 7: Initial CAS Setup

1. Navigate to the CAS Super Admin UI at
  `https://<ENVIRONMENT>.fiftyone.ai/cas/configurations`.
1. In the **API Key** field (upper right corner), enter the
   value of `FIFTYONE_AUTH_SECRET` (from your `.env` file)

### Add First Admin User

1. Navigate to the **Admins** tab at `https://<ENVIRONMENT>.fiftyone.ai/cas/admins`.
1. Select **Add admin**.
1. Provide **Name** and **Email**.
1. Select **Add**.

### Enable Auto Join

1. Navigate to `https://<ENVIRONMENT>.fiftyone.ai/cas/providers`.
1. Select **+ Edit**.
1. Select **Allow auto join**.
1. Select **Save**.

## Step 8: Test End User Login

Verify the deployment's IdP setup by logging in as a regular user.

1. In a browser, open `https://<ENVIRONMENT>.fiftyone.ai`.
1. Log in with the user credentials of the admin
   you created in the CAS Super Admin UI.
1. Confirm you are redirected to the FiftyOne Enterprise home page.

## Advanced DO Settings

### :desktop_computer: GPU-Enabled Workloads

FiftyOne services like Delegated Operators can be scheduled on
**GPU-enabled hardware** for more efficient computation.

To set up containers with GPU resources, see the
[configuring GPU workloads documentation](./docs/configuring-gpu-workloads.md).

### :robot: Agentic Labeler Service

Run the builtin Agentic Labeler service (few-shot VLM inference via vLLM) on a
dedicated GPU worker. See the
[configuring Agentic Labeler documentation](./docs/configuring-agentic-labeler.md).
For an overview of builtin services and the service orchestrator, see the
[service orchestrator documentation](../docs/configuring-service-orchestrator.md).

### :bricks: Custom Plugin Images

If your delegated operators or plugins require **custom dependencies**, build
and deploy **custom plugin images**.
Use `voxel51/fiftyone-teams-cv-full` as the base image
(that includes a full CV/ML environment), and extend with:

- Custom Python packages
- Internal SDKs or models

Once built, reference your custom image in `compose.override.yaml`:

```yaml
services:
  teams-do:
    image: fiftyone-cv-full-custom:v2.19.0
```

### :on: On-Demand Delegated Operator Executors

FiftyOne Enterprise v2.11 introduces support for on-demand
delegated operator executors for Databricks and Anyscale.
Please refer to the
[configuring delegated operators documentation](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/helm/docs/configuring-delegated-operators.md).

## Upgrades

> [!IMPORTANT]
> Upgrading from a version before v2.26?
> Use the [upgrade guide](./docs/upgrading.md) instead of the steps below.
> Follow the section for the version you're upgrading from,
> and the
> [v2.26 upgrade steps](./docs/upgrading.md#fiftyone-enterprise-v226-compose-files-moved-to-docker),
> which stop the old stack and move your plugins to the new project.

The recommended upgrade path is:

1. Pull the latest compose files from this repo:

   ```shell
   git pull origin main
   ```

   > This automatically populates the latest service versions.

1. Confirm `FIFTYONE_DATABASE_ADMIN` is set to `false` in your
   `compose.override.yaml`:

   ```yaml
   services:
     fiftyone-app:
       environment:
         FIFTYONE_DATABASE_ADMIN: false
   ```

   > This prevents automatic database migrations from running on startup and
   > breaking active SDK sessions.

1. When using [Custom Plugin Images](#bricks-custom-plugin-images),
   rebuild them using the updated base image version.
   Update their tags in `compose.override.yaml` to match the new release.

1. Bring the compose stack down:

   ```shell
   docker compose \
     -f compose.yaml \
     -f compose.dedicated-plugins.yaml \
     -f compose.delegated-operators.yaml \
     -f compose.override.yaml \
     down
   ```

1. Bring the new stack up:

   ```shell
   docker compose \
     -f compose.yaml \
     -f compose.dedicated-plugins.yaml \
     -f compose.delegated-operators.yaml \
     -f compose.override.yaml \
     up -d
   ```

For full upgrade guidance, refer to [Upgrading](./docs/upgrading.md).

## Known Issues

For a list of common issues and their solutions, refer to the
[:page_facing_up: Known Issues documentation](./docs/known-issues.md).

If you encounter a new issue, please open a ticket on the
[:mailbox_with_mail: GitHub Issues page](https://github.com/voxel51/fiftyone-teams-app-deploy/issues).

## Advanced Configuration

### Backup And Recovery

FiftyOne Enterprise data is stored in MongoDB.
It is recommended to periodically backup the MongoDB instance
according to
[MongoDB best practices](https://www.mongodb.com/docs/manual/tutorial/backup-and-restore-tools/).

If needed, it is recommended to restore the most-recent backup
according to
[MongoDB best practices](https://www.mongodb.com/docs/manual/tutorial/backup-and-restore-tools/)

### Secrets And Sensitive Data

By default, database credentials, cookie secrets,
encryption keys, and authentication secrets are stored in environment variables.
This is configured by the following settings in `.env`:

```dotenv
# This should be a MongoDB Connection String for your database
FIFTYONE_DATABASE_URI="mongodb://username:password@mongodb-example.fiftyone.ai:27017/?authSource=admin"
# If you are using a different MongoDB Connection String for your CAS database,
#  set it here
# CAS_MONGODB_URI="mongodb://username:password@mongodb-cas-example.fiftyone.ai:27017/?authSource=admin"

# FIFTYONE_AUTH_SECRET is a random string used to authenticate to the CAS service
# This can be any string you care to use generated by any mechanism you prefer.
# You could use something like:
#  `cat /dev/urandom | LC_CTYPE=C tr -cd '[:graph:]' | head -c 32`
#  to generate this string.
# This is used for inter-service authentication and for the SuperUser to
#  authenticate at the CAS UI to configure the Central Authentication Service.
FIFTYONE_AUTH_SECRET=

# This key is required and is used to encrypt storage credentials in the MongoDB
#   do NOT lose this key!
# generate keys by executing the following in python:
#
# from cryptography.fernet import Fernet
# print(Fernet.generate_key().decode())
#
FIFTYONE_ENCRYPTION_KEY=

FIFTYONE_DEFAULT_APP_PORT=5151
```

FiftyOne Enterprise supports
[configuring secrets](https://docs.voxel51.com/enterprise/secrets.html#adding-secrets)
for the deployment to use.

Please see
[Storage Credentials and `FIFTYONE_ENCRYPTION_KEY`](#storage-credentials-and-fiftyone_encryption_key)
and
[adding secrets](https://docs.voxel51.com/enterprise/secrets.html#adding-secrets)
for questions regarding storage and encryption.

### Telemetry

FiftyOne Enterprise bundles a telemetry sidecar and Redis backend by
default in every compose file.
The Settings → Monitoring → System Health page in teams-app exposes live per-service
metrics (CPU, memory, FDs, thread counts) and tailed logs.

Please refer to the
[telemetry configuration documentation](./docs/configuring-telemetry.md)
for full details.

### Activity Analytics

Activity Analytics is on by default.
`compose.yaml` runs an activity worker and a queue Redis,
and the Audit Log, the Jobs pages, and the annotation Metrics tab in teams-app
are built from the activity events those services record.

FiftyOne Enterprise v2.26 removes `compose.activity.yaml`.
Remove it from your `-f` set.

Please refer to the
[Activity Analytics configuration documentation](./docs/configuring-activity-analytics.md)
for full details, including how to turn it off.

### Inference Service

The FiftyOne inference service runs the App's model features
on a model server
instead of in the FiftyOne Enterprise containers.
These features include embeddings, similarity and segmentation.
With an LLM,
it also runs the shared agentic labeling service.

The service ships in the `compose.inference.yaml` overlay.
It calls the model server at `MODEL_SERVER_URL`,
so run a model server first,
on this worker or another.
See the [Model Server](#model-server) section.

The service asks the model server which models it serves:

- By default, every model in the model server's image.
- When you set `MODEL_SERVER_ALLOWED_MODELS`,
  only the models in that list.

`MODEL_SERVER_PRELOAD` picks which models load at start.
The others load on their first request.
On CPU, that first load can take longer than the App waits,
so the first call fails and the next one works.
Preload the models your users call,
such as SAM2 if they click to segment.
A new model server release brings its new models with it.

The inference service doesn't wait for the model server to start.
It lists the model server's models
within about a minute of the model server being ready.
Until then, the App lists no model server models.
`docker compose ps model-server` shows `healthy`
once its preloaded models have loaded.

To add the inference service:

1. Set these in `.env`:

    ```shell
    # Every caller sends it. At least 32 characters.
    INFERENCE_SHARED_TOKEN=<the output of: openssl rand -hex 32>
    # The model server, when not compose.model-server.yaml on this worker
    MODEL_SERVER_URL=http://<model server address>:<MODEL_SERVER_BIND_PORT>
    # The model server's token, when it requires one
    MODEL_SERVER_TOKEN=<the model server's MODEL_SERVER_TOKEN>
    ```

   The service reads the licenses from `LOCAL_LICENSE_FILE_DIR`,
   as `teams-cas` does,
   one per CAS org.
   List each license file in `LICENSE_KEY_FILE_PATHS`,
   separated by commas.

   FiftyOne Enterprise names the caller's CAS org on each call,
   and the service checks the call against that org's license:
   - A call that names no org gets a 401.
   - A call whose org has no license here gets a 403.
   - An unexpired license admits every call of its org.
     An expired license admits none.
   - A license for a new org needs a restart.

1. Point FiftyOne Enterprise at the service in `compose.override.yaml`.
   Name only the services in your `-f` set,
   and each `teams-do-N` slot you run.
   If you name a service here that no other file defines,
   Compose creates it, and it won't be complete:

    ```yaml
    x-inference-env: &inference-env
      FIFTYONE_INFERENCE_URL: http://inference:8080
      FIFTYONE_INFERENCE_TOKEN: ${INFERENCE_SHARED_TOKEN}
      # With the labeler only: it checks the shared token
      LABELER_SERVICE_URL: http://inference-labeler:8080
      LABELER_SERVICE_AUTH: static-token
      # Run test in the App goes to this labeler
      LABELER_TEST_TRANSPORT: operator
      # Run goes to the labeler's runs worker, inference-labeler-runs
      LABELER_RUN_MODE: job
      LABELER_DELEGATION_TARGET: agentic-labeler

    services:
      fiftyone-app:
        environment: *inference-env
      teams-plugins:
        environment: *inference-env
      teams-do:
        environment: *inference-env
    ```

   FiftyOne Enterprise sends the caller's CAS org (`user.organization.id`)
   as the tenant of each call.
   Never set `FIFTYONE_TENANT_ID`.
   It overrides that org
   and makes FiftyOne Enterprise act as a SaaS tenant.

   `FIFTYONE_INFERENCE_TENANT_ID` is only the fallback for calls with no user,
   such as built-in services:
   - **Several orgs:** leave it unset.
   - **One org:** add it to `inference-env`,
     set to that org's ID.
     This is the `organizationId` of its license,
     the same as `user.organization.id`.
     Never use a made-up name.

1. Add the overlay to your usual `-f` set.
   This example runs the model server on this worker:

    ```shell
    docker compose \
      -f compose.yaml \
      -f compose.dedicated-plugins.yaml \
      -f compose.delegated-operators.yaml \
      -f compose.model-server.yaml \
      -f compose.inference.yaml \
      -f compose.override.yaml \
      up -d
    ```

#### Add an LLM and the agentic labeler

To add an LLM:

1. Declare it in `BACKENDS` in `compose.override.yaml`,
   with its API key.
   An override replaces the whole variable,
   so first copy the model server backend from `compose.inference.yaml`.
1. Run the agentic labeler with the `labeler` profile.
   Set `COMPOSE_PROFILES=labeler` in `.env`,
   or `do-2,labeler` with delegated operator slots.

The profile runs two containers, both on CPU:

- `inference-labeler`, for Run test
- `inference-labeler-runs`,
  the delegated operator worker `agentic-labeler` that runs each Run

Both containers call the LLM through the inference service.
Each run names the org and user who started it.

Don't also use `compose.agenticlabeler.yaml`,
because its GPU worker has the same name.
Don't start the `agentic-labeler` service
in `Settings -> Services`,
because it would run on this worker.

By default, the labeler calls `gpt-6-sol-responses` on the Responses API
and sends its examples as uploaded files.
This needs OpenAI's own API:

```yaml
services:
  inference:
    environment:
      OPENAI_API_KEY: ${OPENAI_API_KEY}
      BACKENDS: |
        # Copy the model-server backend of compose.inference.yaml here
        - kind: openai
          id: openai
          baseUrl: https://api.openai.com/v1
          auth: { mode: bearer-token, tokenEnv: OPENAI_API_KEY }
          openaiHosted: true
          files: true
          models:
            - name: gpt-6-sol-responses
              backendModelId: gpt-6-sol
              contextWindow: 1050000
              tasks: [generation]
              wireFormat: openai-responses
              allowedTemplateKwargs: []
              limits: { maxImagesPerRequest: 1500 }
```

The labeler calls any other OpenAI-compatible API,
such as vLLM or Azure OpenAI,
on Chat Completions with images inline.
Declare the API's vision model with
`tasks: [generation]`,
`wireFormat: openai-chat`
and `limits.maxImagesPerRequest`.
Then set the labeler's config by hand to match.
The Helm chart does this for you,
but Docker Compose doesn't:

```yaml
services:
  inference:
    environment:
      VLLM_API_KEY: ${VLLM_API_KEY}
      BACKENDS: |
        # Copy the model-server backend of compose.inference.yaml here
        - kind: openai
          id: vllm
          baseUrl: http://vllm.internal:8000/v1
          auth: { mode: bearer-token, tokenEnv: VLLM_API_KEY }
          models:
            - name: qwen3-vl
              backendModelId: Qwen/Qwen3-VL-32B-Instruct
              tasks: [generation]
              wireFormat: openai-chat
              limits: { maxImagesPerRequest: 64 }
  inference-labeler:
    environment:
      LABELER_CONFIG_FILE: /app/configs/remote-vllm-openai.json
      LABELER_ENGINE_CONFIG: >-
        {"base_url_env": "LABELER_INFERENCE_BASE_URL", "api_key_env": null,
        "model": "qwen3-vl", "max_pixels": 1048576, "structured_output": "auto",
        "max_images": 64}
  inference-labeler-runs:
    environment:
      LABELER_CONFIG_FILE: /app/configs/remote-vllm-openai.json
      LABELER_ENGINE_CONFIG: >-
        {"base_url_env": "LABELER_INFERENCE_BASE_URL", "api_key_env": null,
        "model": "qwen3-vl", "max_pixels": 1048576, "structured_output": "auto",
        "max_images": 64, "default_headers_env": {"x-voxel-tenant-id":
        "FIFTYONE_INFERENCE_TENANT_ID", "x-voxel-principal-id":
        "FIFTYONE_INFERENCE_PRINCIPAL_ID"}}
```

In `LABELER_ENGINE_CONFIG`:

- `default_headers_env` makes the runs worker name the org of each run.
  The inference service requires this.
- `model` is the model's `name`.
- `api_key_env: null` makes the labeler send `INFERENCE_SHARED_TOKEN`
  to the inference service.
- `max_pixels` limits the size of each image.
  The labeler requires it.
- `structured_output: auto` constrains classification
  with a JSON schema (`response_format`),
  so the host must support that.
- `max_images` is the model's `limits.maxImagesPerRequest`,
  and it's the labeler's only limit.
  Because the labeler sends images inline,
  this limit bounds how many examples a test can carry.
  It also keeps each request under the inference service's `MAX_BODY_BYTES`.

Don't set `LABELER_MODEL_LIMITS`.
The labeler estimates image tokens for Gemma,
so a context window sizes the examples wrong for other models.
We wrote the labeler's prompts and parsing for Gemma,
so check the labels it produces on your model.

#### Own model servers

An organization can label with its own OpenAI-compatible model server:
in Models > Connections, a connection with its own endpoint,
switched on for the Agentic Labeler, with a model family for each model.
The inference service calls that server for the organization.
By default it calls only public addresses, over https,
with a certificate from a public CA.
For a server inside your network:

- Set `OWN_SERVER_ALLOW_CIDRS` to the ranges it may resolve to,
  such as `10.0.0.0/8`.
  Loopback, link-local (the cloud metadata server) and multicast
  addresses stay refused whatever this says.
- If its certificate comes from an internal CA,
  mount the CA bundle into the inference container
  and set `OWN_SERVER_CA_FILE` to its path.
  The certificate and the host name are always checked,
  and plain http is refused.

#### Things to know

- **Token rotation.**
  The service reads the token only at start,
  and it accepts only one token.
  To rotate it,
  change `INFERENCE_SHARED_TOKEN` and recreate the stack.
  Every caller switches at once,
  and the service refuses the old token.
- **Token scope.**
  The token only proves that a caller is part of the deployment.
  Anyone who has it can call as any organization.
  The labeler checks the same token,
  then trusts the organization its callers name.
  The labeler publishes no port,
  so only containers in this Compose project reach it.
  The model server checks no token
  unless you set `MODEL_SERVER_TOKEN`.
  See the [Model Server](#model-server) section.
- **Labeler media.**
  The labeler fetches media itself.
  By default, it fetches only from public addresses,
  over https on port 443.
  For media in a private object store,
  set these on `inference-labeler`:
  - `LABELER_FETCH_ALLOWED_HOSTS`: the store's host names
  - `LABELER_FETCH_ALLOWED_NETWORKS`: the store's private address ranges
  - `LABELER_FETCH_ALLOWED_PORTS`: the store's port, when not 443
  - `LABELER_FETCH_ALLOW_HTTP`: `"true"` for plain http

  Write lists as JSON strings, not YAML lists.
  For example, for a MinIO at `http://minio:9000`:

  ```yaml
  services:
    inference-labeler:
      environment:
        LABELER_FETCH_ALLOWED_HOSTS: '["minio"]'
        LABELER_FETCH_ALLOWED_NETWORKS: '["172.16.0.0/12"]'
        LABELER_FETCH_ALLOWED_PORTS: '[9000]'
        LABELER_FETCH_ALLOW_HTTP: "true"
  ```

- **Labeler memory.**
  Each job running at once needs about 4 GB of memory in the labeler.
- **GPU.**
  For a GPU model server,
  see the [Model Server](#model-server) section.

### Model Server

The FiftyOne model server runs the models
that the inference service sends embeddings, predictions and segmentation to.
It ships in `compose.model-server.yaml`,
runs on CPU,
and works on any host.
Ask your Voxel51 support team for its image,
and set it in `.env`:

```shell
MODEL_SERVER_IMAGE=<repository>:<tag>
```

On the worker that runs FiftyOne Enterprise,
add it to your usual `-f` set:

```shell
docker compose \
  -f compose.yaml \
  -f compose.dedicated-plugins.yaml \
  -f compose.delegated-operators.yaml \
  -f compose.model-server.yaml \
  -f compose.override.yaml \
  up -d
```

To run it on another worker:

1. Copy `compose.model-server.yaml` to that worker.
   For a GPU, also copy `compose.model-server.gpu.yaml`.
1. Create a `.env` there that sets:
   - `MODEL_SERVER_IMAGE`
   - `MODEL_SERVER_BIND_ADDRESS`, the worker's own address
1. Start the model server alone:

   ```shell
   docker compose -f compose.model-server.yaml up -d
   ```

For NVIDIA GPUs,
add `compose.model-server.gpu.yaml` after `compose.model-server.yaml`.
Set `NVIDIA_GPU_COUNT` in `.env`
(default `1`).
The GPU file needs a Linux host with:

- the NVIDIA driver
- nvidia-container-toolkit
- the `nvidia` runtime configured in dockerd

SAM2 and video models are too slow on CPU.

To require a bearer token, set `MODEL_SERVER_TOKEN`.
Every call then needs `Authorization: Bearer <token>`,
except `/healthz` and `/readyz`.
This includes `/metrics`,
so anything that scrapes it must send the token.
Give the inference service the same `MODEL_SERVER_TOKEN`.

> [!WARNING]
> Without `MODEL_SERVER_TOKEN`, the model server checks no token.
> By default, it binds its port to `127.0.0.1`,
> so only its own host reaches it.
> When you bind it to another address,
> firewall `MODEL_SERVER_BIND_PORT`
> so only the FiftyOne Enterprise host can reach it.
> Docker's published ports bypass ufw and firewalld,
> so use the `DOCKER-USER` iptables chain or a cloud security group.
> If anything besides the inference service can reach it,
> also set `MODEL_SERVER_ALLOWED_MODELS`,
> `MODEL_SERVER_ALLOWED_MODEL_KWARGS`
> and `MODEL_SERVER_ALLOWED_MEDIA_PREFIXES`.

### Snapshot Archival

Since version v1.5, FiftyOne Enterprise supports
[archiving snapshots](https://docs.voxel51.com/enterprise/dataset_versioning.html#snapshot-archival)
to cold storage locations to prevent filling up the MongoDB database. Supported
locations are network mounted filesystems and cloud storage folders.

Please refer to the
[snapshot archival configuration documentation](./docs/configuring-snapshot-archival.md)
for configuring snapshot archival.

### Static Banner Configuration

FiftyOne Enterprise v2.6 introduces the ability to add a static banner to the
application.

Banner text is configured with `FIFTYONE_APP_BANNER_TEXT`.

Banner background color is configured with `FIFTYONE_APP_BANNER_COLOR`.

Banner text color is configured with:
`casSettings.env.FIFTYONE_APP_BANNER_TEXT_COLOR` and
`teamsAppSettings.env.FIFTYONE_APP_BANNER_TEXT_COLOR`

Examples:

```yaml
services:
  teams-app:
    environment:
      FIFTYONE_APP_BANNER_COLOR: `green | rgb(34,139,34") | '#f1f1f1'`
      FIFTYONE_APP_BANNER_TEXT_COLOR: `green | rgb(34,139,34") | '#f1f1f1'`
      FIFTYONE_APP_BANNER_TEXT: "Internal Deployment"
  teams-cas:
    environment:
      FIFTYONE_APP_BANNER_COLOR: `green | rgb(34,139,34") | '#f1f1f1'`
      FIFTYONE_APP_BANNER_TEXT_COLOR: `green | rgb(34,139,34") | '#f1f1f1'`
      FIFTYONE_APP_BANNER_TEXT: "Internal Deployment"
```

### Storage Credentials and `FIFTYONE_ENCRYPTION_KEY`

Containers based on the `fiftyone-teams-api` and `fiftyone-app`
images must include the `FIFTYONE_ENCRYPTION_KEY` variable.
This key is used to encrypt storage credentials in the MongoDB database.

To generate a value for `FIFTYONE_ENCRYPTION_KEY`, run this
Python code and add the output to your `.env` file.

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
mounted into containers or provided via environment variables.

FiftyOne Enterprise continues to support the use of environment variables to set
storage credentials in the application context and is providing an alternate
configuration path.

### Terms of Service, Privacy, and Imprint URLs

FiftyOne Enterprise v2.6 introduces the ability to override the Terms of
Service, Privacy, and Imprint (optional) links if required in the App.

Configure the URLs by setting the following environment variables in your
`compose.override.yaml`.

Terms of Service URL is configured with `FIFTYONE_APP_TERMS_URL`.

Privacy URL is configured with `FIFTYONE_APP_PRIVACY_URL`.

Imprint/Impressum URL is configured with `FIFTYONE_APP_IMPRINT_URL`

Examples:

```yaml
services:
  teams-app:
    environment:
      FIFTYONE_APP_TERMS_URL: https://abc.com/tos
      FIFTYONE_APP_PRIVACY_URL: https://abc.com/privacy
      FIFTYONE_APP_IMPRINT_URL: https://abc.com/imprint
```

## Validating

After deploying FiftyOne Enterprise and configuring authentication, please
follow
[validating your deployment](https://github.com/voxel51/fiftyone-teams-app-deploy/blob/main/docs/validating-deployment.md).

## Health Checks And Monitoring

### Basic Health Assessment

Containers will report their status in the output of `docker compose ps`:

```shell
docker compose ps --format "table {{.Name}}\t{{.Service}}\t{{.RunningFor}}\t{{.Status}}"
```

Expected output for a healthy deployment:

```shell
NAME                              SERVICE                   CREATED       STATUS
compose-fiftyone-app-1            fiftyone-app              2 weeks ago   Up 2 weeks
compose-fiftyone-app-telemetry-1  fiftyone-app-telemetry    2 weeks ago   Up 2 weeks
compose-teams-api-1               teams-api                 2 weeks ago   Up 2 weeks
compose-teams-api-telemetry-1     teams-api-telemetry       2 weeks ago   Up 2 weeks
compose-teams-app-1               teams-app                 2 weeks ago   Up 2 weeks
compose-teams-cas-1               teams-cas                 2 weeks ago   Up 2 weeks
compose-teams-do-1                teams-do                  2 weeks ago   Up 2 weeks
compose-teams-do-telemetry-1      teams-do-telemetry        2 weeks ago   Up 2 weeks
compose-teams-plugins-1           teams-plugins             2 weeks ago   Up 2 weeks
compose-teams-plugins-telemetry-1 teams-plugins-telemetry   2 weeks ago   Up 2 weeks
compose-telemetry-redis-1         telemetry-redis           2 weeks ago   Up 2 weeks
```

Note that number of containers and containers names may vary per deployment.

### Troubleshooting Unhealthy Containers

If containers show unhealthy states (e.g., `Restarting`, `Exited`):

1. **Get detailed container information**:

   ```shell
   docker inspect <container-name>
   ```

1. **Check application logs**:

   ```shell
   docker compose logs <service-name>
   ```

## Environment Variables

| Variable                                     | Purpose                                                                                                                                                                                                                                                                        | Required                  |
| -------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------- |
| `API_BIND_ADDRESS`                           | The host address that `fiftyone-teams-api` should bind to; `127.0.0.1` is appropriate for this in most cases                                                                                                                                                                   | Yes                       |
| `API_BIND_PORT`                              | The host port that `fiftyone-teams-api` should bind to; the default is `8000`                                                                                                                                                                                                  | Yes                       |
| `API_LOGGING_LEVEL`                          | Logging Level for `teams-api` service                                                                                                                                                                                                                                          | Yes                       |
| `API_URL`                                    | The URL that `fiftyone-teams-app` should use to communicate with `fiftyone-teams-api`; `teams-api` is the compose service name                                                                                                                                                 | Yes                       |
| `APP_BIND_ADDRESS`                           | The host address that `fiftyone-teams-app` should bind to; `127.0.0.1` is appropriate in most cases                                                                                                                                                                            | Yes                       |
| `APP_BIND_PORT`                              | The host port that `fiftyone-teams-app` should bind to the default is `3000`                                                                                                                                                                                                   | Yes                       |
| `APP_USE_HTTPS`                              | Set this to true if your Application endpoint uses TLS; this should be `true` in most cases'                                                                                                                                                                                   | Yes                       |
| `BASE_URL`                                   | The URL where you plan to deploy your FiftyOne Enterprise                                                                                                                                                                                                                      | Yes                       |
| `CAS_AGENT_SCOPE_ENABLED`                    | Enable the agent scope (CLI and MCP access to operators via OAuth 2.1 + PKCE); requires `CAS_DEVICE_AUTH_ENABLED: true`; the default is `false`                                                                                                                                | No                        |
| `CAS_BASE_URL`                               | The URL that FiftyOne Enterprise Services should use to communicate with `teams-cas`; `teams-cas` is the compose service                                                                                                                                                       | Yes                       |
| `CAS_BIND_ADDRESS`                           | The host address that `teams-cas` should bind to; `127.0.0.1` is appropriate in most cases                                                                                                                                                                                     | Yes                       |
| `CAS_BIND_PORT`                              | The host port that `teams-cas` should bind to; the default is `3030`                                                                                                                                                                                                           | Yes                       |
| `CAS_DATABASE_NAME`                          | The MongoDB Database that the `teams-cas` service should use; the default is `fiftyone-cas`                                                                                                                                                                                    | Yes                       |
| `CAS_DEBUG`                                  | The logs that `teams-cas` should provide to stdout; see [debug](https://www.npmjs.com/package/debug) for documentation                                                                                                                                                         | Yes                       |
| `CAS_DEFAULT_USER_ROLE`                      | The default role when users initially log into the FiftyOne Enterprise application; the default is `GUEST`                                                                                                                                                                     | Yes                       |
| `CAS_DEVICE_AUTH_ENABLED`                    | Enable the device and OAuth 2.1 + PKCE authorization endpoints that the agent scope depends on; the default is `false`                                                                                                                                                         | No                        |
| `CAS_MONGODB_URI`                            | The MongoDB Connection STring for CAS; this will default to `FIFTYONE_DATABASE_URI`                                                                                                                                                                                            | No                        |
| `CAS_OAUTH_RESOURCE`                         | The resource this deployment's agent-scoped OAuth tokens are bound to (RFC 8707); must equal `FIFTYONE_MCP_RESOURCE_URL` exactly; defaults to `${BASE_URL}/api/proxy/fiftyone-teams`                                                                                           | No                        |
| `CAS_SERVICE_AUTH_ALLOWED`                   | Comma-separated service names allowed to call CAS's internal key-resolution endpoint; empty disables the endpoint entirely; set to `teams-plugins` for the agent gateway                                                                                                       | No                        |
| `FIFTYONE_APP_ALLOW_MEDIA_EXPORT`            | Set this to `"false"` if you want to disable media export options                                                                                                                                                                                                              | No                        |
| `FIFTYONE_APP_ANONYMOUS_ANALYTICS_ENABLED`   | Controls whether anonymous analytics are captured for the application. Set to false to opt-out of anonymous analytics.                                                                                                                                                         | No                        |
| `FIFTYONE_APP_BANNER_COLOR`                  | Global banner background color in App                                                                                                                                                                                                                                          | No                        |
| `FIFTYONE_APP_BANNER_TEXT_COLOR`             | Global banner text color in App                                                                                                                                                                                                                                                | No                        |
| `FIFTYONE_APP_BANNER_TEXT`                   | Global banner text in App                                                                                                                                                                                                                                                      | No                        |
| `FIFTYONE_APP_TERMS_URL`                     | Terms of Service URL used in App                                                                                                                                                                                                                                               | No                        |
| `FIFTYONE_APP_PRIVACY_URL`                   | Privacy URL used in App                                                                                                                                                                                                                                                        | No                        |
| `FIFTYONE_APP_IMPRINT_URL`                   | Imprint URL used in App                                                                                                                                                                                                                                                        | No                        |
| `FIFTYONE_APP_TEAMS_SDK_RECOMMENDED_VERSION` | The recommended fiftyone SDK version. This will be displayed in install modal (i.e. `pip install ... fiftyone==2.27.0`)                                                                                                                                                        | No                        |
| `FIFTYONE_APP_THEME`                         | The default theme configuration for your FiftyOne Enterprise application as described [in our documentation](https://docs.voxel51.com/user_guide/config.html#configuring-the-app)                                                                                              | No                        |
| `FIFTYONE_APP_DEFAULT_QUERY_PERFORMANCE`     | Controls whether Query Performance mode is enabled by default for every dataset for the application. Set to false to set default mode to off.                                                                                                                                  | No                        |
| `FIFTYONE_APP_ENABLE_QUERY_PERFORMANCE`      | Controls whether Query Performance mode is enabled for the application. Set to false to disable Query Performance mode for entire application.                                                                                                                                 | No                        |
| `FIFTYONE_APP_DEPLOYMENT_CHARACTERISTICS`    | Deployment characteristics for the `teams-app`                                                                                                                                                                                                                                 | No                        |
| `FIFTYONE_API_URI`                           | The URI to be displayed in the `Install FiftyOne` Modal and `API Keys` configuration screens                                                                                                                                                                                   | No                        |
| `FIFTYONE_AUTH_SECRET`                       | The secret used for services to authenticate with `teams-cas`; also used to login to the SuperAdmin UI                                                                                                                                                                         | Yes                       |
| `FIFTYONE_CAS_PUBLIC_URL`                    | The publicly-reachable URL for `teams-cas`, used by `teams-plugins` to build OAuth discovery docs; defaults to `${BASE_URL}/cas/api`                                                                                                                                           | No                        |
| `FIFTYONE_CAS_SERVICE_AUTH_MODE`             | How `teams-plugins` authenticates to CAS's internal key-resolution endpoint; `insecure-dev` is the only option that works without a GCP service account, and the default                                                                                                       | No                        |
| `FIFTYONE_CAS_URL`                           | The internal URL that `teams-plugins` should use to communicate with `teams-cas`; defaults to `http://teams-cas:3000/cas/api`                                                                                                                                                  | No                        |
| `FIFTYONE_DATABASE_NAME`                     | The MongoDB Database that `fiftyone-app`, `teams-api`, and `teams-app` use for FiftyOne Enterprise dataset metadata; the default is `fiftyone`                                                                                                                                 | Yes                       |
| `FIFTYONE_DATABASE_URI`                      | The MongoDB Connection String for FiftyOne Enterprise dataset metadata                                                                                                                                                                                                         | Yes                       |
| `FIFTYONE_DEFAULT_APP_ADDRESS`               | The host address that `fiftyone-app` should bind to; `127.0.0.1` is appropriate in most cases                                                                                                                                                                                  | Yes                       |
| `FIFTYONE_DEFAULT_APP_PORT`                  | The host port that `fiftyone-app` should bind to; the default is `5151`                                                                                                                                                                                                        | Yes                       |
| `FIFTYONE_DO_REQUEUE_DELAY_MINUTES`          | The number of minutes an operation can sit in a queued state before being requeued. Can be any positive number. Default is `30`.                                                                                                                                               | No                        |
| `FIFTYONE_DO_REQUEUE_MAX_ATTEMPTS`           | The number of times an operation is requeued before being terminated. `-1` will never terminate. `0` will terminate without requeue. Default is `3`.                                                                                                                           | No                        |
| `FIFTYONE_DO_EXPIRATION_DAYS`                | Deprecated use `FIFTYONE_DO_LEGACY_EXPIRATION_MINUTES` instead. The amount of time in days that an unmonitored delegated operation can run before being automatically terminated. Default is 1 day.                                                                            | No                        |
| `FIFTYONE_DO_EXPIRATION_MINUTES`             | The amount of time in minutes that a monitored delegated operation can run without reporting its status before being automatically terminated. If your executor was launched with the `-m` argument or is push based, then it is monitored. Default is 30 minutes.             | No                        |
| `FIFTYONE_DO_LEGACY_EXPIRATION_MINUTES`      | The amount of time in minutes that an unmonitored delegated operation can run before being automatically terminated. Default is `FIFTYONE_DO_EXPIRATION_DAYS` converted to minutes. If this field is provided it will override `FIFTYONE_DO_EXPIRATION_DAYS`.                  | No                        |
| `FIFTYONE_ENCRYPTION_KEY`                    | Used to encrypt storage credentials in MongoDB                                                                                                                                                                                                                                 | Yes                       |
| `FIFTYONE_ENV`                               | GraphQL verbosity for the `fiftyone-teams-api` service; `production` will not log every GraphQL query, any other value will                                                                                                                                                    | No                        |
| `FIFTYONE_LOGGING_FORMAT`                    | The format to use for log messages; `json` or `text`. The default is `text`.                                                                                                                                                                                                   | No                        |
| `FIFTYONE_MCP_RESOURCE_URL`                  | The URL agent-scoped MCP/CLI tokens are bound to; must equal `CAS_OAUTH_RESOURCE` exactly; defaults to `${BASE_URL}/api/proxy/fiftyone-teams`                                                                                                                                  | No                        |
| `FIFTYONE_PLUGINS_DIR`                       | Persistent directory inside the containers for plugins to be mounted to. `teams-api` must have write access to this directory, all plugin nodes must have read access to this directory.                                                                                       | No                        |
| `FIFTYONE_SAM2_FEATURE_CACHE_SIZE`           | Frames of SAM2 image features the model server keeps per video; the default is `16`, sized for a 48 GB GPU                                                                                                                                                                     | No                        |
| `FIFTYONE_SAM2_LAZY_FRAMES`                  | `1`, the default, makes the model server decode SAM2 video frames as they are read rather than the whole clip; `0` turns it off                                                                                                                                                | No                        |
| `FIFTYONE_SAM2_PROPAGATION_CONCURRENCY`      | SAM2 video propagations the model server runs at once; the default is `4`, sized for a 48 GB GPU                                                                                                                                                                               | No                        |
| `FIFTYONE_SAM2_VIDEO_CACHE_SIZE`             | Videos the model server keeps ready for SAM2, least recently used evicted first; the default is `4`, sized for a 48 GB GPU                                                                                                                                                     | No                        |
| `FIFTYONE_SIGNED_URL_EXPIRATION`             | Set the time-to-live for signed URLs generated by the application in hours. Set in the `fiftyone-app` service.                                                                                                                                                                 | 24                        |
| `FIFTYONE_SNAPSHOTS_ARCHIVE_PATH`            | Full path to network-mounted file system or a cloud storage path to use for snapshot archive storage. The default `None` means archival is disabled.                                                                                                                           | No                        |
| `FIFTYONE_SNAPSHOTS_MAX_IN_DB`               | The max total number of Snapshots allowed at once. -1 for no limit. If this limit is exceeded then automatic archival is triggered if enabled, otherwise an error is raised.                                                                                                   | No                        |
| `FIFTYONE_SNAPSHOTS_MAX_PER_DATASET`         | The max number of Snapshots allowed per dataset. -1 for no limit. If this limit is exceeded then automatic archival is triggered if enabled, otherwise an error is raised.                                                                                                     | No                        |
| `FIFTYONE_SNAPSHOTS_MIN_LAST_LOADED_SEC`     | The minimum last-loaded age in seconds (as defined by `now-last_loaded_at`) a snapshot must meet to be considered for automatic archival. This limit is intended to help curtail automatic archival of a snapshot a user is actively working with. The default value is 1 day. | No                        |
| `FIFTYONE_TEAMS_PROXY_URL`                   | The URL that `fiftyone-teams-app` will use to proxy requests to `fiftyone-app`                                                                                                                                                                                                 | Yes                       |
| `GRAPHQL_DEFAULT_LIMIT`                      | Default GraphQL limit for results                                                                                                                                                                                                                                              | No                        |
| `HTTP_PROXY_URL`                             | The URL for your environment http proxy                                                                                                                                                                                                                                        | No                        |
| `HTTPS_PROXY_URL`                            | The URL for your environment https proxy                                                                                                                                                                                                                                       | No                        |
| `INFERENCE_MAX_BODY_BYTES`                   | Largest request body in bytes the inference service accepts; the default is `67108864`                                                                                                                                                                                         | No                        |
| `INFERENCE_SHARED_TOKEN`                     | The token every caller of the inference service sends, at least 32 characters; see [Inference Service](#inference-service)                                                                                                                                                     | Inference overlay only    |
| `LOCAL_LICENSE_FILE_DIR`                     | Location of the directory that contains the FiftyOne Enterprise license file on the local server.                                                                                                                                                                              | Yes                       |
| `MODEL_SERVER_ALLOWED_MEDIA_PREFIXES`        | JSON list of the scheme and host prefixes the model server fetches media from, such as `["https://minio.internal"]`; the default `[]` means any                                                                                                                                | No                        |
| `MODEL_SERVER_ALLOWED_MODELS`                | JSON list of the models the model server serves at all; the default `[]` means any zoo model                                                                                                                                                                                   | No                        |
| `MODEL_SERVER_ALLOWED_MODEL_KWARGS`          | JSON list of the model arguments the model server passes to the zoo loader; the default `[]` means any                                                                                                                                                                         | No                        |
| `MODEL_SERVER_BIND_ADDRESS`                  | The host address the model server binds to; the default `127.0.0.1` reaches it from its own host only. See [Model Server](#model-server)                                                                                                                                       | No                        |
| `MODEL_SERVER_BIND_PORT`                     | The host port the model server binds to; the default is `8080`                                                                                                                                                                                                                 | No                        |
| `MODEL_SERVER_DECLARATIONS`                  | JSON list of zoo models the model server image does not declare, in its `catalog.py` fields; the inference service adds them with no rebuild. Add each to `MODEL_SERVER_ALLOWED_MODELS` when that is set. The default `[]` adds none                                           | No                        |
| `MODEL_SERVER_IMAGE`                         | The model server image, as `repository:tag`                                                                                                                                                                                                                                    | Model server only         |
| `MODEL_SERVER_MAX_LOADED_MODELS`             | Models the model server keeps loaded at once, least recently used evicted first; the default is `6`                                                                                                                                                                            | No                        |
| `MODEL_SERVER_PRELOAD`                       | JSON list of the models the model server loads at start; the default is `["siglip-base-patch16-224-torch"]`                                                                                                                                                                    | No                        |
| `MODEL_SERVER_TOKEN`                         | Bearer token the model server requires on every call but `/healthz` and `/readyz`, `/metrics` included; empty means none                                                                                                                                                       | No                        |
| `MODEL_SERVER_URL`                           | The model server the inference service calls; the default `http://model-server:8080` is `compose.model-server.yaml` on the same worker                                                                                                                                         | No                        |
| `NO_PROXY_LIST`                              | The list of servers that should bypass the proxy; if a proxy is in use this must include the FiftyOne services (`fiftyone-app,teams-api,teams-app,teams-cas`), plus `teams-plugins` for dedicated plugins and `inference,inference-labeler,model-server` with inference        | No                        |
| `OWN_SERVER_ALLOW_CIDRS`                     | Comma separated private ranges (CIDRs) an organization's own model server may resolve to; empty allows public addresses only; see [Own model servers](#own-model-servers)                                                                                                      | No                        |
| `OWN_SERVER_CA_FILE`                         | Path, inside the inference container, of a PEM CA bundle own model servers' certificates chain to, trusted beside the public CAs                                                                                                                                               | No                        |
| `OWN_SERVER_DENY_CIDRS`                      | Comma separated ranges (CIDRs) refused for own model servers on top of the built-in list                                                                                                                                                                                       | No                        |

<!-- Reference Links -->
[docker-install]: https://docs.docker.com/engine/install/
[docker-compose-install]: https://docs.docker.com/compose/install/
[docker-hub]: https://hub.docker.com/
