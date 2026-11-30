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

Without a storage root, the storage routes answer `422` and the SDK can only
register media that is already in a bucket the deployment reads. To let
clients upload, set the root and the credentials the service signs with:

```yaml
voxel51ApiSettings:
  env:
    V51_STORAGE_MANAGED_ROOT: s3://my-bucket/voxel51
    V51_STORAGE_S3_REGION: us-east-1
  secretEnv:
    V51_STORAGE_S3_ACCESS_KEY_ID:
      secretName: voxel51-api-storage
      secretKey: accessKeyId
    V51_STORAGE_S3_SECRET_ACCESS_KEY:
      secretName: voxel51-api-storage
      secretKey: secretAccessKey
```

For Google Cloud Storage, use a `gs://` root with an HMAC key in
`V51_STORAGE_GCS_HMAC_ACCESS_ID` and `V51_STORAGE_GCS_HMAC_SECRET`. For an
S3-compatible store such as MinIO, also set `V51_STORAGE_S3_ENDPOINT`. The
service never moves media bytes: it signs the requests clients send to the
bucket, so clients must be able to reach the bucket.

## Logging in from the CLI

API keys created in the app work as they are. `v51 auth login` in a browser
needs the keys CAS issues: set `V51_AGENT_KEYS: "true"` in
`voxel51ApiSettings.env`, and add `voxel51-api` to `CAS_SERVICE_AUTH_ALLOWED`
in `casSettings.env`.

## Monitoring

Prometheus metrics are served on the container port `9090` at `/metrics`.
That port is not part of the Service, so metrics are never reachable through
the ingress. `/health` and `/ready` are served on the public port.
