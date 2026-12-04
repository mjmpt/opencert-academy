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

## Scenario

A new data analyst needs to run queries in one project and read files from one bucket. The first request from their manager is "just make them Editor". An audit last quarter found six people with Owner on production and a contractor who still had access eight months after leaving. You grant exactly what the analyst needs and set a pattern that avoids the audit findings.

## What you need to know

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

## How it works in practice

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

## Common pitfalls

- **Granting Editor to unblock someone.** It spans nearly every service. Find the specific predefined role.
- **Granting at the organization when the need is one project.** Inheritance spreads the grant to everything.
- **Assuming a lower-level grant can reduce access.** Allow policies only add.
- **Using `allAuthenticatedUsers`.** It means anyone with any Google account, not your company.
- **Replacing a whole role binding.** `set-iam-policy` and Terraform bindings can drop members you forgot.
- **Custom roles with stale permissions.** Review them when services change.

## Exam focus

- Choose the narrowest predefined role that satisfies a requirement.
- Decide the right level in the hierarchy for a grant.
- Explain inheritance and the union of policies.
- Use Policy Troubleshooter and Recommender to understand and reduce access.
- Choose custom roles only when no predefined role fits.

## Summary

- An allow policy binds roles to principals on a resource, and policies inherit downward.
- Basic roles are broad; predefined roles are the normal choice; custom roles need maintenance.
- Grant to groups, at the lowest level that works.
- Recommender, Troubleshooter and Analyzer support least privilege and audits.
- Revoke by group membership and use time conditions for temporary access.
- Be careful with commands and Terraform resources that replace whole policies.
