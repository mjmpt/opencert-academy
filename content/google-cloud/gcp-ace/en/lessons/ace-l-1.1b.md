---
id: ace-l-1.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.1]
lang: en
title: "Enabling APIs, quotas, the gcloud CLI and first access"
summary: "Prepare a new project for work: enable APIs, check quotas, use gcloud configurations and grant the first roles to groups."
origin: ai-draft
sources:
  - url: https://cloud.google.com/service-usage/docs/enable-disable
    title: "Enabling and disabling services (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud services enable"]
  - url: https://cloud.google.com/docs/quotas/overview
    title: "Cloud Quotas overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["quota"]
  - url: https://cloud.google.com/sdk/gcloud/reference/config/configurations/create
    title: "gcloud config configurations create (Google Cloud)"
    checked: 2026-11-23
    expect: ["configurations"]
  - url: https://cloud.google.com/shell/docs
    title: "Cloud Shell documentation (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud shell"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The new `ecom-web-dev-4822` project exists. A developer tries to create a GKE cluster and gets an error saying the Kubernetes Engine API has not been used in the project. Later the same developer reaches a quota error when creating a second large VM in `europe-west4`. Finally, three contractors need read access for two weeks. You have to explain each problem, fix it and set a working pattern for the team.

## What you need to know

### APIs are enabled per project

Almost every Google Cloud product is exposed as an API such as `compute.googleapis.com` or `container.googleapis.com`. A project must have the API **enabled** before you can use it. Enabling an API does not cost anything by itself, but it is required before resources can be created and billed. IAM permissions alone do not help: a person with the Owner role still gets a `SERVICE_DISABLED` error until the API is on.

```bash
gcloud services list --available --filter="name:compute"
gcloud services enable compute.googleapis.com container.googleapis.com
gcloud services list --enabled
```

Enabling needs the `serviceusage.services.enable` permission, which the Service Usage Admin role contains. In locked-down environments, a platform team enables APIs for you through Terraform, with `google_project_service`. Disabling an API that other services depend on fails unless you pass `--force`, and it can delete resources, so read the warning.

### Quotas and limits

Quotas cap how much of a resource a project can use, to protect you from runaway use and Google from capacity surprises. There are rate quotas (requests per minute) and allocation quotas (for example CPUs in a region). A quota is per project and often per region. Quota increases are requested through the **Quotas and system limits** page in the console or the Cloud Quotas API, and a quota **adjuster** can raise some limits automatically as usage grows. A quota is different from a **system limit**, which is a hard technical boundary that cannot be raised.

When an operation fails with `QUOTA_EXCEEDED` or "Quota 'CPUS' exceeded", the correct move is to check which quota in which region, then either request an increase or place the workload in another region. Deleting unused resources also frees quota.

### The gcloud CLI and Cloud Shell

`gcloud` is the command-line tool for most services. It stores settings in **configurations**: named sets of properties such as account, project, default region and zone. If you work with several projects, create one configuration per project so that you do not run a command against the wrong one.

```bash
gcloud config configurations create dev-4822
gcloud config set account dev.lead@retail.example
gcloud config set project ecom-web-dev-4822
gcloud config set compute/region europe-west4
gcloud config set compute/zone europe-west4-a
gcloud config configurations list
gcloud config configurations activate dev-4822
```

**Cloud Shell** is a browser-based shell with gcloud, Terraform and other tools already installed and authenticated as you. It comes with a persistent home directory, so scripts you keep there survive between sessions. It is good for quick work from any machine. For automation use a service account and the CLI installed in your CI system.

### First access

Grant predefined roles to **groups** at the **folder** or **project** where the work happens. A contractor group might hold `roles/viewer` on the dev project. Time-limited access uses an IAM **condition** with an expiry time (lesson 4.1b), so access ends without anyone remembering to remove it.

## How it works in practice

This is the setup routine for a new project, run once by the platform engineer.

```bash
# 1. Target the project
gcloud config set project ecom-web-dev-4822

# 2. Enable the APIs the team needs
gcloud services enable \
  compute.googleapis.com \
  container.googleapis.com \
  run.googleapis.com \
  logging.googleapis.com \
  monitoring.googleapis.com

# 3. Give the developer group edit access to compute only, and the contractors read access
gcloud projects add-iam-policy-binding ecom-web-dev-4822 \
  --member="group:developers@retail.example" --role="roles/compute.admin"
gcloud projects add-iam-policy-binding ecom-web-dev-4822 \
  --member="group:contractors@retail.example" --role="roles/viewer" \
  --condition='expression=request.time < timestamp("2026-12-15T00:00:00Z"),title=contractor-2-weeks'

# 4. Inspect what is in place
gcloud projects get-iam-policy ecom-web-dev-4822 --format="table(bindings.role,bindings.members)"
```

The quota problem is handled separately. List the regional quota with `gcloud compute regions describe europe-west4` and read the `quotas` field, find `CPUS` at its limit, then either request an increase in the console or move the VM to `europe-west1`. Moving is faster when the request is urgent and latency allows it.

The same API setup in Terraform keeps it reproducible:

```hcl
resource "google_project_service" "apis" {
  for_each = toset(["compute.googleapis.com", "container.googleapis.com", "run.googleapis.com"])
  project  = "ecom-web-dev-4822"
  service  = each.key
  disable_on_destroy = false
}
```

### Quick comparison

| Problem message | Cause | Fix |
|---|---|---|
| API has not been used in project | API not enabled | `gcloud services enable` |
| Permission denied on resource | Missing IAM role | Grant a role to a group |
| Constraint violated | Organization policy | Change policy or design |
| Quota exceeded | Project or region limit | Request increase or change region |

### A short troubleshooting routine

When a deployment fails in a new project, work through the same order each time. First read the exact error and note whether it names an API, a permission, a constraint or a quota. Second, check `gcloud config list` to confirm that you are in the intended account and project, because the most common cause of a "missing" resource is a command run in the wrong project. Third, run `gcloud services list --enabled` and compare it with the products you need. Fourth, test your identity with `gcloud auth list` and the console's Policy Troubleshooter, which tells you why a principal does or does not hold a permission on a resource. Only after these steps should you ask for a role or a quota increase. This routine saves time because each step rules out a whole class of causes, and it produces the evidence that an administrator needs before approving a change.

## Common pitfalls

- **Treating "permission denied" and "API not enabled" as the same thing.** They look similar in a hurry. Read the error code first.
- **Using the wrong configuration.** Running `gcloud` against a production project because the default config was never switched is a classic outage. Name configurations after projects and check with `gcloud config list`.
- **Raising a quota without checking the budget.** A bigger quota allows more spend. Pair requests with a budget alert (lesson 1.2).
- **Enabling every API.** Each enabled API widens the attack surface and the audit scope. Enable what you use and use `disable_on_destroy` carefully in Terraform.
- **Sharing a downloaded user credential on a build server.** Use a service account attached to the workload instead (lesson 4.2).
- **Granting Owner to get unblocked.** Owner and Editor are broad basic roles. Use a predefined role scoped to the job.

## Exam focus

- Identify an error that is caused by a disabled API rather than by IAM.
- Know how to enable APIs from the CLI and where to see the enabled list.
- Decide between requesting a quota increase and changing region.
- Use gcloud configurations to manage several projects safely.
- Choose group-based, time-limited grants for short-term access.

## Summary

- APIs are enabled per project and are needed before resources are created.
- Quotas are per project and often per region, and can be raised on request, unlike system limits.
- gcloud configurations hold account, project and default location, so use one per environment.
- Cloud Shell is a pre-authenticated shell for quick administration.
- Grant roles to groups, and give temporary access a condition with an expiry.
- Treat setup as code with Terraform so each project is built the same way.
