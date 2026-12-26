---
id: ncpus-l-3.3
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-3.3]
lang: en
title: "Use Data Lens for analytics and monitoring"
summary: "Use Nutanix Data Lens to illuminate dark data, analyze data age and access patterns, optimize tiering, track risk trends, and generate custom compliance reports."
scenario: "Storage costs on primary flash are rising rapidly across four regional datacenters. Leadership asks you to use Nutanix Data Lens to identify cold dark data, monitor access trends across Files and Objects, and schedule automated reports for IT and security teams."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/data-lens
    title: "Nutanix Data Lens"
    checked: 2026-12-18
    expect: ["data age analytics", "tier off warm and cold data into compatible nutanix objects", "actionable audit trails"]
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS) datasheet"
    checked: 2026-12-18
    expect: ["nutanix unified storage (nus) is a software-defined data services platform", "consolidates file, object, and block storage", "nus is priced per tib of usable capacity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Your company manages petabytes of unstructured data spread across on-premises Nutanix Files shares, Nutanix Objects stores, and public cloud S3 buckets. Operations teams know total terabytes consumed, but they cannot tell which folders hold active business files versus forgotten project archives from five years ago. Before approving a new flash cluster purchase, the CIO assigns you to onboard the environment into Nutanix Data Lens, analyze data age and access patterns, recommend smart tiering policies, visualize risk score trends, and automate recurring reports for compliance and storage leadership.
:::

## What you need to know

### Illuminating dark data across environments

Traditional storage consoles report basic aggregate metrics like total space used and free capacity, leaving most unstructured files "dark." **Nutanix Data Lens** analyzes metadata and access events to reveal how data is actually distributed, who touches it, and how fast it grows.

Depending on your deployment model:

- **Data Lens (SaaS):** Monitors Nutanix Files, Nutanix Objects, and Amazon S3 across on-premises, edge, and public cloud from a single view managed by Nutanix.
- **Data Lens (On-Premises):** Monitors Nutanix Files and Nutanix Objects entirely inside your datacenter for strict data residency or dark-site environments. All analytics metadata stays on-premises.

### Data age analytics and smart tiering

One of the highest-value monitoring capabilities in Data Lens is **data age analytics**. It categorizes unstructured data into **hot**, **warm**, and **cold** buckets based on last access time:

- **Hot data:** Recently accessed, active files that belong on primary high-performance flash.
- **Warm data:** Moderately inactive files suitable for scheduled review or lower-cost storage tiers.
- **Cold data:** Untouched historical files consuming valuable flash capacity. Data Lens guides **smart tiering** policies to move warm and cold data off to compatible targets such as **Nutanix Objects**, **AWS S3**, **Wasabi**, or **Azure Blob** storage.

Tiering reduces primary storage pressure and improves cost efficiency while keeping files accessible to applications and end users.

### Access patterns, file distribution, and capacity growth

Data Lens goes beyond simple age histograms to give administrators clear operational insight:

- **Access pattern analysis:** Identifies who accesses specific shares or buckets, how frequently, and whether usage spikes indicate abnormal automation or data hoarding.
- **File distribution insights:** Visualizes file counts, file types (for example, media, documents, backups, logs), and file size ranges across storage tiers.
- **Capacity and growth tracking:** Tracks historical consumption trends so capacity planners can forecast expansion accurately rather than guessing from one-day spikes.

### Risk score trends and permissions visibility

For security monitoring, Data Lens calculates **relative risk scores** and tracks trends over time. Administrators can drill into permissions visualization views to spot shares with broad access, dormant users retaining sensitive access, or sudden jumps in anomalous read/write patterns.

### Automated reporting and SOC integration

Stakeholders rarely log in to a storage portal every morning. Data Lens supports **automated and customizable reporting** delivered on your schedule, plus integration with external SOC platforms such as **CrowdStrike Falcon NGSIEM**. Automated reports help demonstrate compliance with **GDPR, HIPAA, and SOX** by documenting access trends, permission changes, and data lifecycle actions consistently.

| Data Lens analytics feature | Question it answers | Primary stakeholder |
|---|---|---|
| Data age analytics | How much primary flash holds cold, untouched data? | Storage / capacity planners |
| Smart tiering recommendations | Which shares should offload warm/cold data to S3? | Infrastructure architects |
| File distribution & types | What file categories and sizes drive growth? | Operations & app owners |
| Access pattern analysis | Who accesses sensitive data, and how often? | Security / data governance |
| Relative risk score trends | Are our share permissions getting safer or riskier? | CISO / compliance teams |
| Automated reports & NGSIEM | Can we prove continuous monitoring for audits? | Auditors & SOC analysts |

## How it works in practice

To deliver the CIO's analytics review and reclaim wasted flash capacity, follow these steps:

1. **Choose and confirm the Data Lens deployment model:** Verify whether SaaS or on-premises meets your organization's data residency and dark-site policies. Confirm all target Files and Objects clusters are connected and reporting telemetry.
2. **Allow initial metadata scan and baseline:** Let Data Lens collect baseline access events, permissions, and file metadata across the targeted shares and buckets.
3. **Run data age analytics:** Open the data age dashboard to break down capacity into hot, warm, and cold percentages per share and per datacenter. Flag large cold datasets (for example, files untouched for more than 180 or 365 days).
4. **Inspect file distribution and duplicates:** Review top file extensions and size buckets. Identify uncompressed log dumps, obsolete ISO libraries, or temporary project exports owned by departed staff.
5. **Model smart tiering savings:** Evaluate how much primary flash can be reclaimed by tiering warm and cold data to Nutanix Objects, AWS S3, Wasabi, or Azure Blob. Note that tiered NUS capacity still requires licensing on the primary source cluster.
6. **Review risk scores and permissions:** Check the relative risk score trendline and highlight any shares with excessive open permissions or sudden access-pattern anomalies.
7. **Configure automated reports:** Create a monthly executive capacity summary for IT leadership, a weekly anomaly/risk digest for security, and compliance-ready audit trail exports for auditors. Forward critical security events to your SOC tool if integrated.
8. **Track results after tiering:** Re-check dashboards 30 days after applying tiering policies to measure reclaimed primary flash, verify user access remains healthy, and update capacity forecasts.

:::predict Four regional sites show that one share’s reported cold-data percentage doubled after its access-event collection stopped for three days. Should the operator recommend tiering that share based on this report?
No. Restore or verify event collection and rerun the analysis over a comparable period before recommending placement. The collection gap makes the apparent age increase unreliable. Keep the share’s current policy until the owner reviews complete data and confirms a tiering candidate.
:::

:::warning Common pitfalls
- **Using SaaS Data Lens for restricted dark sites.** Environments barred from cloud telemetry must use the self-managed on-premises Data Lens deployment.
- **Confusing Data Lens visibility with automatic deletion.** Data Lens identifies cold data and drives tiering/reporting policies; review retention rules with legal and data owners before deleting files.
- **Ignoring permission hygiene during capacity reviews.** Reclaiming disk space without reviewing broad share permissions leaves sensitive data exposed.
- **Expecting Data Lens on-premises to monitor native AWS S3 buckets.** Note that Data Lens SaaS supports Nutanix Files, Objects, and Amazon S3, while Data Lens on-premises covers Files and Objects deployed in your datacenter.
- **Running one-time reports instead of scheduling trends.** Point-in-time exports miss gradual risk drift and accelerating growth patterns.
:::

:::exam-lens Exam focus
- Explain how Data Lens illuminates "dark data" using access patterns, file distribution, and capacity growth tracking.
- Describe data age analytics (hot, warm, cold) and smart tiering to Nutanix Objects, AWS S3, Wasabi, and Azure Blob.
- Contrast supported data sources and metadata locations between Data Lens SaaS and Data Lens on-premises.
- Identify relative risk score trends, permissions visualization, and automated customizable reporting (including SOC integration such as CrowdStrike Falcon NGSIEM).
- Recall compliance frameworks commonly supported by Data Lens auditing and reporting (GDPR, HIPAA, SOX).
:::

### Turn analytics into an operating decision

In the regional review, a large cold-data number should begin a conversation with the data owner. It does not authorize removal or prove that a share can be moved without impact. Establish the report window, source coverage, and whether access events are complete for each location. A gap in telemetry can make active data appear old. Check collection status before comparing sites or presenting percentages to leadership. Keep the report’s scope next to every chart so that readers do not mistake partial coverage for a complete estate view.

Competing explanations matter when access changes. A sharp rise may be a new application, a scheduled scan, a migration, or an unusual user workflow. Use the timeline, affected shares, account details, and file distribution to test each explanation. If a scheduled process accounts for the spike, document the owner and expected pattern. If only a few sensitive folders show new access from an unfamiliar identity, route it to security and preserve the audit details. A total-access graph cannot distinguish a valid bulk job from a targeted event.

Risk score trends also need context. A higher relative score can reflect broad permissions, changes in access patterns, or a change in monitored scope. Compare the underlying permission view and trend interval before claiming that controls weakened. Record what changed, who owns the affected share, and which remediation has approval. After a permission correction, schedule a later report to confirm the trend rather than treating the change ticket as proof of sustained improvement.

Tiering analysis should connect capacity estimates with user experience and policy. Model expected reclaimed primary capacity, identify the compatible target, and confirm recall expectations. Keep legal retention rules and source-cluster licensing in the decision record. Once a policy is applied, compare actual reclaimed capacity with the estimate, review access failures, and check whether new data growth erased the gain. Reports should show assumptions and dates so the next review can reproduce the conclusion.

Automated reporting works when each audience receives evidence they can act on. Storage leaders need growth, usable capacity, and tiering outcomes. Security needs relevant access and permission changes. Auditors need defined periods and traceable records. Set report schedules and recipients through the approved administrative process, then verify delivery and scope. A dashboard that nobody receives does not create an operational control.

## Summary

Nutanix Data Lens transforms unstructured storage monitoring from raw capacity totals into actionable analytics and governance. By classifying hot, warm, and cold data with data age analytics, teams can target smart tiering policies toward Nutanix Objects or public cloud tiers and reclaim expensive primary flash. Access pattern analysis, file distribution charts, relative risk score trends, and automated compliance reporting give IT operations, security teams, and auditors continuous visibility across Nutanix Unified Storage.
