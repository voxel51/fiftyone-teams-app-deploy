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

# Configuring the Billing Page

Deployments with a usage-based billing license
get a **Settings > Billing** page in the FiftyOne Enterprise App.
On this page, admins see:

- The reporting status
- The current quarter's invoice estimate, if you turn it on
- The usage the deployment reports
- The reporting actions:
  - Submit a usage report now
  - On air-gapped deployments,
    download the usage report
    and upload the enablement token that Customer Success sends back

The `teams-api` service environment variable `FIFTYONE_BILLING_PAGE`
sets how much the billing page shows:

| Value              | Settings > Billing                                           | `teams-api`                                                                    |
| ------------------ | ------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `full`             | Shows status, invoice estimate, usage, and reporting actions | Serves everything                                                              |
| `status` (default) | Shows status, usage, and reporting actions, but no estimate  | Never returns the invoice estimate                                             |
| `off`              | Hidden from the settings menu, and its queries don't run     | Refuses the billing details query and the submit, download, and upload actions |

`teams-api` enforces the value,
so the API refuses the same reads and actions that the page hides.
`teams-api` treats an unrecognized value as `off`.

The setting doesn't change usage reporting itself.
`teams-cas` keeps reporting on its normal schedule.
Admins still see the banner
when the enablement token is due for renewal or has expired.

## Reported usage

Each usage report also carries the deployment's usage,
one value per organization, metric, and UTC day:

- Data levels: datasets, samples, and database storage
- Annotation hours and annotation submissions,
  split by annotate and review stage
- Delegated operation runs, from queued to finished or failed

Annotation metrics need Activity capture to be enabled.
Without it, the report carries the other metrics only.

Air-gapped usage report files include the same usage,
so the usage report download needs no extra step.

Admins see the latest reported value of each metric,
and the quarter's total for hours,
under **Reported usage** on the billing page.
The **Consumption** tab of **Monitoring > Usage activity**
links to the billing page.

## Set the value

Set the value in your `.env` file:

```shell
FIFTYONE_BILLING_PAGE=<BILLING_VALUE>
```

Then run your usual `docker compose ... up -d` command
with the same `-f` files you deploy with.
Docker Compose recreates `teams-api` with the new value.
For example, with dedicated plugins:

```shell
docker compose \
  -f compose.yaml \
  -f compose.dedicated-plugins.yaml \
  -f compose.override.yaml \
  up -d
```

Always pass every `-f` file you deployed with, and no others.
If you leave one out, Docker Compose recreates services without its settings
(for example, `teams-api` without its plugin settings),
and can stop that file's services.
If you add one you don't use, Docker Compose creates its services.

## Usage insights (licences without billing)

Deployments without a usage-based billing license can send
the same usage reports to Voxel51 for insights only.
Voxel51 never prices or invoices them,
and they change nothing in the deployment:
seat limits stay as licensed, there is no billing page,
and a failed report is retried quietly without affecting users.

To opt in, ask Voxel51 for a usage insights write key.
It looks like `https://fo_ins_<id>:<secret>@billing.fiftyone.ai`:
it names the server to report to and identifies your reports.
Keep it secret like a password.
Set it as `FIFTYONE_USAGE_INSIGHTS` on `teams-cas`;
anything else, unset included, sends nothing.
To stop, remove it, or ask Voxel51 to revoke the key.

Each report is encrypted with the write key before it leaves the deployment.
Your license file is never sent.

Each report sends the same data as a billing report:

- Users: email, role, and join date, for active users only
- Service accounts: ID, name, role, and join date, for active accounts only
- User and service account activity:
  joins, leaves, and role changes, with timestamps
- Compute: each delegated operation run,
  with its operator name and queued, start and end times
- Daily usage totals:
  for example API calls, datasets, samples, annotations, and database size
- The organization ID and a deployment ID

No dataset contents, media, labels, or credentials are sent.
Outbound HTTPS to the billing server is needed.

Set it in your `.env` file,
then run your usual `docker compose ... up -d` command as above:

```shell
FIFTYONE_USAGE_INSIGHTS=https://fo_ins_<id>:<secret>@billing.fiftyone.ai
```
