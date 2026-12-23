---
id: ace-l-1.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.1]
lang: en
title: "Resource hierarchy, projects and organization policies"
summary: "Design the organization, folder and project layout, apply guardrails with organization policy, and understand what inheritance means for access."
origin: ai-draft
sources:
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Google Cloud)"
    checked: 2026-11-23
    expect: ["resource hierarchy", "folders", "inherit"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Introduction to the Organization Policy Service (Google Cloud)"
    checked: 2026-11-23
    expect: ["constraints", "organization policy"]
  - url: https://cloud.google.com/resource-manager/docs/creating-managing-projects
    title: "Creating and managing projects (Google Cloud)"
    checked: 2026-11-23
    expect: ["project id", "project number"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
A retailer is moving to Google Cloud. It has three departments (e-commerce, finance and data), and each needs a development and a production environment. Security sets three rules: no VM in production may have an external IP, resources may only be created in EU regions, and every engineer signs in with a company identity. You are the first cloud engineer on the project and you have to turn those rules into a structure and a set of guardrails before anyone creates a VM.
:::

## Resource tree and organization policy

### The resource hierarchy

Every Google Cloud resource lives in a tree. At the top is the **organization** node, which is tied to a Cloud Identity or Google Workspace domain. Below it are optional **folders**, which can be nested. Below those are **projects**, and inside projects are the resources themselves: VMs, buckets, datasets, topics and so on.

The tree matters for two reasons. First, **IAM allow policies are inherited**: a role granted on a folder applies to every project and resource under it. Second, **organization policies are inherited** in the same way. You set a rule once at a high node and it holds everywhere below, unless a lower node is explicitly allowed to override it.

A project is the unit that most things attach to. It is the container for resources, the place where APIs are enabled, the unit for quotas and, by default, the unit that is linked to a billing account. A project has three identifiers:

| Identifier | Who sets it | Can it change? | Typical use |
|---|---|---|---|
| Project name | You | Yes | Human-readable label in the console |
| Project ID | You (globally unique) | No, permanent | Used in gcloud, APIs, Terraform |
| Project number | Google | No | Used in service agent and some IAM member names |

Google also describes projects as the place where you can see and delete everything as one unit. Deleting a project starts a shutdown and a recovery period during which the project can still be restored. That makes projects a clean boundary for an environment, a team or an application.

### Designing the layout

There is no single correct layout, but a few patterns are common. One folder per department, with `prod` and `dev` sub-folders, keeps access and policy simple to reason about. A separate project per environment per application avoids a shared project where one team's quota or API choices affect another. A few projects usually exist outside the application folders: a shared networking project (see lesson 3.3), a central logging project and a central monitoring project.

```
Organization: retail.example
  Folder: ecommerce
    Folder: prod        (project: ecom-web-prod-4821)
    Folder: dev         (project: ecom-web-dev-4822)
  Folder: finance
    Folder: prod
    Folder: dev
  Folder: shared-services
    Project: net-hub-prod
    Project: logging-central
```

Create the pieces with gcloud:

```bash
gcloud resource-manager folders create --display-name="ecommerce" --organization=ORG_ID
gcloud resource-manager folders create --display-name="prod" --folder=PARENT_FOLDER_ID
gcloud projects create ecom-web-prod-4821 --folder=PROD_FOLDER_ID --name="E-commerce web prod"
```

If you do not have an organization (a free Gmail account has none), projects sit at the top with no parent and there is nothing to inherit from. Organization policies and folders need an organization.

### Organization policy

The **Organization Policy Service** lets an administrator set **constraints** on how resources can be configured. A constraint is a rule such as "no external IPs on VMs". A policy applies a constraint to a node in the hierarchy. Organization policy is separate from IAM: IAM says who can do something, organization policy says what is allowed to exist, whoever is asking. A project owner cannot create a VM with an external IP if the constraint forbids it.

Constraints you should recognise by purpose and name:

| Constraint | Effect |
|---|---|
| `compute.vmExternalIpAccess` | Controls which VMs may have external IPs |
| `gcp.resourceLocations` | Limits the locations where resources can be created |
| `iam.disableServiceAccountKeyCreation` | Blocks creation of user-managed service account keys |
| `compute.requireOsLogin` | Forces OS Login on VMs |
| `storage.uniformBucketLevelAccess` | Requires uniform bucket-level access on new buckets |

Constraints are either **boolean** (on or off) or **list** (allowed or denied values). Managed constraints and custom constraints exist too, but at associate level you need to know the idea and the common names.

## Apply guardrails step by step

Here is the retailer's rule set, applied step by step.

1. Find your organization ID and set the project you are working in:

```bash
gcloud organizations list
gcloud config set project ecom-web-prod-4821
```

2. Restrict resource locations to the EU for the whole organization. The `in:eu-locations` value is a value group that Google maintains:

```bash
cat > eu-only.yaml <<'EOF'
constraint: constraints/gcp.resourceLocations
listPolicy:
  allowedValues:
    - in:eu-locations
EOF
gcloud resource-manager org-policies set-policy eu-only.yaml --organization=ORG_ID
```

3. Deny external IPs on production VMs by setting the boolean-style list constraint on the prod folders only:

```bash
cat > no-ext-ip.yaml <<'EOF'
constraint: constraints/compute.vmExternalIpAccess
listPolicy:
  allValues: DENY
EOF
gcloud resource-manager org-policies set-policy no-ext-ip.yaml --folder=PROD_FOLDER_ID
```

4. Verify what is in effect on a project, including what it inherits:

```bash
gcloud resource-manager org-policies describe compute.vmExternalIpAccess --effective --project=ecom-web-prod-4821
```

Terraform expresses the same intent. The `google_org_policy_policy` resource sets a constraint on a parent:

```hcl
resource "google_org_policy_policy" "no_external_ip" {
  name   = "folders/${var.prod_folder_id}/policies/compute.vmExternalIpAccess"
  parent = "folders/${var.prod_folder_id}"
  spec {
    rules {
      deny_all = "TRUE"
    }
  }
}
```

After these steps a developer in a prod project who runs `gcloud compute instances create` with an external address gets a failed precondition error that names the constraint. That error, not an IAM denial, is the clue that organization policy is involved.

### Reading an inheritance question

Inheritance works downward and it accumulates. If a folder grants `roles/viewer` to a group and the project grants `roles/editor` to the same group, the group holds both on that project. You cannot remove an inherited allow at a lower level by omitting it. You restrict it with a **deny policy** (lesson 4.1b) or, for configuration rules, an organization policy. For organization policy, a child can inherit the parent's policy, merge with it, or replace it, depending on how the policy is written.

```oca-walkthrough
{
  "id": "ace-l-1-1-resource-hierarchy",
  "mode": "flow",
  "platform": "Google Cloud Resource Manager",
  "title": "Inheritance across organization, folder, and project nodes",
  "caption": "How IAM allow policies and Organization Policy constraints flow downward through the resource tree.",
  "trademark": "Illustrative browser simulation based on Google Cloud documentation. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage, and Cloud IAM are trademarks of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google.",
  "nodes": [
    {
      "id": "org",
      "label": "Organization",
      "sub": "retail.example"
    },
    {
      "id": "folder",
      "label": "Folder",
      "sub": "ecommerce / prod"
    },
    {
      "id": "proj",
      "label": "Project",
      "sub": "ecom-web-prod-4821"
    },
    {
      "id": "res",
      "label": "Resources",
      "sub": "VMs, Buckets, Datasets"
    }
  ],
  "steps": [
    {
      "label": "1. Organization Guardrail",
      "note": "Constraints like gcp.resourceLocations=in:eu-locations placed at the Organization apply to every folder and project below.",
      "activeNodes": [
        "org"
      ]
    },
    {
      "label": "2. Folder Grouping",
      "note": "Production folders enforce compute.vmExternalIpAccess=DENY and group department IAM roles cleanly.",
      "activeNodes": [
        "folder"
      ]
    },
    {
      "label": "3. Project Boundary",
      "note": "Projects hold enabled APIs, quotas, and billing account links. Project IDs are globally unique and permanent.",
      "activeNodes": [
        "proj"
      ]
    },
    {
      "label": "4. Effective Policy",
      "note": "Every VM or bucket inside the project inherits all allow roles and org policies above it; check with --effective.",
      "activeNodes": [
        "res"
      ]
    }
  ]
}
```

## Operational gotchas to watch for

- **Trying to rename the project ID.** The ID is permanent. If you picked a bad one, you create a new project and migrate. The project name can be edited at any time.
- **Fixing a policy problem with IAM.** If a VM create fails with a constraint violation, adding roles will not help. You need an organization policy administrator to change the policy or a tag-based exception.
- **Setting policies on the project one by one.** Policies belong on the folder or organization so that new projects are covered. Per-project policies are easy to forget.
- **Assuming a free account has an organization.** Folders and organization policies only exist when a Cloud Identity or Workspace domain has been verified and the organization resource exists.
- **Granting roles to individuals.** Use groups, so that people join and leave without policy edits. Policies have a size limit and a long list of users is hard to audit.
- **Forgetting the shutdown period.** A deleted project is not gone immediately. It can be restored during the recovery window, which is both a safety net and a compliance question.

:::exam-lens What the exam tests
- Given a requirement, decide whether it is solved by IAM (who may act) or by organization policy (what may exist).
- Place a guardrail or role at the right node: organization for company-wide rules, folder for department or environment, project for a single workload.
- Know which project identifiers are permanent and which can change.
- Recognise common constraints by purpose: external IPs, resource locations, service account keys, OS Login.
- Explain how inheritance affects the effective policy of a project.
:::
