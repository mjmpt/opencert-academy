---
id: ace-l-4.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-4.2]
lang: en
title: "Service accounts: types, roles and attaching them to workloads"
summary: "Create and use service accounts correctly: user-managed and default accounts, attaching to VMs, Cloud Run and GKE, and granting least-privilege roles."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/service-account-overview
    title: "Service accounts overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["service account"]
  - url: https://cloud.google.com/iam/docs/best-practices-for-managing-service-account-keys
    title: "Best practices for managing service account keys (Google Cloud)"
    checked: 2026-11-23
    expect: ["key"]
  - url: https://cloud.google.com/iam/docs/roles-overview
    title: "Roles and permissions (Google Cloud)"
    checked: 2026-11-23
    expect: ["basic", "predefined"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
A nightly job on a VM exports data to Cloud Storage, and it works because the VM uses the default Compute Engine service account, which holds the Editor role on the project. A scan flagged the account as over-privileged, and a developer's laptop contains a downloaded JSON key for it. You replace the setup with a dedicated service account, minimal roles and no keys.
:::

## Service account types and workload attachment

### What a service account is

A **service account** is an identity for an application or workload, not a person. It has an email such as `export-job@PROJECT_ID.iam.gserviceaccount.com`. Two things matter: the service account is a **principal** (you grant it roles on resources), and it is a **resource** (you grant people roles on it, such as permission to run workloads as it or to impersonate it).

Types:

| Type | Description |
|---|---|
| User-managed | Created by you. Best practice for workloads |
| Default | Created automatically for some services (Compute Engine, App Engine). Often has Editor by default, depending on the organization policy settings |
| Google-managed (service agents) | Used by Google services to act on your behalf, with names like `service-PROJECT_NUMBER@ etc.`. Managed by Google |

### Attaching a service account

Workloads on Google Cloud get credentials by **attachment**: a VM, Cloud Run service, Cloud Run function, GKE node pool or Pod (with Workload Identity Federation for GKE) runs as a service account, and client libraries fetch short-lived tokens from the **metadata server** with no key file. To attach a service account to a resource, the person creating it needs the **Service Account User** role (`roles/iam.serviceAccountUser`) on that service account. This "act as" permission stops people from using powerful service accounts that they should not.

### Keys

A **service account key** is a downloadable credential that works anywhere and does not expire by default. Keys leak into repositories and laptops, and are a leading cause of cloud breaches. Prefer attachment, **impersonation** or **Workload Identity Federation** (lesson 4.2b). The organization policy `iam.disableServiceAccountKeyCreation` blocks creation of keys, and `iam.serviceAccountKeyExpiryHours` can limit their lifetime. If a key is unavoidable, rotate it, store it in Secret Manager and monitor its use.

### Granting roles

Roles are granted to a service account as for any principal, on the narrowest resource. For the export job: `roles/storage.objectCreator` on one bucket. Granting roles **on** the service account to others controls who may use it:

| Role on the service account | Allows |
|---|---|
| `roles/iam.serviceAccountUser` | Attach the account to resources and run as it |
| `roles/iam.serviceAccountTokenCreator` | Create tokens, impersonate it |
| `roles/iam.serviceAccountAdmin` | Manage the service account itself |
| `roles/iam.serviceAccountKeyAdmin` | Manage keys |

Disable instead of delete when unsure: a disabled account stops working, and can be re-enabled, while a deleted account can only be undeleted for a short period.

### Naming and ownership

Give each service account a clear name and description that say which workload uses it and who owns it, for example "orders-api runtime, owner: payments team". Use one service account per workload rather than sharing one across many services, so permissions stay narrow and audit logs show which workload acted. Disable service accounts that are no longer used before deleting them, which lets you check for breakage first.

## Bind dedicated identities to compute

Create a dedicated account for the export job and give it one narrow role:

```bash
gcloud iam service-accounts create export-job \
  --display-name="Nightly export job" --project=ecom-data-dev-4823

gcloud storage buckets add-iam-policy-binding gs://retail-exports-dev \
  --member="serviceAccount:export-job@ecom-data-dev-4823.iam.gserviceaccount.com" \
  --role="roles/storage.objectCreator"
```

Let the engineer who creates VMs attach this account, and nothing more:

```bash
gcloud iam service-accounts add-iam-policy-binding \
  export-job@ecom-data-dev-4823.iam.gserviceaccount.com \
  --member="group:data-engineers@retail.example" --role="roles/iam.serviceAccountUser"
```

Attach it to the VM. Replace the default account and the broad scope:

```bash
gcloud compute instances set-service-account export-vm --zone=europe-west4-a \
  --service-account=export-job@ecom-data-dev-4823.iam.gserviceaccount.com \
  --scopes=cloud-platform
```

The VM must be stopped before you change its service account. Find and remove excessive grants from the default account, then list keys for a service account and delete unneeded ones:

```bash
gcloud projects get-iam-policy ecom-data-dev-4823 \
  --flatten="bindings[].members" --filter="bindings.members:*compute@developer.gserviceaccount.com" \
  --format="table(bindings.role)"
gcloud iam service-accounts keys list --iam-account=export-job@ecom-data-dev-4823.iam.gserviceaccount.com
gcloud iam service-accounts keys delete KEY_ID --iam-account=export-job@ecom-data-dev-4823.iam.gserviceaccount.com
```

Block key creation across the organization, with an exception for a named project if truly required:

```bash
gcloud resource-manager org-policies enable-enforce iam.disableServiceAccountKeyCreation --organization=ORG_ID
```

The Terraform way:

```hcl
resource "google_service_account" "export" {
  account_id   = "export-job"
  display_name = "Nightly export job"
}

resource "google_storage_bucket_iam_member" "export_writer" {
  bucket = "retail-exports-dev"
  role   = "roles/storage.objectCreator"
  member = "serviceAccount:${google_service_account.export.email}"
}
```

Use the IAM Recommender for service accounts to find unused ones. The `iam.googleapis.com/serviceAccount/authn_events_count` metric and Activity Analyzer show when an account last authenticated, which supports disabling stale ones.

### Choosing how a workload gets credentials

| Workload location | Preferred method |
|---|---|
| VM, Cloud Run, functions, GKE node | Attached user-managed service account |
| GKE Pod | Workload Identity Federation for GKE |
| CI system outside Google Cloud | Workload Identity Federation |
| Developer testing | Impersonation, or user credentials |
| Anything else with no alternative | Key in Secret Manager, short life, monitored |

Keep this ownership information in the service account's description and in the team's inventory, and review it whenever a team or workload changes.

Owners should confirm this once a year.

## Operational gotchas to watch for

- **Keeping the default Compute Engine service account with Editor.** Replace it with a dedicated one.
- **Using one service account for many workloads.** A compromise then reaches everything. Use one per workload.
- **Giving `serviceAccountUser` at the project level.** Anyone then runs as any account in the project. Grant it on specific accounts.
- **Committing a key file to a repository.** Rotate immediately, remove from history and move to keyless auth.
- **Deleting a service account still in use.** Workloads fail. Disable first and watch.
- **Treating service agents as yours to edit.** Google manages them, and removing their roles breaks services.

:::warning Never rely on the default Compute Engine service account in production
Default Compute Engine and App Engine service accounts historically received the overly broad **Editor (`roles/editor`)** role automatically (unless disabled via organization policy). Always create a **dedicated, user-managed service account** per workload with only the exact predefined roles that application requires.
:::

:::predict A web VM needs to read files from a single Cloud Storage bucket (`gs://app-static-eu`) and write logs. What is the cleanest identity setup?
Create a dedicated service account (e.g., `web-reader@PROJECT.iam.gserviceaccount.com`), attach it to the VM, and grant `roles/storage.objectViewer` **on that bucket only** plus `roles/logging.logWriter` on the project.
:::

Remember to grant `roles/iam.serviceAccountUser` **on the target service account** (not project-wide) when allowing a developer or CI pipeline to attach that service account to a VM or Cloud Run service.

Review **IAM Recommender** insights monthly for service accounts running across Compute Engine, GKE, and Cloud Run so unused permissions are stripped cleanly without disrupting active production traffic. Keep a short inventory mapping every workload service account email to its owning application team, attached compute resources, and granted predefined roles so rotations and audits run fast.

Verify workload identity bindings and IAM conditions regularly so retired services cannot leave dangling service account impersonation paths active across shared projects. Enforce unique workload-specific accounts even in staging environments so permission bugs surface well before production rollouts.

Verify service account display names and descriptions clearly identify each owning team and workload so security responders can act quickly during incident triage.

:::exam-lens What the exam tests
- Create a service account and grant narrowly scoped roles.
- Attach service accounts to VMs, Cloud Run and GKE, and know the roles required to attach.
- Explain why keys are risky and what replaces them.
- Differentiate default, user-managed and service agent accounts.
- Use organization policy to block key creation.
:::
