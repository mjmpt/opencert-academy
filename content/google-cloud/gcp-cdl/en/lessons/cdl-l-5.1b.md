---
id: cdl-l-5.1b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.1]
lang: en
title: "Identity and security operations: authentication, authorization, auditing, IAM and SecOps terms"
summary: "How authentication, authorization and auditing differ, how multi-factor authentication and 2-step verification work, how IAM grants least privilege, and the security operations words posture, threat intelligence and threat response."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["IAM", "role", "principal"]
  - url: https://cloud.google.com/iam/docs/using-iam-securely
    title: "Use IAM securely (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Audit Logs", "Admin Activity"]
  - url: https://cloud.google.com/learn/what-is-zero-trust
    title: "What is zero trust security? (Google Cloud)"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
  - url: https://docs.cloud.google.com/policy-intelligence/docs/troubleshoot-access
    title: "Troubleshoot IAM permissions (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Policy Troubleshooter", "Access state", "Deny rules"]
  - url: https://cloud.google.com/sql/docs/mysql/audit-logging
    title: "Cloud SQL for MySQL audit logging (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["cloudsql.backupRuns.delete", "Admin activity"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Context-aware access"]
  - url: https://cloud.google.com/sql/docs/postgres/pg-audit
    title: "Audit for PostgreSQL using pgAudit (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["pgaudit.log", "Data Access audit logs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Three audit findings: twelve Owners, ex-contractors, missing delete trail
An external auditor reviews a software company's Google Cloud environment and issues three high-priority findings. Twelve engineers hold the broad **Owner** role on production "for convenience." Two departed contractors still retain active login credentials. Worst of all, nobody could identify who deleted a critical database backup the previous month. The CISO opens one remediation ticket covering all three pillars: **authentication**, **authorization**, and **auditing**.
:::

## Authentication, authorization, and auditing compared

| Security pillar | Core question | Google Cloud mechanism |
|---|---|---|
| **Authentication** | Who are you? | Google identity sign-in with **MFA / 2-step verification (2SV)** or FIDO2 security keys |
| **Authorization** | What are you allowed to do? | **Cloud IAM** allow/deny policies binding principals to roles on resources |
| **Auditing** | What did you actually do? | **Cloud Audit Logs** (Admin Activity, Data Access, System Event, Policy Denied) |

**Authentication** proves identity using **multi-factor authentication (MFA)** across separate factor categories (something you know, have, or are). Google refers to this as **2-step verification (2SV)**; hardware **security keys** offer the strongest defense against phishing for administrators.

**Authorization** runs through **Identity and Access Management (IAM)** using three elements: a **principal** (user, group, or service account), a **role** (collection of permissions), and a **resource** (organization, folder, project, bucket, or table). Policies set higher in the hierarchy inherit automatically downward.

| IAM role type | Example roles | Production recommendation |
|---|---|---|
| **Basic roles** | `Owner`, `Editor`, `Viewer` | Overly broad; avoid in production (reserve Owner for break-glass) |
| **Predefined roles** | `Cloud SQL Client`, `Storage Object Viewer` | Google-maintained; preferred default for least privilege |
| **Custom roles** | User-selected narrow permission list | Use only when predefined roles still grant too much |

Assign roles to **groups** rather than individual people so quarterly access reviews take minutes and offboarding revokes inherited rights instantly across projects.

### Read an IAM access decision in Policy Troubleshooter

For the hospital’s audit ticket, start in Policy Troubleshooter. Choose Manual, provide the principal, full resource name and permission, then choose Check access. The two official screenshots below show different training examples from Google. Follow each to see how to record the decision and the rule behind it.

```oca-walkthrough
{
  "id": "cdl-l-5-1b-iam-troubleshooter",
  "mode": "screen",
  "platform": "Google Cloud console: Policy Troubleshooter",
  "title": "Read an IAM access decision in Policy Troubleshooter",
  "trademark": "Google supplied these captures, reproduced unaltered under its educational screenshot guidance. The highlight is rendered separately. Google Cloud is a trademark of Google LLC.",
  "steps": [
    {
      "label": "Open Tell me more",
      "img": "/static/course/gcp-cdl/iam-access-state.webp",
      "alt": "Open Tell me more",
      "hotspots": [
        {
          "x": 78.68217054,
          "y": 58.68544601,
          "w": 12.1124031,
          "h": 15.02347418
        }
      ],
      "note": "The principal access boundary prohibits access in this example. The green Deny evaluation shows that deny policies did not block the request. The final Outcome still says Cannot access."
    },
    {
      "label": "Open See deny rule for the first row",
      "img": "/static/course/gcp-cdl/iam-deny-rules.webp",
      "alt": "Open See deny rule for the first row",
      "hotspots": [
        {
          "x": 81.96125908,
          "y": 48.97435897,
          "w": 12.34866828,
          "h": 6.92307692
        }
      ],
      "note": "This separate example shows an explicit deny in the first row. Open the corresponding rule to check the principal and permission. An Unknown row means you lack evidence to assess that rule."
    }
  ]
}
```

Record the principal, resource, permission, and timestamp in the ticket. For the backup investigation, separately confirm what actually happened in Cloud Audit Logs. In Logs Explorer, filter for the documented Cloud SQL backup deletion method shown below. This is a read-only query.

```text
log_id("cloudaudit.googleapis.com/activity")
protoPayload.methodName="cloudsql.backupRuns.delete"
```

Google supplied these captures, reproduced unaltered under its educational screenshot guidance. The highlight is rendered separately. ([Google Policy Troubleshooter documentation](https://docs.cloud.google.com/policy-intelligence/docs/troubleshoot-access), [Google screenshot guidance](https://about.google/brand-resource-center/guidance/)).

## Cloud Audit Logs, zero trust, and core SecOps terms

**Cloud Audit Logs** create immutable visibility inside Cloud Logging:

- **Admin Activity logs**: configuration changes and IAM policy edits (always enabled, zero extra config).
- **Data Access logs**: reads and writes for supported services and methods. They are enabled by default for BigQuery. Most other services require explicit enablement.
- **System Event logs**: automated Google maintenance actions (such as VM live migration).
- **Policy Denied logs**: requests blocked by IAM deny rules or Organization Policies.

**Zero trust** uses identity and context for access decisions. **Identity-Aware Proxy (IAP)** authorizes access to protected applications and can apply configured context-aware policies.

Three **SecOps** terms round out executive vocabulary: **security posture** (overall strength of configurations and risks, tracked via **Security Command Center**), **threat intelligence** (actionable attacker TTPs and IOCs), and **threat response** (coordinated investigation, containment, eradication, recovery, and lessons learned).

## Group-based IAM hygiene and service-account discipline

Managing cloud access individually collapses once headcount grows beyond a dozen engineers. Always grant **Cloud IAM roles** to **groups** synced with your corporate identity provider rather than individual email addresses:

- **Faster onboarding**: adding a new hire to `group:eng-prod-viewers` assigns the exact approved baseline across every relevant project immediately.
- **Safer role transfers**: moving an engineer between teams swaps group membership cleanly, preventing slow **privilege creep** across old folders.
- **Reliable offboarding**: disabling the single corporate identity account revokes console login, CLI tokens, and group-inherited permissions everywhere when the identity and group changes have propagated.
- **Effortless access reviews**: managers confirm group membership once per quarter instead of auditing hundreds of scattered project-level IAM lines.

Non-human **service accounts** deserve equal care. Assign each application, Cloud Run service, or Dataflow job its own dedicated least-privilege service account rather than reusing the broad default compute service account. Prefer short-lived workload identity federation tokens over downloading long-lived JSON private key files to developer laptops or CI servers.

## Leveraging Cloud Audit Logs for rapid investigations

When incidents or compliance audits occur, **Cloud Audit Logs** eliminate guesswork:

- **Admin Activity logs** stay enabled permanently at zero additional configuration, capturing VM creations, IAM policy edits, firewall modifications, and backup deletions.
- **Data Access logs** cover service operations such as reading Cloud Storage objects, subject to the service’s configuration. For PostgreSQL statements on Cloud SQL, configure pgAudit and enable the required Data Access log category. The service’s administrative audit log does not list every SQL query.
- **Policy Denied logs** spotlight misconfigured scripts or potential lateral-movement probes hitting **IAM deny policies** or **VPC Service Controls**.
- **System Event logs** clarify when Google performed routine infrastructure maintenance, helping SREs separate provider events from customer changes during root-cause reviews.

## Zero trust with BeyondCorp and Identity-Aware Proxy

When IAP protects the hospital’s HTTP application, it checks who is requesting access and evaluates the IAM policy for that application. Device and location requirements come from configured context-aware access levels. Configure the application and its network so users must pass through the intended access path.

## Turning posture metrics into board-level visibility

Tracking three simple monthly identity metrics keeps IAM hygiene visible to executives: count of active **basic role (`Owner`/`Editor`) bindings** in production (target: zero outside break-glass), **percentage of human accounts protected by 2SV/security keys** (target: 100%), and **days required to revoke departed contractor access** (target: zero). Pair those numbers with quarterly **Security Command Center** posture snapshots so improvements stay measurable and defensible year after year.

When designing **incident readiness**, ensure at least two senior engineers rehearse querying **Cloud Audit Logs** (`Admin Activity`, `Data Access`, `Policy Denied`) under realistic time pressure. Being able to answer "who modified this IAM binding, from which IP, and when?" inside five minutes gives the team useful audit evidence for the incident ticket.

Reinforce technical IAM policies with regular **phishing-resistant authentication campaigns** and clear break-glass testing twice per year. When every engineer uses short-lived credentials, predefined group roles, and centralized **Cloud Audit Logs**, both security posture and day-to-day operational confidence rise together cleanly across production and non-production folders alike. Clear accountability keeps audits brief and protects sensitive customer data continuously.

## Closing all three audit findings

```text
Finding 1 (12 Owners on prod):
  Remove individual roles/owner bindings
  Bind group:eng-prod-viewers -> roles/cloudsql.viewer
  Bind group:eng-oncall       -> narrow predefined Cloud SQL/Run ops roles
  Keep 1 break-glass Owner account locked behind FIDO2 security keys + alert

Finding 2 (Ex-contractors active):
  Disable departed accounts immediately; link HR offboarding to group removal
  Enforce 2-step verification organization-wide

Finding 3 (Missing backup deletion trail):
  Query Admin Activity logs -> principal, IP, and timestamp found in < 2 minutes
  Enable Data Access audit logs on production databases + quarterly access review
```

The [Cloud SQL Viewer role](https://docs.cloud.google.com/iam/docs/roles-permissions/cloudsql) lets the group inspect instance configuration. It includes neither `cloudsql.instances.connect` nor `cloudsql.instances.login`. Approve database connectivity, sign-in, and SQL privileges separately.

:::predict An engineer argues "Authentication passed with 2SV, so why did Cloud SQL reject my delete request?"
**Authentication** only verified *who* signed in; **authorization (Cloud IAM)** rejected the action because the principal lacked the required delete role under **least privilege**.
:::

:::warning Avoid assigning basic roles or individual IAM bindings in production
Granting `Owner` or `Editor` directly to individuals breeds orphaned privileges and audit failures. Bind **predefined or custom roles** strictly to **groups**, enforce **2SV**, and enable **Data Access logs** on regulated data stores.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-5.1b
Distinguish **authentication**, **authorization**, and **auditing**. Identify **IAM principals, roles (basic, predefined, custom), and resources**, explain **least privilege** and **zero trust (BeyondCorp / IAP)**, and recall the four **Cloud Audit Log** types plus **posture**, **threat intelligence**, and **threat response**.
:::
