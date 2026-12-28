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

# Configuring FiftyOne Enterprise Delegated Operators

This option may be added to any of the three existing
[plugin modes](./configuring-plugins.md).

To enable this mode and launch worker containers, use
[compose.delegated-operators.yaml](../compose.delegated-operators.yaml)
with `compose.yaml` and one of the three plugin configurations.

- Example `docker compose` command for enabling this mode on top of dedicated
  plugins mode, from the `docker` directory

    ```shell
    docker compose \
      -f compose.yaml \
      -f compose.dedicated-plugins.yaml \
      -f compose.delegated-operators.yaml \
      -f compose.override.yaml \
      up -d
    ```

> [!IMPORTANT]
> The `compose.delegated-operators.yaml` overlay defines three worker
> slots — `teams-do`, `teams-do-2`, `teams-do-3` — each paired with a
> telemetry sidecar. Slot 1 is always on (the default renders one
> observed worker); slots 2 and 3 are gated behind cumulative Compose
> profiles (`do-2`, `do-3`). Set `COMPOSE_PROFILES=do-N` to add slots
> up to N (cap of 3). This replaces the deprecated
> `FIFTYONE_DELEGATED_OPERATOR_WORKER_REPLICAS` environment variable.
> If you used on the <2.19 default of 3 workers, set `COMPOSE_PROFILES=do-3`.
> See
> [Scaling teams-do with telemetry](./configuring-telemetry.md#scaling-teams-do-with-telemetry)
> for the slot/profile reference and the rationale.

Delegated operation run logs are stored in MongoDB and archived by
`teams-api`. To keep logs after the retention period, see
[Configuring Delegated Operation Log Archival](./configuring-do-log-archival.md).
`FIFTYONE_DELEGATED_OPERATION_LOG_PATH` has no effect since v2.19.

To use plugins with custom dependencies, build and use
[Custom Plugins Images](../../docs/custom-plugins.md).
