---
id: pca-l-3.2b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-3.2]
lang: en
title: "Audits, certifications and compliance monitoring"
summary: "How to prepare for audits on Google Cloud: industry certifications such as SOC 2, audit logging and retention, Security Command Center compliance views, policy as code, access reviews and continuous compliance monitoring."
origin: ai-draft
sources:
  - url: https://cloud.google.com/security/compliance
    title: "Google Cloud compliance resource center"
    checked: 2026-11-24
    expect: ["compliance"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview"
    checked: 2026-11-24
    expect: ["audit logs"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Organization Policy Service overview"
    checked: 2026-11-24
    expect: ["organization policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief External SOC 2 audit requests continuous evidence exports
A B2B software company must obtain a SOC 2 Type II report to sign enterprise customers. The auditor will test controls over twelve months: access management, change management, logging and monitoring, incident response, backups and vendor management. The company runs on Google Cloud, has good engineers but little process, and the CEO asks the architect what must be in place before the observation period starts and how to collect evidence without burying engineers in screenshots.
:::

## Automate compliance monitoring, attestations, and audit evidence

### Certifications and reports

- **SOC 2** reports evaluate controls related to security, availability, processing integrity, confidentiality and privacy. **Type I** looks at control design at a point in time; **Type II** tests that controls operated effectively over a period (often 6 to 12 months).
- **ISO/IEC 27001** certifies an information security management system; related standards cover cloud security (27017) and privacy in the cloud (27018).
- **PCI DSS** applies to card payment environments.
- Google publishes its own reports and certificates in the **compliance resource center** and through the **Compliance Reports Manager**; customers rely on them for the infrastructure part of their audits (the "carved-out" or inherited controls).

### Logging for audits

- **Admin Activity** audit logs are always on and record configuration changes; **Data Access** logs must be enabled for sensitive services.
- Route logs through **aggregated sinks** at the organization or folder level to a central **log bucket** with a retention period that matches the audit requirement, and **lock** the bucket so retention cannot be reduced.
- Export to BigQuery for analysis and to a SIEM for alerting.
- Restrict access to logs with IAM and log views; logs can contain personal data.

### Policy as code and continuous compliance

- **Organization policies** and **IAM** managed in Terraform, reviewed through pull requests, provide evidence of both the control and the change process.
- **Security Command Center** shows misconfigurations and compliance views mapped to standards such as CIS benchmarks and other frameworks, and tracks remediation.
- **Policy Controller** (for GKE) and **Config Validator**-style checks in pipelines stop non-compliant changes before deployment.
- Regular reports of findings and their closure show auditors that monitoring works over time.

### Common SOC 2 control areas mapped to Google Cloud

| Control area | Google Cloud evidence |
|---|---|
| Access management | Groups and IAM in code, access reviews, IAM Recommender reports, deprovisioning records |
| Change management | Pull requests, CI/CD logs, approvals in Cloud Deploy or pipeline tools, Admin Activity logs |
| Logging and monitoring | Locked log buckets, alert policies, incident tickets |
| Vulnerability management | Security Command Center findings, Artifact Registry scanning results, patch reports |
| Backup and recovery | Backup policies, restore test records |
| Encryption | Default encryption, CMEK settings, key rotation |
| Incident response | Runbooks, post-incident reviews, on-call records |

### Audit readiness

Define controls, assign owners, automate evidence collection (exports, scheduled reports), run a readiness assessment before the observation period, and fix gaps. During the period, operate controls consistently: a missed quarterly access review becomes an exception in the report.

### Vendor and subprocessor management

Auditors also check how you manage your providers. Keep a list of vendors that process customer data (including Google Cloud and any SaaS tools), their certifications or reports, the contract terms for data protection, and the date of the last review. Review the provider reports each year and note any exceptions they contain that affect your controls.

## Export immutable logs and posture findings to SIEM archives

The architect's plan:

1. **Control list** with owners, based on the SOC 2 trust services criteria the company chose (security and availability).
2. **Logging**: organization-level aggregated sink to a locked log bucket in a `security-logs` project with 400-day retention; Data Access logs on for Cloud SQL, BigQuery and Cloud Storage in production; alerts for IAM policy changes and firewall changes.

```bash
gcloud logging sinks create org-audit-sink \
  logging.googleapis.com/projects/security-logs/locations/eu/buckets/audit-locked \
  --organization=123456789012 --include-children \
  --log-filter='logName:"cloudaudit.googleapis.com"'
gcloud logging buckets update audit-locked --location=eu \
  --project=security-logs --retention-days=400 --locked
```

3. **Change management**: all infrastructure and IAM in Terraform; production deployments only through Cloud Build and Cloud Deploy with an approval by a second engineer.
4. **Access reviews**: quarterly export of group memberships and IAM bindings to BigQuery, reviewed and signed off by managers in the ticket system.
5. **Vulnerability management**: Security Command Center findings above medium severity must be fixed within 30 days; a weekly report shows open findings.
6. **Evidence collection**: scheduled queries and exports land in an evidence bucket organized by control and month, so the auditor gets links instead of screenshots.

The readiness assessment finds two gaps (no restore tests, no formal incident runbook), which are closed before the observation period begins.

### Working with the auditor

Agree early on the scope (systems, locations, trust services criteria), the sample sizes the auditor will test, and the format of evidence. Give the auditor read-only access to an evidence bucket or reports rather than to production. Keep a log of auditor requests and responses. Exceptions found during the period are better reported with a remediation than hidden; auditors look for whether issues are found and fixed.

Remember that Google Cloud shares compliance responsibility: verify inherited platform certifications while documenting your own IAM, encryption, and app-level controls.

:::predict Why should Admin Activity and Data Access audit logs be exported to a dedicated locked sink project?
Centralizing logs in a separate project with retention locks prevents compromised workload admins from altering or erasing their own trail.
:::

:::warning Avoid scrambling manually for screenshots right before annual audits
- **Starting the observation period before controls run.** Exceptions appear in the report. Do a readiness assessment first.
- **Log buckets that are not locked.** Retention could be reduced. Lock buckets that hold audit evidence.
- **Data Access logs disabled.** You cannot show who read sensitive data. Enable them where required.
- **Manual evidence screenshots.** They are slow and inconsistent. Automate exports and reports.
- **Missing a periodic control.** One skipped review becomes an exception. Schedule and track recurring controls.
- **Assuming provider reports cover everything.** They cover inherited controls only.

- **Evidence scattered across personal drives.** Auditors find gaps and requests take weeks. Keep evidence in one controlled location, organized by control and period, with access limited to the audit team.
:::

:::exam-lens Sustain continuous compliance monitoring and third-party attestations
- Know what SOC 2 (Type I and II), ISO 27001 and PCI DSS cover, and how provider reports are used.
- Design audit logging: log types, aggregated sinks, locked buckets, retention and access.
- Use policy as code, Security Command Center and pipeline checks for continuous compliance.
- Plan evidence collection and audit readiness.

Key takeaways:

- Certifications test controls over time; provider reports cover the infrastructure.
- Centralize and lock audit logs with the required retention.
- Manage policies and IAM as code to prove control and change management.
- Monitor compliance continuously with Security Command Center and pipeline checks.
- Automate evidence and run readiness assessments before audits.
- Keep a vendor register with each provider's reports, contract terms and review dates.
:::
