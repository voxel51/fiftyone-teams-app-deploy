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

# Workload Identity With FiftyOne Enterprise

FiftyOne enterprise supports authentication to your cloud provider via
workload identity federation.

<!-- toc -->

- [Workload Identity With GCP](#workload-identity-with-gcp)
  - [Via `gcloud` CLI](#via-gcloud-cli)
  - [Via `terraform`](#via-terraform)
  - [Signing Media URLs](#signing-media-urls)
- [Workload Identity With AWS](#workload-identity-with-aws)
  - [Via AWS CLI](#via-aws-cli)
  - [Via Terraform](#via-terraform)
- [References](#references)

<!-- tocstop -->

## Workload Identity With GCP

For bare-minimum access, FiftyOne Enterprise needs the following permissions
for your media bucket(s) in GCP:

- `storage.buckets.get`
- `storage.buckets.list`
- `storage.folders.create`
- `storage.folders.get`
- `storage.folders.list`
- `storage.managedFolders.create`
- `storage.managedFolders.get`
- `storage.managedFolders.list`
- `storage.multipartUploads.abort`
- `storage.multipartUploads.create`
- `storage.multipartUploads.listParts`
- `storage.objects.create`
- `storage.objects.get`
- `storage.objects.list`

Workload Identity lets FiftyOne Enterprise read and write your media,
but it provides no key to sign media URLs with.
FiftyOne Enterprise signs URLs locally, without a network call,
so on Google Cloud Storage it also needs an HMAC key (recommended)
or a service account key file.
Without one, signing GCS URLs fails.
FiftyOne Enterprise does not use the IAM `signBlob` API,
so neither `iam.serviceAccounts.signBlob` nor
`roles/iam.serviceAccountTokenCreator` is needed.
See
[Signing Media URLs](#signing-media-urls).

### Via `gcloud` CLI

To configure workload identity via the `gcloud` CLI:

1. Create a custom IAM role in GCP:

    ```shell
    cat <<EOF >custom-role.yml
    title: "Voxel51 FiftyOne Enterpise Custom Role"
    description: "Bare Minimum FiftyOne Enterprise Service Account Role."
    stage: GA
    includedPermissions:
        - storage.buckets.get
        - storage.buckets.list
        - storage.folders.create
        - storage.folders.get
        - storage.folders.list
        - storage.managedFolders.create
        - storage.managedFolders.get
        - storage.managedFolders.list
        - storage.multipartUploads.abort
        - storage.multipartUploads.create
        - storage.multipartUploads.listParts
        - storage.objects.create
        - storage.objects.get
        - storage.objects.list
    EOF

    gcloud iam roles create "Voxel51FiftyOneEnterpriseCustomRole" \
        --project=IAM_SA_PROJECT_ID \
        --file=custom-role.yml
    ```

1. Create a new GCP Service Account in your project

    ```shell
    gcloud iam service-accounts create IAM_SA_NAME \
        --project=IAM_SA_PROJECT_ID
    ```

1. Grant your IAM service account access to the
   `projects/IAM_SA_PROJECT_ID/roles/Voxel51FiftyOneEnterpriseCustomRole`
   role:

    ```shell
    gcloud projects add-iam-policy-binding IAM_SA_PROJECT_ID \
        --member "serviceAccount:IAM_SA_NAME@IAM_SA_PROJECT_ID.iam.gserviceaccount.com" \
        --role "projects/IAM_SA_PROJECT_ID/roles/Voxel51FiftyOneEnterpriseCustomRole"  # pragma: allowlist secret
    ```

1. Create an IAM allow policy that gives the FiftyOne Enterprise ServiceAccounts
   access to impersonate the IAM service account:

    ```shell
    gcloud iam service-accounts add-iam-policy-binding IAM_SA_NAME@IAM_SA_PROJECT_ID.iam.gserviceaccount.com \
        --role roles/iam.workloadIdentityUser \
        --member "serviceAccount:IAM_SA_PROJECT_ID.svc.id.goog[FIFTYONE_NAMESPACE/FIFTYONE_SERVICEACCOUNT_NAME]"
    gcloud iam service-accounts add-iam-policy-binding IAM_SA_NAME@IAM_SA_PROJECT_ID.iam.gserviceaccount.com \
        --role roles/iam.workloadIdentityUser \
        --member "serviceAccount:IAM_SA_PROJECT_ID.svc.id.goog[FIFTYONE_NAMESPACE/FIFTYONE_SERVICEACCOUNT_NAME_TEAMS_API]"
    ```

1. Add the Kubernetes ServiceAccount annotations via your `values.yaml` file
   so that GKE sees the link between the service accounts:

    ```yaml
    apiSettings:
        rbac:
            serviceAccount:
                annotations:
                    iam.gke.io/gcp-service-account: IAM_SA_NAME@IAM_SA_PROJECT_ID.iam.gserviceaccount.com
    serviceAccount:
        annotations:
            iam.gke.io/gcp-service-account: IAM_SA_NAME@IAM_SA_PROJECT_ID.iam.gserviceaccount.com
    ```

### Via `terraform`

To configure workload identity via the `terraform`:

1. Create a custom IAM role in GCP:

    ```hcl
    resource "google_project_iam_custom_role" "voxel51_custom_role" {
        role_id     = "Voxel51FiftyOneEnterpriseCustomRole"
        title       = "Voxel51 FiftyOne Enterpise Custom Role"
        description = "Bare Minimum FiftyOne Enterprise Service Account Role."
        project     = IAM_SA_PROJECT_ID
        permissions = [
            "storage.buckets.get",
            "storage.buckets.list",
            "storage.folders.create",
            "storage.folders.get",
            "storage.folders.list",
            "storage.managedFolders.create",
            "storage.managedFolders.get",
            "storage.managedFolders.list",
            "storage.multipartUploads.abort",
            "storage.multipartUploads.create",
            "storage.multipartUploads.listParts",
            "storage.objects.create",
            "storage.objects.get",
            "storage.objects.list",
        ]
    }
    ```

1. Create a new GCP Service Account in your project

    ```hcl
    resource "google_service_account" "voxel51_service_account" {
        account_id   = IAM_SA_NAME
        project      = IAM_SA_PROJECT_ID
    }
    ```

1. Grant your IAM service account access to the
    `projects/IAM_SA_PROJECT_ID/roles/Voxel51FiftyOneEnterpriseCustomRole`
    role:

    ```hcl
    resource "google_project_iam_member" "custom_role_member" {
        project  = IAM_SA_PROJECT_ID
        role     = google_project_iam_custom_role.voxel51_custom_role.id
        member   = "serviceAccount:${google_service_account.voxel51_service_account.email}"
    }
    ```

1. Create an IAM allow policy that gives the FiftyOne Enterprise ServiceAccounts
   access to impersonate the IAM service account:

    ```hcl
    resource "google_service_account_iam_member" "voxel51_sa_workload_identity" {
        service_account_id = google_service_account.voxel51_service_account.name
        role               = "roles/iam.workloadIdentityUser"
        member             = "serviceAccount:${IAM_SA_PROJECT_ID}.svc.id.goog[${FIFTYONE_NAMESPACE}/${FIFTYONE_SERVICEACCOUNT_NAME}]"
    }

    resource "google_service_account_iam_member" "voxel51_sa_workload_identity_teams_api" {
        service_account_id = google_service_account.voxel51_service_account.name
        role               = "roles/iam.workloadIdentityUser"
        member             = "serviceAccount:${IAM_SA_PROJECT_ID}.svc.id.goog[${FIFTYONE_NAMESPACE}/${FIFTYONE_SERVICEACCOUNT_NAME_TEAMS_API}]"
    }
    ```

1. Add the Kubernetes ServiceAccount annotations via your `values.yaml` file
   so that GKE sees the link between the service accounts:

    ```yaml
    apiSettings:
        rbac:
            serviceAccount:
                annotations:
                    iam.gke.io/gcp-service-account: IAM_SA_NAME@IAM_SA_PROJECT_ID.iam.gserviceaccount.com
    serviceAccount:
        annotations:
            iam.gke.io/gcp-service-account: IAM_SA_NAME@IAM_SA_PROJECT_ID.iam.gserviceaccount.com
    ```

### Signing Media URLs

Google recommends avoiding user-managed service account keys,
so Voxel51 recommends an HMAC key on a service account
that can only read your media.
This service account is separate from the Workload Identity service account.
For all options, see
[GCS signing key](https://docs.voxel51.com/enterprise/installation.html#gcs-signing-key).

1. Create the service account:

    ```shell
    gcloud iam service-accounts create fiftyone-url-signer --project=PROJECT_ID --display-name="FiftyOne URL signer"
    ```

1. Grant it read access to each media bucket:

    ```shell
    gcloud storage buckets add-iam-policy-binding gs://BUCKET --member="serviceAccount:fiftyone-url-signer@PROJECT_ID.iam.gserviceaccount.com" --role="roles/storage.objectViewer"
    ```

    On a bucket that users upload into with "Upload from this computer",
    grant `roles/storage.objectUser` instead,
    since abandoned uploads are deleted with a signed request.

1. Create the HMAC key:

    ```shell
    gcloud storage hmac create fiftyone-url-signer@PROJECT_ID.iam.gserviceaccount.com --project=PROJECT_ID
    ```

    Keep the access ID and secret it returns.
    The secret cannot be retrieved later.

1. Store the key in a Kubernetes Secret:

    ```shell
    kubectl create secret generic fiftyone-gcs-hmac \
        --namespace FIFTYONE_NAMESPACE \
        --from-literal=accessId=HMAC_ACCESS_ID \
        --from-literal=secret=HMAC_SECRET
    ```

1. Set `FIFTYONE_GCS_HMAC_ACCESS_ID` and `FIFTYONE_GCS_HMAC_SECRET`
   on every FiftyOne Enterprise service that signs URLs
   via `secretEnv` in your `values.yaml`.
   If you already set `secretEnv` for one of these, add the two entries to it.

    ```yaml
    apiSettings:
        secretEnv:
            FIFTYONE_GCS_HMAC_ACCESS_ID:
                secretName: fiftyone-gcs-hmac
                secretKey: accessId
            FIFTYONE_GCS_HMAC_SECRET:
                secretName: fiftyone-gcs-hmac
                secretKey: secret
    appSettings:
        secretEnv:
            FIFTYONE_GCS_HMAC_ACCESS_ID:
                secretName: fiftyone-gcs-hmac
                secretKey: accessId
            FIFTYONE_GCS_HMAC_SECRET:
                secretName: fiftyone-gcs-hmac
                secretKey: secret
    # Only used when `pluginsSettings.enabled: true`
    pluginsSettings:
        secretEnv:
            FIFTYONE_GCS_HMAC_ACCESS_ID:
                secretName: fiftyone-gcs-hmac
                secretKey: accessId
            FIFTYONE_GCS_HMAC_SECRET:
                secretName: fiftyone-gcs-hmac
                secretKey: secret
    delegatedOperatorDeployments:
        template:
            secretEnv:
                FIFTYONE_GCS_HMAC_ACCESS_ID:
                    secretName: fiftyone-gcs-hmac
                    secretKey: accessId
                FIFTYONE_GCS_HMAC_SECRET:
                    secretName: fiftyone-gcs-hmac
                    secretKey: secret
    delegatedOperatorJobTemplates:
        template:
            secretEnv:
                FIFTYONE_GCS_HMAC_ACCESS_ID:
                    secretName: fiftyone-gcs-hmac
                    secretKey: accessId
                FIFTYONE_GCS_HMAC_SECRET:
                    secretName: fiftyone-gcs-hmac
                    secretKey: secret
    ```

Instead of the two variables, you may mount a JSON file
`{"access_id": "GOOG1E...", "secret": "..."}` on the same services
and set `FIFTYONE_GCS_HMAC_KEY_FILE` to its path.
A GCP credential added in Settings > Cloud storage can also carry
its own HMAC key.

If creating the key fails, check the organization policy
`iam.disableServiceAccountKeyCreation`.
It blocks creating both service account keys and HMAC keys,
and Google enforces it by default for organizations created on or after
May 3, 2024.
It is not retroactive: existing keys keep working.
An organization policy administrator (`roles/orgpolicy.policyAdmin`)
can let one project create the key, then restore the inherited policy:

```shell
gcloud resource-manager org-policies disable-enforce iam.disableServiceAccountKeyCreation --project=PROJECT_ID
# Create the HMAC key, then
gcloud resource-manager org-policies delete iam.disableServiceAccountKeyCreation --project=PROJECT_ID
```

If the organization policy `storage.restrictAuthTypes` denies
`SERVICE_ACCOUNT_HMAC_SIGNED_REQUESTS`, `in:ALL_HMAC_SIGNED_REQUESTS`, or
`in:ALL_SIGNED_REQUESTS`, HMAC-signed requests fail with `403`.
The projects that hold your media buckets need an exception.

## Workload Identity With AWS

For bare-minimum access, FiftyOne Enterprise needs the following permissions
for your media bucket(s) in AWS:

- `s3:AbortMultipartUpload`
- `s3:CompleteMultipartUpload`
- `s3:CreateMultipartUpload`
- `s3:DeleteObject`
- `s3:GetBucketLocation`
- `s3:GetObject`
- `s3:ListBucket`
- `s3:ListBucketMultipartUploads`
- `s3:ListMultipartUploadParts`
- `s3:PutObject`

### Via AWS CLI

To configure workload identity via the AWS CLI:

1. Create a custom IAM policy for FiftyOne Enterprise:

    ```bash
    cat <<EOF >fiftyone-enterprise-policy.json
    {
        "Version": "2012-10-17",
        "Statement": [
            {
                "Sid": "FiftyOneEnterpriseS3Access",
                "Effect": "Allow",
                "Action": [
                    "s3:GetBucketLocation",
                    "s3:ListBucket",
                    "s3:ListBucketMultipartUploads"
                ],
                "Resource": "arn:aws:s3:::MEDIA_BUCKET_NAME"
            },
            {
                "Sid": "FiftyOneEnterpriseS3ObjectAccess",
                "Effect": "Allow",
                "Action": [
                    "s3:AbortMultipartUpload",
                    "s3:CompleteMultipartUpload",
                    "s3:CreateMultipartUpload",
                    "s3:DeleteObject",
                    "s3:GetObject",
                    "s3:ListMultipartUploadParts",
                    "s3:PutObject"
                ],
                "Resource": "arn:aws:s3:::MEDIA_BUCKET_NAME/*"
            }
        ]
    }
    EOF

    aws iam create-policy \
        --policy-name "Voxel51FiftyOneEnterpriseCustomPolicy" \
        --policy-document file://fiftyone-enterprise-policy.json \
        --description "Bare Minimum FiftyOne Enterprise IAM Policy"
    ```

1. Create a trust policy for workload identity
   (IRSA - IAM Roles for Service Accounts):

    ```bash
    cat <<EOF >fiftyone-trust-policy.json
    {
        "Version": "2012-10-17",
        "Statement": [
            {
                "Effect": "Allow",
                "Principal": {
                    "Federated": "arn:aws:iam::AWS_ACCOUNT_ID:oidc-provider/oidc.eks.AWS_REGION.amazonaws.com/id/EKS_OIDC_PROVIDER_ID"
                },
                "Action": "sts:AssumeRoleWithWebIdentity",
                "Condition": {
                    "StringEquals": {
                        "oidc.eks.AWS_REGION.amazonaws.com/id/EKS_OIDC_PROVIDER_ID:sub": [
                            "system:serviceaccount:FIFTYONE_NAMESPACE:FIFTYONE_SERVICEACCOUNT_NAME",
                            "system:serviceaccount:FIFTYONE_NAMESPACE:FIFTYONE_SERVICEACCOUNT_NAME_TEAMS_API"
                        ],
                        "oidc.eks.AWS_REGION.amazonaws.com/id/EKS_OIDC_PROVIDER_ID:aud": "sts.amazonaws.com"
                    }
                }
            }
        ]
    }
    EOF
    ```

1. Create a new IAM Role for FiftyOne Enterprise:

    ```bash
    aws iam create-role \
        --role-name "Voxel51FiftyOneEnterpriseCustomRole" \
        --assume-role-policy-document file://fiftyone-trust-policy.json \
        --description "FiftyOne Enterprise Service Role for EKS Workload Identity"
    ```

1. Attach the custom policy to the IAM role:

    ```bash
    aws iam attach-role-policy \
        --role-name "Voxel51FiftyOneEnterpriseCustomRole" \
        --policy-arn "arn:aws:iam::AWS_ACCOUNT_ID:policy/Voxel51FiftyOneEnterpriseCustomPolicy"
    ```

1. Add the Kubernetes ServiceAccount annotations via your `values.yaml` file
   so that EKS sees the link between the service accounts:

    ```yaml
    apiSettings:
        rbac:
            serviceAccount:
                annotations:
                    iam.gke.io/gcp-service-account: IAM_ROLE_ARN
    serviceAccount:
        annotations:
            eks.amazonaws.com/role-arn: IAM_ROLE_ARN
    ```

### Via Terraform

To configure workload identity via Terraform:

1. Create a custom IAM policy for FiftyOne Enterprise:

    ```hcl
    resource "aws_iam_policy" "voxel51_custom_policy" {
        name        = "Voxel51FiftyOneEnterpriseCustomPolicy"
        description = "Bare Minimum FiftyOne Enterprise IAM Policy"

        policy = jsonencode({
            Version = "2012-10-17"
            Statement = [
                {
                    Sid    = "FiftyOneEnterpriseS3Access"
                    Effect = "Allow"
                    Action = [
                        "s3:GetBucketLocation",
                        "s3:ListBucket",
                        "s3:ListBucketMultipartUploads"
                    ]
                    Resource = "arn:aws:s3:::${S3_BUCKET_NAME}"
                },
                {
                    Sid    = "FiftyOneEnterpriseS3ObjectAccess"
                    Effect = "Allow"
                    Action = [
                        "s3:AbortMultipartUpload",
                        "s3:CompleteMultipartUpload",
                        "s3:CreateMultipartUpload",
                        "s3:DeleteObject",
                        "s3:GetObject",
                        "s3:ListMultipartUploadParts",
                        "s3:PutObject",
                    ]
                    Resource = "arn:aws:s3:::${S3_BUCKET_NAME}/*"
                },
            ]
        })
    }
    ```

1. Create the trust policy data source:

    ```hcl
    data "aws_iam_policy_document" "voxel51_assume_role_policy" {
        statement {
            effect = "Allow"

            principals {
                type        = "Federated"
                identifiers = ["arn:aws:iam::${AWS_ACCOUNT_ID}:oidc-provider/${EKS_OIDC_PROVIDER}"]
            }

            actions = ["sts:AssumeRoleWithWebIdentity"]

            condition {
                test     = "StringEquals"
                variable = "${EKS_OIDC_PROVIDER}:sub"
                values   = [
                    "system:serviceaccount:${FIFTYONE_NAMESPACE}:${FIFTYONE_SERVICEACCOUNT_NAME}",
                    "system:serviceaccount:${FIFTYONE_NAMESPACE}:${FIFTYONE_SERVICEACCOUNT_NAME_TEAMS_API}",
                ]
            }

            condition {
                test     = "StringEquals"
                variable = "${EKS_OIDC_PROVIDER}:aud"
                values   = ["sts.amazonaws.com"]
            }
        }
    }
    ```

1. Create the IAM Role for FiftyOne Enterprise:

    ```hcl
    resource "aws_iam_role" "voxel51_custom_role" {
        name               = "Voxel51FiftyOneEnterpriseCustomRole"
        description        = "Voxel51 FiftyOne Enterpise Custom Role"
        assume_role_policy = data.aws_iam_policy_document.voxel51_assume_role_policy.json
    }
    ```

1. Attach the custom policy to the IAM role:

    ```hcl
    resource "aws_iam_role_policy_attachment" "voxel51_custom_policy_attachment" {
        role       = aws_iam_role.voxel51_custom_role.name
        policy_arn = aws_iam_policy.voxel51_custom_policy.arn
    }
    ```

1. Add the Kubernetes ServiceAccount annotations via your `values.yaml` file
   so that EKS sees the link between the service accounts:

    ```yaml
    apiSettings:
        rbac:
            serviceAccount:
                annotations:
                    eks.amazonaws.com/role-arn: IAM_ROLE_ARN
    serviceAccount:
        annotations:
            eks.amazonaws.com/role-arn: IAM_ROLE_ARN
    ```

## References

- [How To: GKE Workload Identity Federation](https://cloud.google.com/kubernetes-engine/docs/how-to/workload-identity)
- [IAM Roles For Service Accounts](https://docs.aws.amazon.com/eks/latest/userguide/iam-roles-for-service-accounts.html)
