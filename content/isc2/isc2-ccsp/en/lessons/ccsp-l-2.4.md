---
id: ccsp-l-2.4
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-2.4]
lang: en
title: "Data discovery: structured, unstructured and semi-structured data"
summary: "How to find sensitive data across cloud environments: discovery approaches for structured, semi-structured and unstructured data, metadata and content analysis, data location awareness, and using discovery results."
origin: ai-draft
sources:
  - url: https://cloudsecurityalliance.org/research/guidance
    title: "CSA Security Guidance"
    checked: 2026-11-24
    expect: ["security guidance"]
  - url: https://csrc.nist.gov/pubs/sp/800/122/final
    title: "NIST SP 800-122, Guide to Protecting the Confidentiality of PII"
    checked: 2026-11-24
    expect: ["personally identifiable information"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
After an acquisition, a healthcare company inherits 40 cloud accounts, 900 storage buckets, 120 databases and three SaaS file-sharing tenants. Nobody knows where patient data is. The privacy officer must report to the regulator within 90 days which systems hold health information, and the CISO wants to apply controls only where they are needed. The cloud security lead must run data discovery across the estate.
:::

## What you need to know

### Why discovery comes first

Classification, encryption, access control, retention and breach response all depend on knowing where sensitive data is. Discovery finds it, measures how much there is, and shows where it is stored and who can access it. In the cloud, data spreads quickly: new buckets, exports, backups, notebooks and SaaS shares appear every day, so discovery must be continuous.

### Types of data

| Type | Description | Examples | Discovery approach |
|---|---|---|---|
| Structured | Fixed schema, rows and columns | Relational databases, data warehouses | Schema and column name analysis, sampling of values, pattern matching |
| Semi-structured | Self-describing but flexible structure | JSON, XML, logs, NoSQL documents, Parquet | Parse keys and values, pattern matching on fields |
| Unstructured | No predefined model | Documents, emails, images, audio, free text | Content inspection, OCR for images, ML classifiers |

Semi-structured data is common in cloud logs and event streams and often holds personal data in unexpected fields.

### Discovery methods

- **Metadata-based**: look at names, labels, tags, owners, schema and file types. Fast but misses mislabeled data.
- **Content-based**: inspect actual content with patterns (regular expressions with validation), dictionaries and keywords, and **ML classifiers** for documents. More accurate, more costly.
- **Label-based**: use existing classification labels applied by users or tools.
- **Sampling**: inspect a sample of rows or files to estimate content, then scan fully where risk is high.

Cloud-native discovery services and data security posture management tools connect to storage, databases and SaaS through APIs, produce **data profiles** (types of sensitive data, volumes, risk scores) and map access paths.

### Data location

Discovery also records **where** data is: account, service, region and country. This answers residency questions, reveals copies in unexpected regions, and feeds the data map. Location matters for legal jurisdiction, transfer rules and incident notification.

### Handling discovery results

Results feed the next steps: confirm and apply classification labels, move or delete data in the wrong place, tighten access, encrypt with appropriate keys, set retention, and add the stores to monitoring. Track findings to closure like vulnerabilities.

### Discovery in SaaS and collaboration tools

SaaS file-sharing and collaboration platforms are often the largest source of unmanaged sensitive data: spreadsheets exported from systems, documents shared with external guests, files in personal workspaces. Use the SaaS provider's own discovery and DLP features or a cloud access security broker that connects through APIs. Look not only for sensitive content but for risky sharing: public links, sharing with personal email addresses, and files owned by people who have left the company. Coordinate with legal and HR before scanning employee content, because discovery touches personal data and may be subject to works council or privacy rules.

### Reporting discovery to leadership

Present discovery results as risk, not as counts: how much sensitive data is in unapproved places, how much is exposed externally, how much has no owner, and how these numbers change month by month.

## How it works in practice

The lead's 90-day plan:

1. **Inventory** (weeks 1 to 2): list all accounts, buckets, databases and SaaS tenants with owners through cloud APIs and the SaaS admin consoles.
2. **Metadata scan** (weeks 2 to 3): flag stores with names or tags suggesting health data ("patients", "claims", "lab"), and all stores without owner tags.
3. **Content scan** (weeks 3 to 8): cloud-native discovery profiles for databases and buckets; content inspection for unstructured files with patterns for patient IDs, insurance numbers and diagnosis codes; OCR for scanned referral letters.
4. **Results**:

| Finding | Count | Action |
|---|---|---|
| Databases with patient data | 18 | Classify Restricted, CMEK, access review |
| Buckets with patient documents | 41 (6 publicly shared links) | Remove public links, move to approved account |
| Log streams containing patient IDs | 9 | Mask at source, purge old logs |
| SaaS folders shared externally with health data | 230 | Review with owners, revoke unneeded shares |
| Copies in a non-approved region | 3 | Migrate and delete |

5. **Continuous discovery**: weekly scans of new stores, alerts on new sensitive data in unapproved locations, quarterly reporting to the privacy officer.

The regulator report lists the 18 databases, 41 buckets and SaaS locations with their controls and the remediation completed.

### Accuracy and cost

Content scanning large estates costs money and time. Prioritize by risk: scan stores with broad access, external sharing, or no owner first; sample large, low-risk stores; and fully scan stores that contain confirmed sensitive data. Measure false positives and tune patterns, especially for identifiers that look like other numbers.

### Worked example: narrow a customer data extract

A billing team requests a weekly file to reconcile failed payments. The request names the reconciliation purpose but initially asks for the complete customer profile. The privacy lead compares each requested field with that purpose. A transaction reference, amount, timestamp, and status may support reconciliation. A home address, birth date, and support notes do not help resolve the payment state. Removing them lowers exposure while preserving the task.

The lead then checks the destination. A shared folder with broad departmental access is not suitable merely because it is convenient. The file should go to a restricted location where the billing team has named access, and the transfer should use the organization’s approved protection. If a partner receives the file, the agreement and documented instructions must identify permitted use, onward sharing, deletion, and incident reporting. A technical control cannot repair an unclear purpose or an unauthorized recipient.

Before enabling the recurring export, assign an owner and expiration or review date. The owner confirms that the fields remain necessary when the reconciliation process changes. Access logs and a sample export provide evidence that the actual output matches the approved design. If a new field is added, the team repeats the review instead of assuming the old decision covers it. This joins data minimization, access control, and lifecycle governance in one routine workflow.

:::predict A support export contains customer names, account identifiers, and a free-text field; what should the privacy lead require before the export is shared?
The lead should classify each field, confirm the recipient and purpose, remove fields that are not needed, and use an approved protected transfer with a defined retention period. The free-text field needs particular review because staff may have entered sensitive details that the schema does not identify. Record the decision and verify that access ends when the business need ends.
:::

:::warning Common pitfalls
- **Relying on names and tags only.** Sensitive data hides in "temp" and "export" buckets. Inspect content.
- **Ignoring semi-structured logs.** Personal data in logs spreads widely. Scan log stores.
- **One-time discovery.** New data appears daily. Make discovery continuous.
- **Not recording location.** Residency questions remain unanswered. Capture region and country.
- **Findings without owners.** Nobody fixes them. Assign owners and track closure.
- **Scanning everything at full depth.** Costs explode. Prioritize by risk and sample.

- **Scanning without legal review.** Inspecting employee mailboxes or files may need legal basis and consultation. Agree the scope with legal and HR first.
- **Discovery tools with broad write access.** A compromised scanner could change or delete data. Give discovery read-only access.

- **Ignoring backups and snapshots.** They hold copies of sensitive data that discovery of live stores misses. Include them in scope or rely on their expiry.
:::

:::exam-lens Exam focus
- Distinguish structured, semi-structured and unstructured data and their discovery approaches.
- Use metadata, content, label and sampling methods appropriately.
- Record data location for residency and jurisdiction.
- Turn discovery findings into classification, protection and remediation.
:::

## Summary

- Discovery tells you where sensitive data is before you protect it.
- Structured, semi-structured and unstructured data need different techniques.
- Combine metadata and content inspection, and prioritize by risk.
- Record where data is located.
- Run discovery continuously and track findings to closure.
- Include SaaS and collaboration tools in discovery, look for risky sharing as well as sensitive content, and report results to leadership as risk trends rather than raw counts.
