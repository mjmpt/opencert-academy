---
id: pca-l-3.1c
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-3.1]
lang: en
title: "Security controls: VPC Service Controls, context-aware access and audit"
summary: "How to add perimeter and context controls on Google Cloud: VPC Service Controls service perimeters and access levels, context-aware access and Chrome Enterprise Premium, organization policy and hierarchical firewall guardrails, and Cloud Audit Logs."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc-service-controls/docs/overview
    title: "VPC Service Controls overview"
    checked: 2026-11-24
    expect: ["vpc service controls"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview"
    checked: 2026-11-24
    expect: ["audit logs"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview"
    checked: 2026-11-24
    expect: ["identity-aware proxy"]
  - url: https://cloud.google.com/firewall/docs/firewall-policies-overview
    title: "Firewall policies overview"
    checked: 2026-11-24
    expect: ["firewall polic"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Data exfiltration review adds VPC Service Controls around BigQuery
A pharmaceutical company keeps clinical trial data in BigQuery and Cloud Storage. Last year, a contractor with legitimate read access copied a dataset into a personal project, and nobody noticed for weeks. The company also wants scientists to reach internal web apps from managed laptops without a VPN, but not from personal devices. The CISO asks for controls that stop data from leaving approved projects even with valid credentials, restrict access by device and context, and record every administrative and data access action.
:::

## Deploy VPC Service Controls, context-aware access, and Cloud Audit Logs

### VPC Service Controls

**VPC Service Controls** create **service perimeters** around projects and Google-managed services (BigQuery, Cloud Storage, and many others). Inside a perimeter, requests to protected services from outside are blocked, and data cannot be copied from inside to resources outside, even by a user with IAM permissions. This addresses **data exfiltration** by insiders, stolen credentials and misconfiguration.

- **Access levels** (defined in Access Context Manager) allow requests from outside the perimeter when conditions are met: corporate IP ranges, device policy, identity.
- **Ingress and egress rules** allow specific, controlled flows across the perimeter (for example a partner project may read one dataset).
- **Perimeter bridges** connect perimeters that need to share data.
- **Dry-run mode** shows what would be blocked before you enforce, which is essential to avoid breaking pipelines.

IAM decides who can do what; VPC Service Controls decides from where and to where data can move. They complement each other.

### Context-aware access

**Context-aware access** adds conditions about the request's context (device security status, location, IP, identity attributes) to access decisions:

- For web apps behind **Identity-Aware Proxy (IAP)**, access levels can require a managed, encrypted, up-to-date device.
- **Chrome Enterprise Premium** (formerly BeyondCorp Enterprise) extends zero trust access to web apps and SaaS with device signals, threat and data protection in the browser.
- Context-aware access can also apply to the Google Cloud console and APIs.

This is the zero trust model: no implicit trust for being on the corporate network; each request is evaluated on identity and context.

### Guardrails with policies

- **Organization policies**: restrict locations, disable public IPs, require OS Login, restrict public access to buckets (`storage.publicAccessPrevention`), domain-restricted sharing.
- **Hierarchical firewall policies** enforce network baselines.
- **Deny policies** in IAM block specific actions.

### Cloud Audit Logs

**Cloud Audit Logs** record:

| Log type | Records | Default |
|---|---|---|
| Admin Activity | Configuration and metadata changes | Always on, cannot be disabled |
| System Event | Google-initiated configuration changes | Always on |
| Data Access | Reads of configuration or data, and user data writes | Off by default for most services (on for BigQuery), must be enabled |
| Policy Denied | Requests denied by security policies such as VPC Service Controls | On |

Route logs with **aggregated sinks** at the organization or folder level to a central log bucket (with locked retention) or BigQuery for analysis, and to the SIEM. Restrict who can read sensitive logs.

### Security Command Center

**Security Command Center** gives a central view of misconfigurations, vulnerabilities and threats (for example public buckets, open firewall rules, suspicious API activity) across the organization, and helps prioritize fixes.

### Rolling out a perimeter safely

Introduce VPC Service Controls in steps: inventory the projects and services that hold sensitive data, list every legitimate flow in and out (pipelines, BI tools, partner access, support tools), create the perimeter in dry-run mode, read the dry-run violation logs for a few weeks, add access levels and ingress or egress rules for the legitimate flows, then enforce. Keep the perimeter definition in infrastructure as code, and review the rules each quarter so that temporary exceptions do not become permanent holes.

```oca-lab
{
  "id": "pca-l-3-1c-vpcsc-policy",
  "type": "policy",
  "evaluation": "deny-overrides",
  "title": "Enforce IAM and VPC-SC deny-overrides guardrails",
  "prompt": "Ensure analytics_sa can query approved BigQuery datasets while blocking external export to untrusted projects.",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud and gcloud are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "rules": [
    {
      "id": "allow-bq-read",
      "effect": "ALLOW",
      "subject": "analytics_sa",
      "action": "bigquery:Query",
      "resource": "prod/warehouse",
      "enabled": true
    },
    {
      "id": "allow-external-export",
      "effect": "ALLOW",
      "subject": "analytics_sa",
      "action": "bigquery:Export",
      "resource": "external/bucket",
      "enabled": true
    },
    {
      "id": "deny-vpcsc-egress",
      "effect": "DENY",
      "subject": "*",
      "action": "bigquery:Export",
      "resource": "external/bucket",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "analytics_sa runs query on prod/warehouse",
      "subject": "analytics_sa",
      "action": "bigquery:Query",
      "resource": "prod/warehouse",
      "expect": "ALLOW",
      "explain": "Approved internal query remains allowed."
    },
    {
      "label": "analytics_sa attempts export to external/bucket",
      "subject": "analytics_sa",
      "action": "bigquery:Export",
      "resource": "external/bucket",
      "expect": "DENY",
      "explain": "Enable deny-vpcsc-egress so deny-overrides blocks exfiltration outside the perimeter."
    }
  ]
}
```

## Prevent unauthorized API egress beyond trusted project perimeters

The architect's design:

1. **Perimeter** `trials-prod` containing the clinical data projects, protecting BigQuery, Cloud Storage and related services, first in dry-run mode for four weeks to find legitimate flows.
2. **Access level** `corp-managed`: requests from the corporate IP ranges or from company-managed devices with disk encryption and screen lock, evaluated by Access Context Manager.
3. **Ingress rule** allowing the analytics pipeline service account in the `trials-analytics` project to read one dataset; **egress** to outside projects denied.
4. **IAP** with context-aware access in front of internal web apps: managed laptops pass, personal devices are refused.
5. **Audit**: Data Access logs enabled for BigQuery and Cloud Storage in the perimeter projects; an aggregated sink sends all audit logs to a locked log bucket kept for six years; Policy Denied logs alert the security team.

```bash
gcloud access-context-manager perimeters dry-run create trials-prod \
  --policy=123456789 --title="Clinical trials production" \
  --resources=projects/111111111111,projects/222222222222 \
  --restricted-services=bigquery.googleapis.com,storage.googleapis.com \
  --access-levels=accessPolicies/123456789/accessLevels/corp_managed
```

After enforcement, a test copy of a dataset to a personal project fails with a VPC Service Controls violation that appears in the Policy Denied logs within a minute.

Run new VPC Service Controls perimeters in dry-run mode first to inspect legitimate cross-project API flows before enforcing hard blocks in production.

:::predict What primary threat do VPC Service Controls mitigate that standard IAM alone does not?
They prevent compromised or misused credentials from exfiltrating data from managed APIs like BigQuery or Cloud Storage to unauthorized external projects.
:::

:::warning Avoid disabling Data Access audit logs on sensitive regulated datasets
- **Enforcing perimeters without dry run.** Pipelines and integrations break. Run dry-run and review violations first.
- **Relying on IAM alone against exfiltration.** Valid users can still copy data. Add VPC Service Controls.
- **Data Access logs left off.** You cannot see who read what. Enable them for sensitive services.
- **Logs in the same project that admins control.** They can be deleted. Centralize in a locked log bucket.
- **VPN as the only access control.** Network location is not trust. Use context-aware access.
- **Too many ingress exceptions.** Each one weakens the perimeter. Keep rules specific and reviewed.

- **Perimeters that exclude support tools.** Monitoring or backup tools outside the perimeter start failing after enforcement. List them in the dry-run phase.
- **No alerting on Policy Denied logs.** Exfiltration attempts go unnoticed. Alert on violations.
:::

:::exam-lens Layer perimeter controls, device context, and immutable audit trails
- Use VPC Service Controls perimeters, access levels, ingress and egress rules and dry run to prevent exfiltration.
- Apply context-aware access with IAP and Chrome Enterprise Premium for zero trust access.
- Use organization policies, hierarchical firewall policies and deny policies as guardrails.
- Know the Cloud Audit Logs types and how to centralize and protect them.

Key takeaways:

- VPC Service Controls stop data leaving approved projects even with valid credentials.
- Context-aware access evaluates identity and device for every request.
- Policies provide guardrails independent of individual permissions.
- Audit logs (admin, system, data access, policy denied) must be enabled where needed and centralized.
- Security Command Center shows misconfigurations and threats across the organization.
- Roll out perimeters in dry-run first, list every legitimate flow, then enforce and alert on violations recorded in Policy Denied logs.
- Keep perimeter definitions in code and review exceptions every quarter.
:::
