---
id: ace-l-4.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-4.1]
lang: en
title: "IAM conditions, deny policies, audit and organization-level controls"
summary: "Add conditions and time limits, block permissions with deny policies, audit access changes and use organization policy and VPC Service Controls as extra guardrails."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/conditions-overview
    title: "IAM Conditions overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["condition"]
  - url: https://cloud.google.com/iam/docs/deny-overview
    title: "Deny policies (Google Cloud)"
    checked: 2026-11-23
    expect: ["deny"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["admin activity"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Introduction to the Organization Policy Service (Google Cloud)"
    checked: 2026-11-23
    expect: ["constraints"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
A consultant needs access to production logs for exactly two weeks. The security team wants to guarantee that nobody, not even a project Owner, can delete the central audit bucket. A support group should only be able to restart VMs that carry the label `tier=web`. After a mistaken grant last month, you also need a way to see every IAM change in the past 30 days. You use conditions, deny policies and audit logs.
:::

## IAM Conditions, deny policies and audit logs

### IAM Conditions

An **IAM condition** is an expression attached to a role binding. The role applies only when the condition evaluates to true. Expressions use the Common Expression Language (CEL) and can check:

| Attribute | Example use |
|---|---|
| `request.time` | Access that starts or expires on a date, or only in business hours |
| `resource.name` | Limit to resources with a name prefix |
| `resource.type` | Limit to a kind of resource |
| `resource.service` | Limit to a service |
| Resource tags | Limit to resources that carry a given tag (`resource.matchTag`) |

Conditions are supported for many but not all services and role types. Basic roles do not support conditions on every resource. The policy version must be 3 to carry conditions, which the gcloud commands set automatically when you add conditional bindings.

### Tags and labels

**Labels** are key-value metadata used for filtering and cost reports. They are **not** a security boundary and cannot be used in IAM conditions. **Tags** are separate resources attached to the organization, folder or project hierarchy. Tags participate in IAM conditions and in organization policies, which makes them the right tool for "only VMs tagged as web". Choose tags for access control, and labels for cost and organization.

### Deny policies

An **IAM deny policy** lists permissions that principals cannot use, whatever allow policies say. Deny is evaluated **before** allow, so a deny wins. You can scope a deny rule with conditions and add **exceptions** for named principals. Deny policies attach to organizations, folders and projects and are managed with `gcloud iam policies`. Use them for guardrails: block deletion of audit buckets, block disabling security services, or block creation of external-facing resources except for a break-glass group. Principal access boundary policies add another layer by limiting which resources a set of principals can ever access.

### Evaluating access

For a request, IAM checks, in order: organization policy (for configuration rules), deny policies, principal access boundaries and allow policies including conditions. Access is granted only if no deny matches and an allow does. The mental rule is **deny first, then allow**.

### Auditing IAM

**Admin Activity audit logs** record every policy change (`SetIamPolicy`) with the caller, time and the old and new policy. Data Access logs, if enabled, record reads of IAM data. Use log-based alerts for sensitive changes, such as new Owner grants or service account key creation. **Policy Analyzer** searches who has access to what, including inherited access and group membership. The **Security Command Center** can flag overly permissive IAM.

### Reviewing access regularly

Conditions and deny policies are powerful, so review them like any other access. Policy Intelligence tools such as the IAM recommender suggest removing roles that principals have not used, and Policy Troubleshooter explains why a principal has or lacks a permission. Schedule a quarterly review of high-privilege roles and of every deny policy, and record changes in the change log.

## Layer time-bound and explicit-deny guardrails

Grant the consultant log viewing for two weeks. The condition expires the binding automatically:

```bash
gcloud projects add-iam-policy-binding ecom-web-prod-4821 \
  --member="user:consultant@partner.example" --role="roles/logging.viewer" \
  --condition='expression=request.time < timestamp("2026-12-07T00:00:00Z"),title=consultant-until-dec7,description=Temporary access for audit support'
```

Limit the support group to VMs with a tag `tier=web`. First the tag key and value exist at the organization, then the binding uses a condition:

```bash
gcloud resource-manager tags keys create tier --parent=organizations/ORG_ID
gcloud resource-manager tags values create web --parent=ORG_ID/tier

gcloud projects add-iam-policy-binding ecom-web-prod-4821 \
  --member="group:support@retail.example" --role="roles/compute.instanceAdmin.v1" \
  --condition='expression=resource.matchTag("ORG_ID/tier","web"),title=web-vms-only'
```

Create a deny policy that stops everyone except the security group from deleting buckets whose name begins with `retail-audit-`:

```bash
cat > deny-audit.json <<'EOF'
{
  "displayName": "Protect audit buckets",
  "rules": [{
    "denyRule": {
      "deniedPrincipals": ["principalSet://goog/public:all"],
      "exceptionPrincipals": ["principalSet://goog/group/security-admins@retail.example"],
      "deniedPermissions": ["storage.googleapis.com/buckets.delete"],
      "denialCondition": {
        "expression": "resource.matchTag('ORG_ID/protect','audit')",
        "title": "audit buckets"
      }
    }
  }]
}
EOF
gcloud iam policies create protect-audit --attachment-point=cloudresourcemanager.googleapis.com/organizations/ORG_ID \
  --kind=denypolicies --policy-file=deny-audit.json
```

The exact principal and permission strings follow the deny policy documentation, so check the IAM permissions reference for the correct permission name before you apply it.

Review every IAM change in the last 30 days:

```bash
gcloud logging read 'protoPayload.methodName="SetIamPolicy" AND timestamp>="2026-10-24T00:00:00Z"' \
  --project=ecom-web-prod-4821 --limit=50 \
  --format="table(timestamp,protoPayload.authenticationInfo.principalEmail,protoPayload.resourceName)"
```

Ask Policy Analyzer who can delete the audit bucket:

```bash
gcloud asset analyze-iam-policy --organization=ORG_ID \
  --full-resource-name=//storage.googleapis.com/projects/_/buckets/retail-audit-archive \
  --permissions=storage.buckets.delete
```

### Layering the controls

| Layer | Question it answers |
|---|---|
| Allow policy with conditions | Who may do what, when and on which resources |
| Deny policy | What is forbidden no matter what |
| Organization policy | What configurations may exist |
| VPC Service Controls | From which perimeter may data leave |
| Audit logs | What actually happened |

VPC Service Controls (lesson in the PCA course) create a **perimeter** around services such as BigQuery and Cloud Storage so that data cannot be copied to projects outside it, even by users with valid IAM.

```oca-lab
{
  "id": "ace-l-4-1b-iam-deny",
  "type": "policy",
  "title": "IAM Deny policy precedence evaluation",
  "prompt": "Ensure production bucket deletion is blocked by an explicit Deny policy even when a broad allow role exists, while keeping object reads allowed.",
  "trademark": "Illustrative browser simulation based on Google Cloud documentation. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage, and Cloud IAM are trademarks of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google.",
  "rules": [
    {
      "id": "allow-proj-editor",
      "effect": "ALLOW",
      "subject": "group:platform-ops",
      "action": "storage.buckets.delete",
      "resource": "bucket/prod-ledger",
      "enabled": true
    },
    {
      "id": "deny-prod-delete",
      "effect": "DENY",
      "subject": "group:platform-ops",
      "action": "storage.buckets.delete",
      "resource": "bucket/prod-ledger",
      "enabled": false
    },
    {
      "id": "allow-read-ledger",
      "effect": "ALLOW",
      "subject": "group:platform-ops",
      "action": "storage.objects.get",
      "resource": "bucket/prod-ledger",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Delete prod-ledger bucket",
      "subject": "group:platform-ops",
      "action": "storage.buckets.delete",
      "resource": "bucket/prod-ledger",
      "expect": "DENY",
      "explain": "Enable the explicit Deny policy: Deny always overrides Allow in Cloud IAM."
    },
    {
      "label": "Read objects in prod-ledger bucket",
      "subject": "group:platform-ops",
      "action": "storage.objects.get",
      "resource": "bucket/prod-ledger",
      "expect": "ALLOW",
      "explain": "Targeted Deny blocks bucket deletion without breaking read operations."
    }
  ]
}
```

## Operational gotchas to watch for

- **Using labels in IAM conditions.** They are not supported. Use tags.
- **Forgetting that deny overrides allow.** An exception must be listed explicitly.
- **Conditions on unsupported services.** The binding will fail or not apply as you expect. Check the supported resource types.
- **Temporary access without expiry.** It becomes permanent by neglect. Use `request.time`.
- **No alert on `SetIamPolicy`.** Dangerous grants go unseen.
- **Locking yourself out with a wide deny.** Keep a break-glass exception and test with a small scope.

:::warning Explicit Deny always overrides every Allow binding
Even if a user inherits `roles/owner` or `roles/editor` from a folder or organization, a matching **IAM Deny policy** blocks the denied permission unconditionally. Scope deny policies carefully with **IAM Conditions** or **principal exemptions** so emergency break-glass accounts keep recovery access.
:::

:::predict A contractor needs `roles/compute.instanceAdmin.v1` on a project strictly for one weekend migration window, expiring automatically Monday at 09:00 UTC without manual cleanup. Which IAM feature enforces this?
Attach an **IAM Condition** using a temporal expression (`request.time < timestamp("2027-01-01T09:00:00Z")`) to the IAM role binding so access expires automatically at the configured timestamp.
:::

Pair **IAM Conditions** (resource name prefixes, tags, time windows) with **Cloud Audit Logs** reviews to maintain verifiable least privilege across sensitive production folders.

Document every active **IAM Deny policy** and **IAM Condition** alongside its business owner, expiration date, and exemption group so on-call responders never lose minutes guessing why an authorized admin command failed. Review temporary time-bound conditions monthly to confirm expired grants were cleaned up from policy files and Terraform state cleanly.

Always keep a documented, MFA-protected break-glass exemption group for critical IAM Deny policies so emergency responders can recover a misconfigured production project without waiting for policy edits.

Test every new IAM Condition or Deny policy against a non-production staging folder first so unexpected denial rules never interrupt live customer workloads or CI pipelines during deployment windows. Keep the exact JSON/YAML policy definitions under version control alongside pull-request approvals for auditability.

Confirm any IAM policy adjustment inside a non-production project first and save the verified policy snapshot inside your change ticket for easy rollback.

:::exam-lens What the exam tests
- Add a time-limited or resource-limited condition to a role binding.
- Explain deny first, then allow, and when deny policies are the right tool.
- Distinguish tags (security) from labels (organization and cost).
- Audit IAM changes through Admin Activity logs and Policy Analyzer.
- Layer organization policy and perimeters on top of IAM.
:::
