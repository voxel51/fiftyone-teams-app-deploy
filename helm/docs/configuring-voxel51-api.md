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
- [Storage](#storage)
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
set for a first install.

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

## Logging in from the CLI

API keys created in the app work as they are. `v51 auth login` in a browser
needs the keys CAS issues: set `V51_AGENT_KEYS: "true"` in
`voxel51ApiSettings.env`, and add `voxel51-api` to `CAS_SERVICE_AUTH_ALLOWED`
in `casSettings.env`.

## Monitoring

Prometheus metrics are served on the container port `9090` at `/metrics`.
That port is not part of the Service, so metrics are never reachable through
the ingress. `/health` and `/ready` are served on the public port.
