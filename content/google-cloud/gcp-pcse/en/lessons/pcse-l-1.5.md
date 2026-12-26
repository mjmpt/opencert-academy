---
id: pcse-l-1.5
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-1.5]
lang: en
title: "Defining the resource hierarchy"
summary: "Design scalable organization, folder, and project hierarchies, apply IAM and organization policy inheritance, and enforce pre-built and custom organization policy constraints."
origin: ai-draft
sources:
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "About resource hierarchy (Google Cloud)"
    checked: 2026-12-08
    expect: ["resource hierarchy", "folders", "inheritance"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Organization Policy overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["organization policy", "constraints"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/creating-managing-custom-constraints
    title: "Create custom constraints (Google Cloud)"
    checked: 2026-12-08
    expect: ["custom constraints"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A fast-growing media enterprise has 140 Google Cloud projects sitting directly beneath its Organization node with no folders. Production and sandbox workloads sit side by side, developers in several projects created public Cloud Storage buckets and Compute Engine VMs with external IP addresses, and an engineer accidentally enabled Cloud KMS keys in a non-EU region. You are tasked with redesigning the Google Cloud resource hierarchy so teams can create projects through an automated factory while strict guardrails and audit separation apply automatically by environment.
:::

:::predict A project factory creates `media-sandbox-42` under the Sandbox folder, but a VM deployment is rejected because external IP access is disallowed; the same template succeeds in a legacy project under the organization root, and the factory identity has the required Compute permissions. Which evidence-led fix addresses the control boundary?
Keep the organization policy at the intended Sandbox or environment parent and redesign the deployment to use the approved private access pattern, or request a documented exception if the workload has a valid approved need. The location in the hierarchy explains the different effective constraint. Adding more IAM permissions to the factory identity cannot override an organization policy restriction.
:::

## What you need to know

### The four-level Google Cloud resource hierarchy

Every Google Cloud resource sits inside a strict tree hierarchy that governs billing, quotas, IAM permissions, and organization policy guardrails:

1. **Organization**: The root node mapped 1-to-1 to a Cloud Identity or Google Workspace domain. Policies placed here cascade across the entire company.
2. **Folders**: Optional grouping containers that can nest (up to 10 levels deep, though 3 to 4 levels is recommended for readability). Folders model business units, environments (`prod`, `nonprod`, `sandbox`), or shared infrastructure.
3. **Projects**: The fundamental unit of isolation, billing, API enablement, IAM resource ownership, and network boundaries (VPCs belong to projects). Every cloud resource (VM, bucket, BigQuery dataset) belongs to exactly one project.
4. **Resources**: Individual services and objects inside a project.

### Inheritance for IAM and organization policies

Two distinct inheritance models flow downward from Organization to Folder to Project to Resource, and understanding the difference is heavily tested:

- **IAM allow policy inheritance is additive (union)**: An IAM allow binding granted at the Organization or Folder level cannot be revoked at a child Project. If a group receives `roles/viewer` on the `Production` folder, every project inside `Production` grants that group viewer access. Therefore, keep top-level allow bindings minimal (such as security auditors and org admins) and grant workload roles at the lowest possible folder or project.
- **IAM deny policies also inherit downward**: A deny policy attached to the Organization or a Folder blocks those permissions in every descendant project unless an explicit `exceptionPrincipals` match applies.
- **Organization Policy inheritance is hierarchical with overrides**: An Organization Policy constraint set on a parent node applies to all children by default, **unless** a child node explicitly sets an overriding policy (and only if the parent does not prohibit or merge differently, or if IAM restricts `roles/orgpolicy.policyAdmin` so project owners cannot change org policies). Project owners (`roles/owner`) do **not** have permission to modify Organization Policies; only principals with `roles/orgpolicy.policyAdmin` at the organization or folder level can edit them.

### Managing folders and projects at scale

At enterprise scale, ad-hoc project creation in the console leads to orphaned billing, inconsistent naming, and missing security controls. Follow the Google Cloud Security Foundations pattern:

- **Environment-oriented vs business-unit-oriented folders**: Put top-level folders such as `fldr-bootstrap`, `fldr-common` (shared networking, security logging, KMS), `fldr-prod`, `fldr-nonprod`, and `fldr-sandbox` directly under the Organization, or nest environment folders under business units when each division operates under separate regulatory rules.
- **Separate security and logging projects**: Place Cloud Audit Log sinks, Security Command Center exports, and Shared VPC host projects inside dedicated `common` or `security` folders where application developers have no write access.
- **Project factories and automation**: Provision folders and projects with Infrastructure as Code (Terraform / Cloud Foundation Toolkit) so every new project automatically joins the right folder, attaches to a billing account, enables approved APIs, binds standardized labels/tags, and inherits folder policies before any developer logs in.

### Pre-built and custom organization policies

The **Organization Policy Service** sets centralized, programmatic restrictions (**constraints**) on *how* resources can be configured, regardless of which IAM permissions a user holds. Even a project `Owner` cannot create a VM with an external IP if an organization policy forbids it.

Pre-built constraints come in two types:

- **List constraints**: Allow or deny specific values (`constraints/compute.vmExternalIpAccess`, `constraints/gcp.resourceLocations`, `constraints/iam.allowedPolicyMemberDomains`). Notice `gcp.resourceLocations` restricts where regional and multi-regional resources can be created (for example, `in:eu-locations`).
- **Boolean constraints**: Enforce true/false rules (`constraints/iam.disableServiceAccountKeyCreation`, `constraints/storage.uniformBucketLevelAccess`, `constraints/storage.publicAccessPrevention`, `constraints/compute.requireOsLogin`, `constraints/compute.skipDefaultNetworkCreation`).

When built-in constraints do not cover a specific resource property, **Custom Organization Policies** (`CustomConstraint`) let you write CEL expressions evaluating specific API fields on supported resource types (such as GKE clusters, Cloud Storage buckets, Compute Engine firewalls, or Cloud SQL instances) at creation or update time (for example, requiring GKE clusters to enable Binary Authorization or requiring Cloud SQL instances to disallow public IPv4).

### Safe rollout with dry-run mode

Applying a strict organization policy directly in `enforced` mode across 140 existing projects can block CI/CD pipelines. **Dry-run mode** lets you deploy a policy (or custom constraint) alongside your live policy without blocking API calls. Dry-run violations are recorded in Cloud Audit Logs, letting security engineers identify and fix non-compliant Terraform templates before flipping the policy to live enforcement. Note that organization policies apply primarily to **newly created or updated** resources (they do not retroactively delete existing non-compliant VMs or buckets, though they prevent updates until fixed).

### Comparing hierarchy policy tools

| Control mechanism | Scope of control | Can child project override? | Applies retroactively to existing resources? |
|---|---|---|---|
| IAM Allow Policy | Who can access what API/resource | No (strictly additive union) | Yes (effective immediately on API calls) |
| IAM Deny Policy | Blocks specific IAM permissions | No (additive; exceptions only in rule) | Yes (effective immediately on API calls) |
| Pre-built Org Policy | Allowed resource configurations | Only if principal holds `orgpolicy.policyAdmin` | Usually enforced on create/update only |
| Custom Org Policy | CEL rules on specific resource fields | Only if principal holds `orgpolicy.policyAdmin` | Enforced on create/update; testable in dry-run |

## How it works in practice

You restructure the flat 140-project organization into a clean hierarchy and deploy both pre-built and custom organization policies using dry-run testing first.

First, create the top-level folders (`Production`, `Non-Production`, `Sandbox`, `Shared-Security`) and move projects into the appropriate folders:

```bash
# Create top-level environment folders under the organization
gcloud resource-manager folders create \
  --display-name="Production" \
  --organization=123456789012

gcloud resource-manager folders create \
  --display-name="Shared-Security" \
  --organization=123456789012

# Move an existing production project into the Production folder (folder ID 555000111222)
gcloud projects move prod-media-app-01 \
  --folder=555000111222
```

Second, define an organization policy YAML file for the `Production` folder that enforces EU-only resource locations (`constraints/gcp.resourceLocations`) and disables external IP addresses on VMs (`constraints/compute.vmExternalIpAccess`) using a dry-run specification first:

```yaml
# org-policy-eu-locations.yaml
name: folders/555000111222/policies/gcp.resourceLocations
dryRunSpec:
  rules:
    - values:
        allowedValues:
          - in:eu-locations
```

Apply the dry-run policy and inspect audit logs before switching `dryRunSpec` to `spec`:

```bash
# Apply the resource location policy in dry-run mode
gcloud org-policies set-policy org-policy-eu-locations.yaml

# Enforce disabling default network creation and enforcing uniform bucket access at org level
cat << 'EOF' > org-ubla.yaml
name: organizations/123456789012/policies/storage.uniformBucketLevelAccess
spec:
  rules:
    - enforce: true
EOF
gcloud org-policies set-policy org-ubla.yaml
```

Third, create a **Custom Organization Policy** constraint to ensure all GKE clusters in `Production` have Binary Authorization enabled:

```yaml
# custom-gke-binauthz.yaml
name: organizations/123456789012/customConstraints/custom.requireGkeBinAuthz
resourceTypes:
  - container.googleapis.com/Cluster
methodTypes:
  - CREATE
  - UPDATE
condition: "resource.binaryAuthorization.evaluationMode == 'PROJECT_SINGLETON_POLICY_ENFORCE'"
actionType: ALLOW
displayName: "Require Binary Authorization on GKE clusters"
description: "Ensures every GKE cluster enforces Binary Authorization."
```

Register and enforce the custom constraint:

```bash
gcloud org-policies set-custom-constraint custom-gke-binauthz.yaml
```

Finally, verify that application teams hold `roles/viewer` or workload roles only on their project or environment folder, while `roles/orgpolicy.policyAdmin` remains restricted to a small platform security group.

:::warning Common pitfalls
- **Granting IAM allow roles at the Organization level to convenience groups.** Because IAM allow policies are additive and inherited downward, an Organization-level grant cannot be removed on a child sandbox or production project.
- **Assuming Project Owners can disable Organization Policies.** Project `Owner` (`roles/owner`) does not include `orgpolicy.policy.set`. Only `roles/orgpolicy.policyAdmin` at the org or folder can modify constraints.
- **Expecting an Organization Policy to fix existing non-compliant resources.** Enforcing `storage.publicAccessPrevention` or `gcp.resourceLocations` blocks new non-compliant creations and updates, but existing buckets or VMs remain until remediated (detect them with Security Health Analytics).
- **Skipping dry-run mode when rolling out strict list constraints.** Deploying `gcp.resourceLocations` or `iam.allowedPolicyMemberDomains` directly in `spec` can break existing third-party SaaS integrations or global services that require `global` scope. Always test with `dryRunSpec` first.
- **Nesting folders deeper than four levels without a clear reason.** Deep folder trees slow down policy reviews and create complex inheritance surprises. Keep the hierarchy shallow and standardized via a project factory.
:::

:::exam-lens Exam focus
- Understand **additive IAM inheritance** (cannot revoke inherited allow permissions at a lower node) versus **Organization Policy inheritance** (can be enforced globally or customized per folder where delegated).
- Know when to use **pre-built organization policies** (`gcp.resourceLocations`, `compute.vmExternalIpAccess`, `iam.allowedPolicyMemberDomains`, `iam.disableServiceAccountKeyCreation`, `storage.uniformBucketLevelAccess`, `storage.publicAccessPrevention`) versus **Custom Organization Policies** (CEL rules on specific resource properties).
- Use **dry-run mode** (`dryRunSpec`) to validate policy impact in audit logs before enforcing constraints in production.
- Design folder hierarchies that isolate **Shared-Security / logging**, **Shared VPC host projects**, **Production**, and **Sandbox** environments.
:::

## Summary

### Resolve hierarchy signals before applying a guardrail

The media enterprise's symptoms have different scopes. An external IP on a VM is a project or organization policy question. A KMS location requirement is a resource placement question. Public bucket access may be caused by an IAM grant, a bucket-level setting, or a missing organization policy constraint. Moving every project into one large folder would not answer which control failed, and a policy applied at the wrong parent could disrupt unrelated teams. Map each requirement to the resource it governs and identify the intended inheritance point before changing the tree.

Folders represent administrative and policy boundaries. A useful hierarchy can reflect stable distinctions such as environment, business unit, or regulated workload, provided those distinctions have owners and different controls. Do not make a folder for every transient project team or application if it creates many nearly identical policy branches. Projects hold workloads, APIs, billing associations, and project-level IAM. A project can be moved within its permitted organization, but the move changes inherited policy and access. Review effective permissions and organization policies on the destination path before scheduling it. Have an application owner validate service dependencies and a platform owner validate the parent policy set.

Inherited allow policies are additive across the hierarchy, while organization policies constrain what resources may do. This means a child folder policy does not automatically erase access inherited from an ancestor. Conversely, an organization policy constraint may block an operation even when a user has an IAM role that would otherwise permit it. When a project factory fails to create a project, compare the error with the factory identity's project creation permission and the organization's allowed resource settings. When a deployment fails to create a resource in a region, inspect the effective resource location policy before changing the workload's IAM permissions.

Treat policy rollout as a lifecycle. Inventory current projects and classify them by owner, environment, data handling, and operational dependency. Draft the target hierarchy and identify which existing projects would inherit new controls. Use dry-run or policy simulation capabilities where available to assess impact, then review exceptions with the accountable service owner. Apply the smallest parent-level control that covers the intended population. A control on the organization is appropriate only when its rule is genuinely universal. Document approved exceptions with a reason, owner, and review date instead of leaving unexplained project-level drift.

Custom constraints should address a real gap that a predefined constraint does not cover. Their resource type, method, and condition must match the supported organization policy model. Validate the constraint definition and test it against a representative allowed and denied operation before broad enforcement. A custom rule that checks the wrong field may appear active while failing to govern the intended behavior. Keep the enforcement decision separate from project migration so an unexpected policy result can be diagnosed without mixing two changes.



- The Google Cloud hierarchy (Organization -> Folders -> Projects -> Resources) governs IAM inheritance, organization policies, billing, and isolation.
- IAM allow policies inherit additively downward, so bind broad roles rarely and scope workload roles to folders or projects.
- Pre-built and custom organization policies enforce configuration guardrails that even project Owners cannot bypass.
- Always test restrictive organization policies with `dryRunSpec` and automate folder and project provisioning so every new project starts compliant.
