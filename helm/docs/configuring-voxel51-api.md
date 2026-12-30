<!-- markdownlint-disable MD013 -->
# Configuring voxel51-api

`voxel51-api` is the service behind the `voxel51` Python SDK and the `v51`
CLI. It answers under `/api/v1` on the same host as the FiftyOne Enterprise
app, and reads the same database and the same API keys as `teams-api`. It is
off by default.

<!-- toc -->

- [Enabling](#enabling)
- [Routing](#routing)
- [Tasks](#tasks)
- [Management](#management)
- [Storage](#storage)
- [PostgreSQL datasets](#postgresql-datasets)
- [Running more than one pod](#running-more-than-one-pod)
- [Activity](#activity)
- [Logging in from the CLI](#logging-in-from-the-cli)
- [Monitoring](#monitoring)

<!-- tocstop -->

## Enabling

```yaml
voxel51ApiSettings:
  enabled: true
```

This renders one Deployment and one Service named `voxel51-api`. The database
connection, the database name, the auth secret and the address of `teams-cas`
come from the values `teams-api` already uses, so there is nothing else to
set for a first install. The chart also sets the address of `teams-api`
(`V51_MANAGEMENT_GRAPHQL_URL`), the address of the app (`V51_APP_URL`, from
`teamsAppSettings.dnsName`) and, when `teams-api` has them in
`apiSettings.env`, `FIFTYONE_DISABLED_OPERATORS` and
`FIFTYONE_DEFAULT_DATASET_PERMISSION`. A variable you name in
`voxel51ApiSettings.env` or `voxel51ApiSettings.secretEnv` replaces the one
the chart would set.

To check it, create an API key in the app and call:

```shell
curl -H "X-API-Key: ${KEY}" "https://${TEAMS_APP_DNS_NAME}/api/v1/whoami"
```

## Routing

With the chart managed ingress (`ingress.enabled: true`), the rule for
`/api/v1` is added to the host `teamsAppSettings.dnsName`, before the other
paths. Set `voxel51ApiSettings.ingress.path` and
`voxel51ApiSettings.ingress.pathType` if your ingress controller needs
another form, such as `/api/v1/*` with `ImplementationSpecific`.

When the ingress is managed outside the chart, route the prefix `/api/v1` of
the app's host to the Service `voxel51-api` on port `80`, without rewriting
the path. Uploads are sent to the storage bucket, not through this route, but
queries may run for a while: give the route the same timeout as `teams-api`.

## Tasks

`V51_TASKS_MODE: direct` (the default) writes delegated operations to the
database, where the delegated operators of this deployment pick them up. An
operator must be enabled for the caller as it is in the app.

The delegated operators run the work of the SDK with the built-in operators
of their image, so `voxel51-api` and the delegated operators must come from
the same release. `apiSettings.env.FIFTYONE_DISABLED_OPERATORS` applies to
tasks submitted here as it does in the app.

## Management

The management calls of the SDK (users, groups, API keys, dataset
permissions, secrets, plugins, snapshots) are forwarded to `teams-api`
inside the cluster, with the credential of the caller: `teams-api` decides
what each caller may do, as it does for the app.

## Storage

`voxel51-api` signs for storage with the cloud credentials your organization
saved in the app (Settings > Cloud storage credentials). It reads them from
the database and decrypts them with the deployment's encryption key, as the
other services do. There is no separate credential to create for it, and the
SDK and the CLI never receive these credentials: they get URLs signed for
one object each.

- A credential for named buckets gives access to those buckets. A
  credential without buckets is the provider's default.
- Credentials scoped to a group or a user apply to that group's members, or
  that user.
- Local media that the SDK or the CLI uploads goes to the organization's
  managed storage root, the same one the other services use: set it in the
  app (Settings > Infrastructure > Storage). A deployment that sets
  `FIFTYONE_MANAGED_STORAGE_ROOT` on `teams-api` instead must set the same
  variable in `voxel51ApiSettings.env`. The root must be a prefix inside a
  bucket that a saved credential serves. Without it, uploads answer `422`,
  and media that is already in a bucket can still be added by path.
- Deleting a dataset does not delete the files uploaded to it. An admin can
  remove them afterwards with `v51 storage rm -r`.
- A new, changed or removed credential takes effect within 30 seconds.

Supported credentials: AWS access keys and Google Cloud service account
keys. An AWS credential signs for its default region (`us-east-1` when
unset). AWS web identity roles, MinIO and Azure credentials are not used yet;
`voxel51-api` logs one warning for each. A deployment that reaches its
buckets only with the identity of its pods (Workload Identity, IRSA) has no
saved credential for `voxel51-api` to sign with: save one in the app.

Clients send media bytes to the bucket, not to this service, so they must be
able to reach the bucket. When a script reads a cloud path itself, it uses
the credentials of the machine it runs on.

## PostgreSQL datasets

Datasets are stored in MongoDB unless one is created with
`backend: postgres`. To allow those, create a database on a PostgreSQL
server, put its connection URI in a Secret, and name the Secret:

```yaml
voxel51ApiSettings:
  postgres:
    secretName: voxel51-api-postgres
    secretKey: uri
```

The chart does not install PostgreSQL. `voxel51-api` creates its schemas
and tables itself, so the role needs `CREATE` on the database. Each pod opens at
most `voxel51ApiSettings.postgres.maxConns` connections (20): keep
`replicaCount` times that under the connection limit of the server. Without
a Secret, a create with `backend: postgres` answers `501`.

## Running more than one pod

Each pod keeps its own rate limits and idempotency keys, so with the default
two pods a limit is counted per pod. To share them, name a Secret that holds
the URL of a Redis:

```yaml
voxel51ApiSettings:
  redis:
    secretName: voxel51-api-redis
    secretKey: url
```

Use an instance that may evict, not the queue of `fiftyoneMq`.

When a pod is told to stop it keeps serving for
`voxel51ApiSettings.shutdown.delaySeconds` (10) while the ingress takes it
out of rotation, then gives the requests in flight
`voxel51ApiSettings.shutdown.timeoutSeconds` (40) to finish.
`voxel51ApiSettings.terminationGracePeriodSeconds` (60) must cover both.

## Activity

When `activitySettings.enabled` is `true`, the changes made through the SDK
and the CLI are published to the queue of `fiftyoneMq` and appear in the
activity feed and the audit log with those made in the app. When it is
`false`, they are written to the log of `voxel51-api` only.

## Logging in from the CLI

API keys created in the app work as they are. `v51 auth login` in a browser
needs the keys CAS issues: set `V51_AGENT_KEYS: "true"` in
`voxel51ApiSettings.env`, and add `voxel51-api` to `CAS_SERVICE_AUTH_ALLOWED`
in `casSettings.env`.

## Monitoring

Prometheus metrics are served on the container port `9090` at `/metrics`.
That port is not part of the Service, so metrics are never reachable through
the ingress. `/health` and `/ready` are served on the public port.
