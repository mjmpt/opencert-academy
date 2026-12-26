---
id: pcse-l-1.2
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-1.2]
lang: en
title: "Managing service accounts"
summary: "Secure default and user-managed service accounts, eliminate static service account keys, issue short-lived credentials, configure Workload Identity Federation, and enforce service account impersonation."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/service-account-overview
    title: "Service accounts overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["service account", "default service accounts"]
  - url: https://cloud.google.com/iam/docs/best-practices-for-managing-service-account-keys
    title: "Best practices for managing service account keys (Google Cloud)"
    checked: 2026-12-08
    expect: ["service account keys"]
  - url: https://cloud.google.com/iam/docs/create-short-lived-credentials-direct
    title: "Create short-lived credentials for a service account (Google Cloud)"
    checked: 2026-12-08
    expect: ["short-lived credentials"]
  - url: https://cloud.google.com/iam/docs/workload-identity-federation
    title: "Workload Identity Federation (Google Cloud)"
    checked: 2026-12-08
    expect: ["workload identity federation"]
  - url: https://cloud.google.com/iam/docs/service-account-impersonation
    title: "Service account impersonation (Google Cloud)"
    checked: 2026-12-08
    expect: ["impersonation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A security audit of a production payments project uncovers four serious risks. First, all Compute Engine VMs run using the Compute Engine default service account, which still holds the legacy Editor role (`roles/editor`) across the entire project. Second, a CI/CD pipeline in GitHub Actions authenticates using a downloaded JSON service account key created three years ago and stored as a repository secret. Third, five developers have downloaded separate JSON keys to their laptops so they can test BigQuery queries locally. Fourth, a workload in AWS needs to write reports to a Cloud Storage bucket, and the team planned to export another static key. You need to remediate every finding without breaking deployments.
:::

## What you need to know

### Service account types and protecting default service accounts

A **service account** is a non-human Google Cloud identity used by applications, VMs, containers, and automated pipelines to authenticate to Google Cloud APIs. Every service account acts as both an **identity** (you grant it IAM roles on resources) and a **resource** (you grant principals IAM roles on the service account itself, such as `roles/iam.serviceAccountUser` or `roles/iam.serviceAccountTokenCreator`).

Google Cloud creates three broad categories of service accounts:

- **User-managed service accounts**: Created by you for specific workloads (`payments-api@proj.iam.gserviceaccount.com`). Follow the one-workload-one-service-account principle so compromising one application does not expose another.
- **Default service accounts**: Automatically created when you enable services like Compute Engine (`PROJECT_NUMBER-compute@developer.gserviceaccount.com`) or App Engine (`PROJECT_ID@appspot.gserviceaccount.com`). Historically, Compute Engine and App Engine default service accounts received the overly broad **Editor** role (`roles/editor`). On modern organizations, enforce the organization policy `iam.automaticIamGrantsForDefaultServiceAccounts` to stop automatic Editor grants, remove Editor from existing default accounts, and replace them with dedicated, least-privilege user-managed service accounts.
- **Google-managed service agents**: Automatically created and managed by Google Cloud services (`service-PROJECT_NUMBER@compute-system.iam.gserviceaccount.com`) so services can act on your resources. Do not delete service agents or alter their bindings unless explicitly instructed by documentation.

### Identifying scenarios requiring service accounts

Use a service account whenever a non-human workload needs to authenticate to Google Cloud:

- **Attached identities on Google Cloud compute**: Attach a dedicated user-managed service account directly to Compute Engine VMs, Cloud Run services, Cloud Run functions, or GKE pods (via Workload Identity Federation for GKE). The workload obtains short-lived tokens automatically from the instance metadata server with zero static keys.
- **Cross-cloud or external workloads**: Use **Workload Identity Federation** instead of exporting keys.
- **Privilege escalation or separation of duties**: Use **service account impersonation** when a human or pipeline needs temporary permission to act as a service account.
- **When NOT to use a service account**: Never create a shared service account for human engineers to share credentials, and never store a service account key on a developer workstation when `gcloud` user credentials or impersonation work instead.

### Creating, disabling, and authorizing service accounts

Manage service account lifecycles carefully:

- **Disabling before deleting**: Before deleting an old service account, **disable** it (`gcloud iam service-accounts disable`) and monitor logs for failures. Disabling is immediately reversible, whereas deleting a service account breaks workloads and creates ambiguity if another account with the same email is recreated within 30 days.
- **Authorizing attachment**: To attach a service account to a VM or deploy a Cloud Run service running as that service account, the deploying principal needs `roles/iam.serviceAccountUser` (`iam.serviceAccounts.actAs`) on that service account. Grant `serviceAccountUser` at the service account resource level, not project-wide, so a developer cannot attach a higher-privileged service account to a VM and read its metadata token.

### Securing, auditing, and mitigating service account keys

User-managed **service account keys** (JSON private keys) are long-lived bearer credentials. If leaked in source code, container images, or laptops, anyone holding the JSON file can authenticate as the service account until the key is deleted or disabled.

Google Cloud documents strict mitigations:

- **Block key creation and upload**: Enforce organization policy constraints `iam.disableServiceAccountKeyCreation` and `iam.disableServiceAccountKeyUpload` across folders and organizations.
- **Audit existing keys**: List keys with `gcloud iam service-accounts keys list` and inspect `Service Account Key Usage` metrics in Cloud Monitoring or Policy Intelligence (`Service Account Insights`) to find unused keys and active key usage.
- **Rotate and eliminate**: Migrate workloads to attached service accounts, Workload Identity Federation, or impersonation, then disable and delete all user-managed keys. Note that Google-managed keys for service accounts exist internally and rotate automatically; you never download or manage them.

### Short-lived credentials and service account impersonation

**Short-lived credentials** replace long-lived JSON keys with tokens that expire quickly (1 hour by default, configurable up to 12 hours when allowed by org policy). The IAM Service Account Credentials API (`iamcredentials.googleapis.com`) issues four types of short-lived credentials:

- **OAuth 2.0 access tokens** (`generateAccessToken`): Standard bearer tokens for Google Cloud APIs (default lifetime 3,600 seconds).
- **OpenID Connect (OIDC) ID tokens** (`generateIdToken`): Signed JWTs for calling Cloud Run, Cloud Functions, or IAP-protected endpoints.
- **Signed blobs and JWTs** (`signBlob`, `signJwt`): For signing Cloud Storage signed URLs or domain-wide delegation assertions without downloading a private key.

**Service account impersonation** lets an authenticated caller (a human developer or another service account) obtain short-lived credentials for a target service account. The caller needs `roles/iam.serviceAccountTokenCreator` on the target service account (never on the whole project). Because every token request is logged in Cloud Audit Logs with both the caller's identity and the target service account, you keep full individual accountability without distributing keys.

### Workload Identity Federation

**Workload Identity Federation** allows workloads running outside Google Cloud (on AWS, Microsoft Azure, GitHub Actions, GitLab, Kubernetes clusters, or on-premises OIDC/SAML/SPIFFE systems) to exchange their native identity token with Google's **Security Token Service (STS)** for a short-lived Google OAuth 2.0 access token.

Two configuration patterns exist:

- **Direct resource access (recommended where supported)**: Grant IAM roles directly to the federated `principalSet://` or `principal://` identifier on Google Cloud resources. No service account is needed at all.
- **Service account impersonation**: Grant `roles/iam.workloadIdentityUser` on a Google Cloud service account to the workload identity pool principal, allowing the external workload to exchange its STS token for an impersonated service account access token. Use this when a downstream service does not yet support direct federated principals (such as signed URLs via `signBlob`).

For GKE workloads inside Google Cloud, **Workload Identity Federation for GKE** binds a Kubernetes ServiceAccount directly to an IAM service account (or federated principal) so pods never share the underlying Compute Engine node's service account.

### Comparing service account authentication options

| Mechanism | Where workload runs | Static key needed | Typical token lifetime | Primary IAM permission |
|---|---|---|---|---|
| Attached service account | Compute Engine, Cloud Run, App Engine | No (metadata server) | Short-lived auto-rotated | `roles/iam.serviceAccountUser` on deploy |
| Workload Identity Federation for GKE | GKE pods | No (GKE metadata server) | Short-lived auto-rotated | `roles/iam.workloadIdentityUser` |
| Workload Identity Federation (external) | AWS, Azure, GitHub Actions, OIDC/SAML | No (STS token exchange) | Short-lived (1 hour default) | Direct role or `workloadIdentityUser` |
| Service account impersonation | Developer workstation or service | No (calls `iamcredentials`) | 1 hour default (max 12h) | `roles/iam.serviceAccountTokenCreator` |
| User-managed JSON key | Legacy external system only | Yes (high leak risk) | Long-lived until deleted | `roles/iam.serviceAccountKeyAdmin` |

## How it works in practice

Remediate all four findings from the audit in order.

First, create a dedicated user-managed service account for the payments VMs, grant it least privilege instead of Editor, and disable the legacy default service account after migrating VMs:

```bash
# Create a dedicated service account for the payments API VMs
gcloud iam service-accounts create payments-vm-sa \
  --display-name="Payments API VM Service Account" \
  --project=prod-payments-01

# Grant only the required Cloud SQL Client and Storage Object Viewer roles
gcloud projects add-iam-policy-binding prod-payments-01 \
  --member="serviceAccount:payments-vm-sa@prod-payments-01.iam.gserviceaccount.com" \
  --role="roles/cloudsql.client"

# Disable the legacy Compute Engine default service account after migration
gcloud iam service-accounts disable \
  123456789012-compute@developer.gserviceaccount.com \
  --project=prod-payments-01
```

Second, replace the GitHub Actions and AWS static keys with **Workload Identity Federation**. Create a workload identity pool and an OIDC provider restricted to your GitHub organization repository:

```bash
# Create a workload identity pool for external CI/CD and cloud workloads
gcloud iam workload-identity-pools create ci-external-pool \
  --location="global" \
  --display-name="External CI and Cloud Pool" \
  --project=prod-payments-01

# Register GitHub Actions OIDC as a provider restricted to one org
gcloud iam workload-identity-pools providers create-oidc github-provider \
  --workload-identity-pool="ci-external-pool" \
  --location="global" \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository" \
  --attribute-condition="assertion.repository_owner == 'my-bank-org'" \
  --project=prod-payments-01

# Register AWS as a provider using the AWS account ID
gcloud iam workload-identity-pools providers create-aws aws-reports-provider \
  --workload-identity-pool="ci-external-pool" \
  --location="global" \
  --account-id="111122223333" \
  --project=prod-payments-01
```

Grant the AWS reporting role direct access to the Cloud Storage bucket using `principalSet://` or bind it via `roles/iam.workloadIdentityUser`.

Third, eliminate the five developer JSON keys. Grant the developers group `roles/iam.serviceAccountTokenCreator` only on a non-production BigQuery test service account, and instruct engineers to use `gcloud` impersonation:

```bash
# Grant impersonation only on the specific service account resource
gcloud iam service-accounts add-iam-policy-binding \
  bq-tester@nonprod-payments-01.iam.gserviceaccount.com \
  --member="group:payments-devs@bank.example" \
  --role="roles/iam.serviceAccountTokenCreator" \
  --project=nonprod-payments-01

# Developer uses short-lived impersonated credentials locally
gcloud bq query --use_legacy_sql=false \
  --impersonate-service-account=bq-tester@nonprod-payments-01.iam.gserviceaccount.com \
  'SELECT count(*) FROM dataset.orders'
```

Fourth, delete the existing JSON keys (`gcloud iam service-accounts keys delete`) and enforce the organization policy `constraints/iam.disableServiceAccountKeyCreation` so no new static keys can be created.

:::predict The payments change ticket says the VM migration is complete, but Cloud Audit Logs still show the old default service account calling the Storage API every 20 minutes. The team asks to delete that account today. What is the safe next action?
Keep the account available and disable it only after identifying the remaining caller and moving that workload to its dedicated identity. The recurring API activity is direct evidence that a dependency remains, even if the primary VM migration passed. Check the principal, resource, and caller context in the logs, validate the replacement permissions, then observe the disabled state before deletion.
:::

### Branch lab: replace credentials in stages

Use the change evidence to decide how to remove long-lived credentials without interrupting the reporting service. The first decision concerns a default identity with observed activity. The second concerns an external CI workload whose repository key has no current business justification. Each branch should follow evidence and preserve a rollback point.

```oca-lab
{
  "id": "pcse-1-2-credential-transition-branch",
  "type": "branch",
  "title": "Resolve two service identity findings",
  "prompt": "Choose a safe action at each stage using the recorded service account evidence.",
  "start": "vm-identity",
  "nodes": {
    "vm-identity": {
      "prompt": "The VM migration ticket is closed, but logs show the default service account still reads an object every 20 minutes. What should the operator do?",
      "choices": [
        {
          "label": "Trace the caller in audit records, grant the replacement identity only the required bucket access, then test and observe before retiring the default identity.",
          "verdict": "best",
          "next": "ci-key",
          "outcome": "The dependency is migrated with evidence and a reversible checkpoint.",
          "explain": "The activity timestamp, principal, and resource provide a concrete lead. Least-privilege replacement access and an observation period show whether the workload has moved before deletion."
        },
        {
          "label": "Delete the default service account now because the migration ticket is closed.",
          "verdict": "avoid",
          "outcome": "A live dependency may fail without a clear recovery path.",
          "explain": "The recurring Storage API calls contradict the claim that migration is complete. Identify the caller and move it to a dedicated identity before disabling or deleting the old account."
        }
      ]
    },
    "ci-key": {
      "prompt": "The GitHub repository contains a three-year-old service account key. The workflow can request an OIDC identity token, and the repository owner claim is available. What is the appropriate remediation?",
      "choices": [
        {
          "label": "Rotate the JSON key and save the replacement as another repository secret for the same workflow.",
          "verdict": "avoid",
          "outcome": "The long-lived credential exposure pattern remains in place.",
          "explain": "Rotation changes the credential value but leaves a downloadable key stored by the workflow. Since OIDC is available, federation removes the static key dependency and allows a repository condition to limit trust."
        },
        {
          "label": "Create a Workload Identity Federation provider with a condition for the approved repository owner, grant narrowly scoped access, test the workflow, then revoke the old key.",
          "verdict": "best",
          "outcome": "The workflow exchanges its short-lived external identity after its source is constrained.",
          "explain": "The available OIDC claim supports restricting which repository can federate. Validate the mapping and resource permissions in a controlled run, then revoke the exposed long-lived credential so the workflow no longer depends on it."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Granting `serviceAccountUser` or `serviceAccountTokenCreator` at the project level.** A user with project-level `serviceAccountUser` can attach any privileged service account in that project to a Compute Engine VM and extract its tokens. Always bind these roles on the individual service account resource.
- **Leaving default service accounts with the Editor role.** New projects inherit default Editor grants unless `iam.automaticIamGrantsForDefaultServiceAccounts` is enforced. Remove Editor and use dedicated service accounts.
- **Omitting `attribute-condition` on Workload Identity Federation OIDC providers.** Without an attribute condition (such as checking `assertion.repository_owner` for GitHub Actions), any user on the public OIDC issuer could attempt to authenticate against your pool.
- **Deleting a service account immediately instead of disabling it first.** Deleting breaks production immediately if an undocumented script still uses it. Disable first, verify logs are quiet, then delete.
- **Sharing one service account across multiple applications.** If one microservice is compromised, attackers gain every permission assigned to the shared identity. Create one service account per workload.
:::

:::exam-lens Exam focus
- Know how to **secure default service accounts** using `iam.automaticIamGrantsForDefaultServiceAccounts` and dedicated user-managed accounts.
- Replace long-lived **service account keys** with **attached identities**, **short-lived credentials** (`iamcredentials` API), **service account impersonation**, or **Workload Identity Federation**.
- Understand when to use `roles/iam.serviceAccountUser` (attaching to Compute Engine/Cloud Run) versus `roles/iam.serviceAccountTokenCreator` (impersonation and signing) versus `roles/iam.workloadIdentityUser` (federation).
- Know how to restrict Workload Identity Federation providers with `--attribute-condition` to prevent unauthorized external tenants from federating.
:::

## Summary

- Service accounts are both identities for workloads and IAM resources whose access must be tightly scoped.
- Enforce org policies to prevent automatic Editor grants on default service accounts and to disable service account key creation and upload.
- Use short-lived credentials and service account impersonation via `iamcredentials.googleapis.com` instead of downloading JSON keys to developer workstations.
- Use Workload Identity Federation for external workloads (AWS, Azure, GitHub Actions, on-premises) and for GKE pods, always pairing public OIDC issuers with strict attribute conditions.
- Disable unused service accounts before deleting them so changes remain reversible during verification.
