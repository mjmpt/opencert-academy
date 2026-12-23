---
id: ace-l-4.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-4.1]
lang: en
title: "IAM fundamentals: principals, roles, policies and least privilege"
summary: "Grant access with allow policies: principals, basic, predefined and custom roles, inheritance, and the commands to read and change policies."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["policy", "principal"]
  - url: https://cloud.google.com/iam/docs/roles-overview
    title: "Roles and permissions (Google Cloud)"
    checked: 2026-11-23
    expect: ["basic", "predefined", "custom"]
  - url: https://cloud.google.com/iam/docs/granting-changing-revoking-access
    title: "Grant, change and revoke access (Google Cloud)"
    checked: 2026-11-23
    expect: ["policy"]
  - url: https://cloud.google.com/iam/docs/recommender-overview
    title: "IAM Recommender overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["recommender"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
A new data analyst needs to run queries in one project and read files from one bucket. The first request from their manager is "just make them Editor". An audit last quarter found six people with Owner on production and a contractor who still had access eight months after leaving. You grant exactly what the analyst needs and set a pattern that avoids the audit findings.
:::

## Principals, IAM roles and policy inheritance

### The IAM model

Identity and Access Management answers one question: **who** can do **what** on **which resource**. An **allow policy** is attached to a resource (organization, folder, project or a service-specific resource such as a bucket) and holds **bindings**. A binding pairs a **role** with a list of **principals**. A **role** is a collection of **permissions**, and a permission such as `storage.objects.get` is what the API checks.

Principals include:

| Principal | Notes |
|---|---|
| Google Account (user) | A person's Google identity |
| Google Group | Preferred for human access |
| Service account | An identity for workloads (lesson 4.2) |
| Cloud Identity or Workspace domain | Everyone in the domain |
| Workforce and workload identity pool identities | External identities via federation |
| `allUsers`, `allAuthenticatedUsers` | Anyone, or anyone with a Google account. Rarely appropriate |

### Role types

| Type | Description | Guidance |
|---|---|---|
| **Basic** (Owner, Editor, Viewer) | Very broad roles that span most services | Avoid in production |
| **Predefined** | Fine-grained roles maintained by Google for a service, for example `roles/storage.objectViewer` | Default choice |
| **Custom** | Roles you define from a chosen set of permissions, at the project or organization level | When no predefined role fits, accepting the maintenance |

Predefined roles are updated by Google as services evolve. Custom roles are not, so a new permission needed for a feature must be added by you. Custom roles have a launch stage and a limit on the number of permissions.

### Inheritance

Policies **inherit downward**: a role granted at an organization applies to every folder, project and resource below. The effective access is the union of the policies from the resource up to the organization. The way to give less is to grant at a lower level, not to try to subtract at a lower level. Use **IAM deny policies** (lesson 4.1b) to block permissions explicitly.

### Least privilege tools

**IAM Recommender** suggests removing roles that a principal has not used in the last 90 days, and shows replacement roles that cover observed use. **Policy Troubleshooter** explains why a principal can or cannot perform an action. **Policy Analyzer** answers "who can access this resource" and "what can this user access". Audit Admin Activity logs record each policy change.

### Where roles can be granted

IAM allow policies can be attached at the organization, folder, project and many individual resource levels, such as a Cloud Storage bucket or a Pub/Sub topic. Policies are inherited downward: a role granted on a folder applies to every project in it. Grant at the lowest level that meets the need, and prefer groups over individual users so that joiners and leavers are handled in one place.

## Grant least privilege across the hierarchy

Give the analyst only BigQuery query rights in one project and read access to one bucket. Use a group, so the next analyst joins the group instead of changing policy:

```bash
gcloud projects add-iam-policy-binding ecom-data-dev-4823 \
  --member="group:data-analysts@retail.example" --role="roles/bigquery.jobUser"

gcloud projects add-iam-policy-binding ecom-data-dev-4823 \
  --member="group:data-analysts@retail.example" --role="roles/bigquery.dataViewer"

gcloud storage buckets add-iam-policy-binding gs://retail-exports-dev \
  --member="group:data-analysts@retail.example" --role="roles/storage.objectViewer"
```

`roles/bigquery.jobUser` lets the group run query jobs, and `roles/bigquery.dataViewer` lets it read table data. Neither lets it change datasets. Check what was set:

```bash
gcloud projects get-iam-policy ecom-data-dev-4823 \
  --flatten="bindings[].members" \
  --filter="bindings.members:group:data-analysts@retail.example" \
  --format="table(bindings.role)"
```

Find out why a user is denied. The Policy Troubleshooter is in the console, and the CLI offers the same check:

```bash
gcloud policy-troubleshoot iam //cloudresourcemanager.googleapis.com/projects/ecom-data-dev-4823 \
  --principal-email=ana@retail.example --permission=bigquery.jobs.create
```

Look at role contents before you choose:

```bash
gcloud iam roles describe roles/bigquery.dataViewer --format="value(includedPermissions)"
gcloud iam list-testable-permissions //cloudresourcemanager.googleapis.com/projects/ecom-data-dev-4823 --filter="name:bigquery.jobs"
```

Create a custom role only when needed. Define the permissions in YAML and create it at the project:

```bash
cat > analyst-role.yaml <<'EOF'
title: "Report Runner"
description: "Run queries and view results, no writes"
stage: GA
includedPermissions:
- bigquery.jobs.create
- bigquery.tables.getData
- bigquery.tables.get
- bigquery.datasets.get
EOF
gcloud iam roles create reportRunner --project=ecom-data-dev-4823 --file=analyst-role.yaml
```

Revoke access when someone leaves by removing them from the group, and review roles with the Recommender:

```bash
gcloud recommender recommendations list --project=ecom-data-dev-4823 --location=global \
  --recommender=google.iam.policy.Recommender --format="table(name,primaryImpact.category,stateInfo.state)"
```

In Terraform, prefer `google_project_iam_member` (adds one member) over `google_project_iam_binding` (replaces all members for the role) and never `google_project_iam_policy` unless you manage the whole policy, since it can lock you out.

### Avoiding the audit findings

| Finding | Fix |
|---|---|
| Six Owners in production | Use predefined roles through groups; keep one or two break-glass Owner accounts under monitoring |
| Ex-contractor still has access | Remove from the group via identity lifecycle; use conditions with expiry for temporary access |
| Individual grants everywhere | Grant to groups, manage membership in the identity provider |
| Roles never reviewed | Schedule Recommender and Policy Analyzer reviews |

Record each grant with a ticket reference, so later reviews can see why a group holds a role and who approved it.

```oca-lab
{
  "id": "ace-l-4-1-iam-least-priv",
  "type": "policy",
  "title": "Cloud IAM least-privilege role audit",
  "prompt": "Enable only the minimum IAM bindings so the CI group can read objects in the staging bucket and view logs, while blocking object deletion and Project Owner.",
  "trademark": "Illustrative browser simulation based on Google Cloud documentation. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage, and Cloud IAM are trademarks of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google.",
  "rules": [
    {
      "id": "iam-obj-viewer",
      "effect": "ALLOW",
      "subject": "group:ci-readers",
      "action": "storage.objects.get",
      "resource": "bucket/staging-artifacts",
      "enabled": true
    },
    {
      "id": "iam-log-viewer",
      "effect": "ALLOW",
      "subject": "group:ci-readers",
      "action": "logging.logEntries.list",
      "resource": "project/ecom-dev",
      "enabled": false
    },
    {
      "id": "iam-legacy-admin",
      "effect": "ALLOW",
      "subject": "group:ci-readers",
      "action": "storage.objects.delete",
      "resource": "bucket/staging-artifacts",
      "enabled": true
    },
    {
      "id": "iam-deny-owner",
      "effect": "DENY",
      "subject": "group:ci-readers",
      "action": "resourcemanager.projects.setIamPolicy",
      "resource": "project/ecom-dev",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Read artifact from staging bucket",
      "subject": "group:ci-readers",
      "action": "storage.objects.get",
      "resource": "bucket/staging-artifacts",
      "expect": "ALLOW",
      "explain": "Storage Object Viewer allows reading objects in staging-artifacts."
    },
    {
      "label": "View Cloud Logging entries",
      "subject": "group:ci-readers",
      "action": "logging.logEntries.list",
      "resource": "project/ecom-dev",
      "expect": "ALLOW",
      "explain": "Enable Logs Viewer (logging.logEntries.list) for troubleshooting."
    },
    {
      "label": "Delete artifact in staging bucket",
      "subject": "group:ci-readers",
      "action": "storage.objects.delete",
      "resource": "bucket/staging-artifacts",
      "expect": "DENY",
      "explain": "Remove the overly broad legacy delete binding to preserve least privilege."
    },
    {
      "label": "Modify project IAM policy",
      "subject": "group:ci-readers",
      "action": "resourcemanager.projects.setIamPolicy",
      "resource": "project/ecom-dev",
      "expect": "DENY",
      "explain": "Never grant setIamPolicy to reader groups."
    }
  ]
}
```

## Operational gotchas to watch for

- **Granting Editor to unblock someone.** It spans nearly every service. Find the specific predefined role.
- **Granting at the organization when the need is one project.** Inheritance spreads the grant to everything.
- **Assuming a lower-level grant can reduce access.** Allow policies only add.
- **Using `allAuthenticatedUsers`.** It means anyone with any Google account, not your company.
- **Replacing a whole role binding.** `set-iam-policy` and Terraform bindings can drop members you forgot.
- **Custom roles with stale permissions.** Review them when services change.

:::warning Basic roles (Owner, Editor, Viewer) are overly broad for production
Prefer **predefined roles** (such as `roles/storage.objectViewer` or `roles/logging.logWriter`) scoped to the exact resource or project needed. Reserve **custom roles** for narrow exceptions where no predefined role matches, and grant IAM roles to **Google Groups** rather than individual user emails.
:::

:::predict A developer holds `roles/viewer` at the folder level and receives `roles/storage.objectAdmin` on one development bucket inside a project under that folder. What effective permissions do they hold on that bucket?
IAM allow policies are **additive and inherited downward**. They hold the union of `roles/viewer` (inherited from the folder) plus `roles/storage.objectAdmin` (on that bucket).
:::

Always verify IAM changes using **Policy Troubleshooter** or `gcloud asset analyze-iam-policy` before concluding an audit, and remove stale direct user bindings whenever teams reorganize.

Run quarterly IAM access reviews with folder and project owners to prune inactive group members, tighten overly broad predefined roles, and replace legacy basic roles (`Owner`, `Editor`, `Viewer`) with targeted least-privilege grants. Verify every high-privilege change against **Cloud Audit Logs** and record the approving ticket ID inside the IAM binding description or change record so compliance audits stay straightforward.

Check effective IAM permissions across the full hierarchy (organization, folders, project, and resource) using Policy Troubleshooter whenever a user reports unexpected access or a denied request. Pair predefined roles with Google Groups rather than individual accounts so onboarding and offboarding updates stay centralized in Cloud Identity.

Keep an accurate mapping between Google Cloud IAM groups and your identity provider teams so departing staff lose cloud access automatically the moment they leave the group.

Confirm any IAM policy adjustment inside a non-production project first and save the verified policy snapshot inside your change ticket for easy rollback.

:::exam-lens What the exam tests
- Choose the narrowest predefined role that satisfies a requirement.
- Decide the right level in the hierarchy for a grant.
- Explain inheritance and the union of policies.
- Use Policy Troubleshooter and Recommender to understand and reduce access.
- Choose custom roles only when no predefined role fits.
:::
