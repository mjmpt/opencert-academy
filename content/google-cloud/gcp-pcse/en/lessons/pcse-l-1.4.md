---
id: pcse-l-1.4
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-1.4]
lang: en
title: "Managing and implementing authorization controls"
summary: "Implement least-privilege IAM roles, separation of duties, IAM Conditions, IAM deny policies, Access Context Manager, Policy Intelligence, group-based bindings, and Privileged Access Manager."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["iam", "roles"]
  - url: https://cloud.google.com/iam/docs/conditions-overview
    title: "Overview of IAM Conditions (Google Cloud)"
    checked: 2026-12-08
    expect: ["iam conditions"]
  - url: https://cloud.google.com/iam/docs/deny-overview
    title: "Deny policies (Google Cloud)"
    checked: 2026-12-08
    expect: ["deny policies"]
  - url: https://cloud.google.com/access-context-manager/docs/overview
    title: "Access Context Manager Overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["access context manager"]
  - url: https://cloud.google.com/iam/docs/pam-overview
    title: "Privileged Access Manager overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["privileged access manager"]
  - url: https://cloud.google.com/policy-intelligence/docs/overview
    title: "Policy Intelligence overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["policy intelligence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An e-commerce company suffers two authorization incidents in the same week. First, a junior engineer with the `roles/editor` role on a shared production project accidentally deletes a Cloud Storage bucket containing invoice archives, and also changes firewall rules. Second, on-call engineers keep standing `roles/compute.admin` access 24/7 even though they only touch production VMs during incident tickets. Your lead asks you to replace standing broad roles with least privilege, enforce separation of duties, add hard deny guardrails, restrict access by device and IP context, and introduce just-in-time elevation.
:::

:::predict The export job runs as `billing-export@fin-prod.iam.gserviceaccount.com`; its log names `storage.objects.get` on `gs://fin-prod-invoices/2026/12/`, the service account has a conditional object viewer binding limited to `gs://fin-prod-reports/`, and no deny policy is reported. What is the direct least-privilege correction?
Inspect the approved invoice export requirement and, if that identity is meant to read invoice objects, add a narrowly scoped object viewer grant for the invoice bucket to the billing export service account. Preserve the existing reports condition and verify the job's effective identity. The current condition explains the mismatch because the requested resource is outside its resource boundary; broadening the grant to project Editor would grant unrelated permissions.
:::

## What you need to know

### IAM roles, permissions, and legacy ACLs

Google Cloud **IAM** controls **who** (principal) has **what access** (role) on **which resource**. Every role is a collection of granular `service.resource.verb` permissions:

- **Basic roles (`roles/owner`, `roles/editor`, `roles/viewer`)**: Legacy coarse roles with thousands of permissions. Avoid basic roles in production because `Editor` includes write/delete access across nearly all services, and `Owner` adds IAM policy management.
- **Predefined roles**: Google-managed roles scoped to specific job functions (`roles/storage.objectViewer`, `roles/compute.instanceAdmin.v1`). Always prefer predefined roles first.
- **Custom roles**: User-defined sets of permissions created at the organization or project level (never at the folder level) when predefined roles grant too much. Note that custom roles do not automatically receive new permissions when Google updates services, so maintain them carefully.
- **IAM vs ACLs (Cloud Storage)**: Cloud Storage historically supported legacy per-object Access Control Lists (ACLs) alongside IAM. Legacy ACLs complicate auditing and bypass clean IAM inheritance. Enable **Uniform bucket-level access** so only IAM policies govern bucket and object access.

### Separation of duties and group-based authorization

**Separation of duties** ensures no single principal can complete a sensitive end-to-end process alone (for example, writing and deploying production code, or administering KMS encryption keys and reading the encrypted data):

- **Separate role bindings**: Assign `roles/cloudkms.admin` (key management) to security admins, `roles/cloudkms.cryptoKeyEncrypterDecrypter` to service accounts, and `roles/storage.objectAdmin` to data workloads, never combining KMS admin and storage data access in one group.
- **Grant roles to groups**: Bind IAM roles to Cloud Identity security groups (`prod-oncall@corp.example`) rather than individual users (`user:alice@...`). Group-based bindings simplify audits, offboarding, and Policy Intelligence reviews.
- **Scope bindings to the lowest level**: Bind a role at the resource (bucket, dataset, topic) or project level when possible rather than at the folder or organization level, because IAM allow policies inherit downward across all children.

### IAM Conditions and IAM deny policies

Two distinct policy types refine IAM evaluations:

- **IAM Conditions**: Attach a CEL (Common Expression Language) boolean expression to an **allow** role binding so the role is granted only when the condition holds. Common attributes include:
  - **Time/expiration**: `request.time < timestamp("2026-12-31T23:59:59Z")` for temporary contractor access.
  - **Resource name/type/service**: Grant `roles/storage.objectAdmin` only on buckets matching a prefix (`resource.name.startsWith("projects/_/buckets/app-logs-")`).
  - **Resource tags**: Grant access only if a resource carries tag `env=staging`.
  - Note: Basic roles (`owner`, `editor`, `viewer`) and `allUsers`/`allAuthenticatedUsers` do not support IAM Conditions.
- **IAM deny policies**: Explicitly block specific permissions for principals regardless of any allow policies. Google Cloud evaluates **deny policies before allow policies**. Even if a user holds `roles/owner` at the organization level, a matching deny rule blocks the action unless the principal is listed in `exceptionPrincipals`. Use deny policies as organization-wide or folder-wide guardrails (for example, denying deletion of production audit log buckets or preventing deletion of project resources by anyone except a platform break-glass group).

### Access Context Manager

**Access Context Manager** defines fine-grained, context-aware **access levels** based on request attributes rather than identity alone:

- **IP subnetworks**: Allow requests only from corporate VPN or office CIDR ranges.
- **Device policy (Endpoint Verification)**: Require corporate-managed, encrypted devices with up-to-date OS versions and screen locks.
- **Geographic origin**: Restrict access to approved countries/regions.
- **Integration**: Access levels work with **Chrome Enterprise Premium / Context-Aware Access** (for Cloud console and IAP-protected web apps) and with **VPC Service Controls** (to allow trusted corporate admins through a service perimeter).

### Policy Intelligence

**Policy Intelligence** is a suite of tools that helps you understand, tighten, and verify IAM policies across your organization:

- **IAM Recommender**: Uses machine learning and historical audit logs (for example, over the last 90 days) to detect unused permissions in allow bindings and recommend removing or replacing overly broad roles (like replacing `Editor` with specific predefined roles).
- **Policy Analyzer**: Answers "who has access to what resource" across the resource hierarchy, including indirect access via nested groups and service account impersonation.
- **Policy Simulator**: Tests a proposed IAM allow or deny policy change against historical access logs before applying it, showing which existing principals would lose or gain access so you avoid breaking production workloads.
- **Policy Troubleshooter**: Explains why a specific principal was granted or denied a specific permission on a resource.

### Privileged Access Manager (PAM)

**Privileged Access Manager (PAM)** provides **just-in-time (JIT)**, time-bound, approval-gated privilege elevation on Google Cloud resources (organization, folder, or project):

- **Entitlements**: Define who (`eligibleUsers`) can request which IAM roles, for what maximum duration (for example 2 hours), and whether an **approver group** (`requesters` vs `approvers`) and justification text are required.
- **Grants**: When an engineer receives a production incident ticket, they request a temporary grant against the entitlement. Once approved, PAM creates a time-bounded conditional IAM binding that automatically expires when the grant ends.
- **Auditability**: Every request, justification, approval, and granted action is recorded in Cloud Audit Logs, eliminating standing `roles/compute.admin` or `roles/owner` assignments.

### Comparing IAM enforcement mechanisms

| Control | Effect | Evaluated when | Best use case |
|---|---|---|---|
| Allow policy + predefined role | Grants permissions | Every API call | Standard least-privilege access |
| IAM Condition | Restricts an allow binding | When allow binding matches | Time-limited access, prefix/tag scoping |
| IAM Deny policy | Blocks permissions unconditionally | Before allow policies | Hard guardrails (prevent log/key deletion) |
| Access Context Manager | Evaluates IP, device, geo context | With IAP, CAA, or VPC-SC | Zero-trust corporate access enforcement |
| Privileged Access Manager | Grants temporary approved roles | On-demand JIT elevation | Eliminating standing admin access |
| Policy Simulator / Recommender | Audits and tests policies | Offline / continuous analysis | Safely shrinking broad legacy roles |

## How it works in practice

You execute a five-step plan to eliminate standing Editor access and protect production buckets.

First, run **Policy Analyzer** or **IAM Recommender** (`gcloud recommender recommendations list`) to verify which permissions the junior engineer group actually used in the past 90 days, then replace `roles/editor` with `roles/compute.viewer` and a conditional `roles/storage.objectViewer`:

```bash
# List IAM role recommendations for the production project
gcloud recommender recommendations list \
  --project=prod-ecom-01 \
  --location=global \
  --recommender=google.iam.policy.Recommender

# Remove legacy Editor role from the engineers group
gcloud projects remove-iam-policy-binding prod-ecom-01 \
  --member="group:ecom-engineers@corp.example" \
  --role="roles/editor"

# Grant scoped read access only to non-invoice buckets using an IAM Condition
gcloud projects add-iam-policy-binding prod-ecom-01 \
  --member="group:ecom-engineers@corp.example" \
  --role="roles/storage.objectViewer" \
  --condition='expression=!resource.name.startsWith("projects/_/buckets/invoice-archives"),title=exclude-invoices'
```

Second, enforce an **IAM deny policy** on the production folder (`folders/987654321`) that blocks bucket deletion (`storage.googleapis.com/buckets.delete`) and object deletion on the invoice bucket for everyone except a break-glass recovery group:

```json
{
  "displayName": "Deny invoice bucket deletion",
  "rules": [
    {
      "denyRule": {
        "deniedPrincipals": ["principalSet://goog/public:all"],
        "exceptionPrincipals": [
          "principalSet://goog/group/breakglass-admins@corp.example"
        ],
        "deniedPermissions": [
          "storage.googleapis.com/buckets.delete"
        ]
      }
    }
  ]
}
```

Apply the deny policy:

```bash
gcloud iam policies create deny-bucket-delete \
  --attachment-point="cloudresourcemanager.googleapis.com/folders/987654321" \
  --kind="denypolicies" \
  --policy-file=deny-bucket-delete.json
```

Third, create an **Access Context Manager** access level requiring corporate IP addresses and encrypted managed devices (`devicePolicy`), and bind it in Context-Aware Access or VPC Service Controls.

Fourth, create a **Privileged Access Manager (PAM)** entitlement for `oncall-engineers@corp.example` so they request `roles/compute.instanceAdmin.v1` for up to 2 hours only when an incident occurs, approved by `oncall-leads@corp.example`.

:::warning Common pitfalls
- **Trying to attach IAM Conditions to basic roles.** Google Cloud rejects IAM Conditions on `roles/owner`, `roles/editor`, and `roles/viewer`. Always switch to predefined or custom roles first.
- **Confusing IAM deny policies with organization policies.** Organization policies restrict **resource configurations** across the whole project (such as disabling external IPs), whereas IAM deny policies block specific **IAM permissions** for principals.
- **Forgetting `exceptionPrincipals` on broad deny policies.** Locking out `principalSet://goog/public:all` without an explicit exception group can block automated Terraform service accounts or break-glass admins from valid maintenance.
- **Ignoring custom role maintenance overhead.** Custom roles do not receive new permissions automatically when Google Cloud adds APIs. Use predefined roles whenever they satisfy least privilege, and use IAM Recommender to monitor usage.
- **Leaving Policy Simulator untested before removing broad roles.** Directly revoking `roles/editor` in production without running IAM Recommender and Policy Simulator can break undocumented automation.
:::

:::exam-lens Exam focus
- Know that **IAM deny policies are evaluated before allow policies** and can override `roles/owner`, with `exceptionPrincipals` providing targeted exemptions.
- Use **IAM Conditions** for attribute-based allow rules (time expiration, resource name prefixes, resource tags) and **Access Context Manager** for IP, geography, and device trust context.
- Choose **Policy Intelligence** tools accurately: **IAM Recommender** (unused permissions), **Policy Analyzer** (who has access to what), **Policy Simulator** (impact testing before changes), and **Policy Troubleshooter** (why access succeeded or failed).
- Use **Privileged Access Manager (PAM)** to eliminate standing administrative privileges with time-bound, approval-gated JIT grants.
:::

## Summary

### Diagnose the authorization evidence

For the invoice export ticket, begin with the failed operation rather than changing a role immediately. Record the principal, exact permission reported as missing, resource name, request time, and whether the caller used a human identity or a service account. A broad role can make the error disappear while expanding access far beyond the task. The first competing explanation is that the user lacks a required permission. The second is that an existing binding is conditional and its condition evaluates false. A third is that an organization or folder deny policy blocks the permission even though an allow binding grants a role. Inspect effective policy and the relevant condition before deciding which explanation fits.

Policy Troubleshooter and Policy Analyzer help answer different questions. Troubleshooter evaluates a specific principal, permission, resource, and context. Analyzer helps find who has access to a resource or which resources a principal can reach. If the troubleshooting result points to an unmet time or resource condition, do not add an unconditional project role. Correct the condition only after confirming the intended boundary with the data owner. If a deny policy is responsible, determine whether the denied permission is intentionally prohibited at a parent resource. An administrator should not create a narrow allow binding as a workaround for an intentional deny because the deny still takes precedence.

Group membership is another plausible cause. A user may have a correct group binding but not yet be a member, or a stale nested group may preserve access after a team change. Verify membership through the identity administration process and prefer a managed group over individual user bindings. For a service account, verify the workload's actual identity. A VM can be attached to a different service account than the application team expects, and granting a role to the unused account will not fix the request. Record the identity observed in logs, not the name copied from a deployment ticket.

Temporary elevation should have a defined owner, scope, justification, and expiry. Privileged Access Manager can support eligible just-in-time access workflows where configured. It does not replace routine least-privilege roles or remove the need to review the requested permission. Access Context Manager conditions can add contextual requirements, but a condition is useful only when its attributes reflect the actual access policy. Test the narrow change against the real resource and a representative denied case, then remove temporary grants and retain the audit evidence.



```oca-lab
{
  "id": "pcse-14-invoice-auth-branch",
  "type": "branch",
  "title": "Resolve an invoice export access request",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "The export ticket names the billing service account, but the audit entry shows a different runtime principal. What should the administrator verify first?",
      "choices": [
        {"label": "Confirm the workload's attached service account and trace the audit principal", "verdict": "best", "outcome": "The identity evidence now matches the running export job.", "explain": "A role granted to the ticket's presumed identity cannot authorize a different principal. Verify the workload configuration and request identity before editing IAM.", "next": "scope"},
        {"label": "Grant the presumed account project Editor so either identity can proceed", "verdict": "avoid", "outcome": "The request remains unexplained and project-wide access expands.", "explain": "A broad grant does not establish which identity made the request, and it introduces permissions unrelated to reading invoice objects."}
      ]
    },
    "scope": {
      "prompt": "The audit principal is confirmed. Its conditional object viewer binding names the reports bucket, while the approved job reads the invoices bucket. What change fits the evidence?",
      "choices": [
        {"label": "Remove all conditions and grant storage admin at the project", "verdict": "avoid", "outcome": "The policy now permits unrelated storage administration.", "explain": "The evidence identifies a resource boundary mismatch, not a need to administer buckets or objects across the project."},
        {"label": "Add object viewer for this service account on the approved invoice bucket, then retest", "verdict": "best", "outcome": "The job receives read access only at its approved data boundary.", "explain": "A bucket-scoped grant maps the confirmed principal and required read operation to the named resource without weakening the reports condition."}
      ]
    }
  }
}
```

- Replace basic roles (`Owner`, `Editor`, `Viewer`) with predefined or custom roles bound to Cloud Identity groups at the narrowest resource scope.
- Enforce separation of duties across key administration, deployment pipelines, and data access, and enable Uniform bucket-level access to eliminate legacy Cloud Storage ACLs.
- Combine IAM Conditions (contextual allow rules) with IAM deny policies (unconditional permission blocks) for layered authorization guardrails.
- Use Access Context Manager for device-based and network-based trust levels, Policy Intelligence to safely tighten permissions, and PAM for just-in-time elevation.
