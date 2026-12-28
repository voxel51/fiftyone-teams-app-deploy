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
MongoDB:

- When `FIFTYONE_DO_LOG_BUCKET_PATH` is set, the logs of each run are first
  archived to one file,
  `<FIFTYONE_DO_LOG_BUCKET_PATH>/<YYYY>/<MM>/<DD>/<RUN_ID>.log`, where the
  date is the day it was archived. The App keeps showing archived logs, and
  offers them for download.
- When it is not set, the logs are deleted, and the App no longer shows them.

`FIFTYONE_DELEGATED_OPERATION_LOG_PATH`, set on delegated operators before
v2.19, has no effect and can be removed.

| Variable                         | Set on      | Default | Description                                                                         |
| -------------------------------- | ----------- | ------- | ----------------------------------------------------------------------------------- |
| `FIFTYONE_DO_LOG_BUCKET_PATH`    | `teams-api` | unset   | Cloud storage path to archive logs to, for example `gs://my-voxel51-bucket/do-logs` |
| `FIFTYONE_DO_LOG_RETENTION_DAYS` | `teams-api` | `30`    | Days logs are kept in MongoDB before they are archived or deleted                   |

## Archiving to a cloud storage folder

- In `values.yaml`, set the cloud storage path (for example
    `gs://my-voxel51-bucket/do-logs`) in
  - `apiSettings.env.FIFTYONE_DO_LOG_BUCKET_PATH`
- Optionally, change how long logs are kept in MongoDB in
  - `apiSettings.env.FIFTYONE_DO_LOG_RETENTION_DAYS`
- Ensure the
    [cloud credentials](https://docs.voxel51.com/enterprise/installation.html#cloud-credentials)
    loaded in the `teams-api` deployment can write to this path, and
    can create signed URLs for it so that users can download archived logs.

```yaml
apiSettings:
  env:
    FIFTYONE_DO_LOG_BUCKET_PATH: gs://my-voxel51-bucket/do-logs
    FIFTYONE_DO_LOG_RETENTION_DAYS: 30
```
