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

# Configuring Delegated Operation Log Archival

Since version v2.19, delegated operators no longer write run logs to files.
The logs of each delegated operation run are stored in MongoDB, where the
App shows them while the run is in progress and after it finishes.

`teams-api` checks once a day for runs whose logs are older than
`FIFTYONE_DO_LOG_RETENTION_DAYS` (default `30`), and removes those logs from
MongoDB. The logs of each run are first archived to one file, where the date
is the day it was archived:

- **Since v2.28:** under the
  [managed storage root](https://docs.voxel51.com/enterprise/installation.html#managed-storage-root),
  at `<ROOT>/do_logs/<YYYY>/<MM>/<DD>/<RUN_ID>.log`. If
  `FIFTYONE_DO_LOG_BUCKET_PATH` is set, it takes precedence (deprecated, see
  below).
- **Before v2.28:** only when `FIFTYONE_DO_LOG_BUCKET_PATH` is set, at
  `<FIFTYONE_DO_LOG_BUCKET_PATH>/<YYYY>/<MM>/<DD>/<RUN_ID>.log`.

The App keeps showing archived logs, and offers them for download. With no
archive location, the logs are deleted, and the App no longer shows them.
Logs are archived only to cloud storage (for example `s3://`, `gs://` or
Azure). When the location is a local path, `teams-api` logs an error and
keeps the logs in MongoDB.

`FIFTYONE_DELEGATED_OPERATION_LOG_PATH`, set on delegated operators before
v2.19, has no effect and can be removed.

| Variable                         | Set on      | Default | Description                                                                                                 |
| -------------------------------- | ----------- | ------- | ----------------------------------------------------------------------------------------------------------- |
| `FIFTYONE_DO_LOG_RETENTION_DAYS` | `teams-api` | `30`    | Days logs are kept in MongoDB before they are archived or deleted                                           |
| `FIFTYONE_DO_LOG_BUCKET_PATH`    | `teams-api` | unset   | Deprecated since v2.28. Cloud storage path to archive logs to, for example `gs://my-voxel51-bucket/do-logs` |

## Archiving under the managed storage root (v2.28 and later)

Configure a cloud managed storage root:

- In **Settings > Infrastructure > Storage**, an admin enters the managed
  storage root, or
- in `values.yaml`, set `apiSettings.env.FIFTYONE_MANAGED_STORAGE_ROOT`. The
  Storage page then shows the root as read-only.

Then:

- Optionally, change how long logs are kept in MongoDB in
  `apiSettings.env.FIFTYONE_DO_LOG_RETENTION_DAYS`.
- Ensure the
  [cloud credentials](https://docs.voxel51.com/enterprise/installation.html#cloud-credentials)
  loaded in the `teams-api` deployment can write under the root, and can create
  signed URLs for it so that users can download archived logs.

## Archiving to a bucket path (deprecated)

Before v2.28, `FIFTYONE_DO_LOG_BUCKET_PATH` is the only way to archive logs.
Since v2.28 it still works and takes precedence over the managed storage
root, but it is deprecated and will be removed in a future release.
While it is set, `teams-api` logs a deprecation warning the first time it
archives logs after starting.

Set it in `apiSettings.env`:

```yaml
apiSettings:
  env:
    FIFTYONE_DO_LOG_BUCKET_PATH: gs://my-voxel51-bucket/do-logs
    FIFTYONE_DO_LOG_RETENTION_DAYS: 30
```

The same cloud credential requirements apply to this path.
