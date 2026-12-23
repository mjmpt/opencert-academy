---
id: sp8-l-3.3
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-3.3]
lang: en
title: "Protecting data: states, classifications, protection methods, roles, handling and life cycle"
summary: "How to classify data, which method protects it in each state, who is responsible for it, and how compliance shapes handling and disposal."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/122/final
    title: "SP 800-122, Guide to Protecting the Confidentiality of PII (NIST)"
    checked: 2026-11-24
    expect: ["personally identifiable information"]
  - url: https://csrc.nist.gov/pubs/sp/800/60/v1/r1/final
    title: "SP 800-60 Vol. 1 Rev. 1, Mapping Types of Information and Information Systems to Security Categories (NIST)"
    checked: 2026-11-24
    expect: ["categoriz"]
  - url: https://csrc.nist.gov/pubs/sp/800/88/r2/final
    title: "SP 800-88 Rev. 2, Guidelines for Media Sanitization (NIST)"
    checked: 2026-11-24
    expect: ["sanitization"]
  - url: https://learn.microsoft.com/en-us/purview/dlp-learn-about-dlp
    title: "Learn about data loss prevention (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["data loss prevention"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Passport scans discovered across nine locations
A European travel agency with a satellite office in Brazil investigates a privacy complaint after a customer's passport scan appeared inside a support ticket accessible to an overseas contractor. During triage, the data protection officer (DPO) discovers 18,400 passport images scattered across email attachments, shared network drives, CRM notes, and local spreadsheets on sales laptops. Nobody can name the business owner, confirm retention limits, or prove how decommissioned laptop SSDs are wiped. The DPO gives IT security six weeks to establish end-to-end data protection controls.
:::

## Data types, classification labels, and sovereignty

Security controls begin with knowing what data exists and how much harm its disclosure causes:

- **Regulated data**: governed by statutes or industry mandates (privacy laws, health records, payment card data).
- **Personally identifiable information (PII)**: information that identifies an individual directly or when combined with other fields. **NIST SP 800-122** provides methodology for assessing PII confidentiality impact.
- **Trade secrets and intellectual property**: proprietary designs, formulas, pricing models, and source code.
- **Legal and financial records**: executed contracts, tax filings, and M&A documentation.
- **Human-readable vs. non-human-readable**: documents and PDFs alongside binary exports, telemetry, and encoded blobs. DLP tools must inspect both.

**Classification** applies standardized handling labels such as **Public**, **Internal / Private**, **Sensitive**, **Confidential**, **Restricted**, and **Critical** (essential to business continuity). **NIST SP 800-60** shows how mapping information types to CIA impact levels anchors downstream control selection. Keep handling rules crisp per label so staff know where to store files, how to transmit them, when to delete them, and whether printing is permitted.

**Data sovereignty** means stored records fall under the jurisdiction and laws of the country hosting them. **Geolocation restrictions** enforce regional residency and block unauthorized cross-border access, preventing overseas support staff from viewing restricted EU passport scans.

## Protecting data across all three states

| Data state | Where it resides | Primary technical controls |
|---|---|---|
| At rest | Disks, databases, object stores, backups | Full-disk encryption, TDE, file encryption, IAM least privilege |
| In transit | LANs, WANs, internet links, APIs | TLS 1.3, IPsec tunnels, SSH, SFTP |
| In use | System RAM, CPU registers, UI displays | Role-based access control, memory isolation, **secure enclaves**, UI masking |

Additional transformation techniques reduce exposure without breaking business workflows: **masking** hides characters on screen (such as displaying `P*****421` to support staff), **tokenization** replaces sensitive strings with random tokens mapped inside an isolated vault, **hashing** confirms integrity, **obfuscation** obscures readability, and **segmentation** keeps high-sensitivity records isolated from general user subnets.

## Governance roles, DLP, and lifecycle sanitization

Clear ownership prevents orphaned copies of sensitive records:

- **Data owner**: senior business leader accountable for classifying the dataset and approving retention or access policies.
- **Data controller**: legal entity determining why and how personal data is processed (privacy law role).
- **Data processor**: external vendor handling personal data on the controller's instructions (for example, a SaaS CRM provider operating under a data processing agreement).
- **Data custodian / steward**: technical team implementing encryption, backups, permissions, and sanitization day to day.

**Data loss prevention (DLP)** discovers sensitive patterns across email, endpoints, cloud drives, and network egress, enforcing warn, block, or audit actions. Modern platforms such as **Microsoft Purview DLP** classify sensitive information types (like passport numbers) and apply automated policy enforcement across collaboration tools.

Every dataset follows a lifecycle: **create, store, use, share, archive, destroy**. When hardware or storage media reaches end of life, simple file deletion leaves recoverable data intact. **NIST SP 800-88 Rev. 2** defines three formal **media sanitization** tiers:

- **Clear**: logical overwrite across all addressable storage locations to stop simple software recovery.
- **Purge**: renders data infeasible to recover even using advanced laboratory techniques (for example, cryptographic erase on self-encrypting SSDs or dedicated ATA/NVMe sanitize commands).
- **Destroy**: physically eliminates reuse through shredding, pulverizing, disintegrating, or incineration.

Always retain a signed **certificate of sanitization** documenting asset serial numbers, method, date, and operator for audit evidence.

## Operationalizing classification, handling rules, and DLP tuning

Employees ignore dense 40-page data classification manuals. Effective governance translates every label into a compact, actionable one-page matrix specifying six items: **approved storage**, **internal/external sharing**, **transmission channel**, **printing rules**, **retention duration**, and **disposal tier**. For example, the travel agency's **Restricted** label permits storage solely inside the EU CRM vault, blocks external email attachments via DLP, masks digits inside support views, prohibits printing, triggers automated deletion 90 days after trip completion, and requires cryptographic purge or physical shredding at decommissioning.

Technical **DLP** deployments succeed best when phased carefully:

1. **Audit (monitor-only) mode**: run pattern detectors (regexes, checksum validators, exact-data matching, ML classifiers) silently for two to four weeks to locate unexpected repositories and tune false positives without disrupting employees.
2. **User coaching / warn mode**: display pop-up policy tips explaining why a file violates policy while allowing business-justified overrides with a logged reason.
3. **Hard block mode**: enforce automatic blocking once accuracy is verified, focusing first on high-severity external egress channels such as outbound email, personal cloud uploads, and removable USB drives.

Pairing automated **sensitivity labels** with DLP rules also solves the **data sprawl** problem discovered during audits: even when a manager exports a report out of a database into a spreadsheet, the embedded label travels with the file, allowing endpoints and mail gateways to keep protecting it.

## Navigating cross-border sovereignty and vendor contracts

When regulated customer data crosses borders (for example, EU resident passport scans viewed by support engineers in Brazil or the United States), compliance relies on **data residency controls**, **contractual data processing agreements (DPAs)**, and **least-privilege regional access groups**. Confirm where primary databases, **replicas, logs, and offsite backups** physically reside; forgetting backup regions is one of the most common hidden sovereignty violations. Restrict support consoles using conditional access and **role-based field masking** so international agents verify only the exact non-sensitive fields required to close a ticket.

:::predict A travel agency retires 30 encrypted SSD laptops containing old customer exports. Formatting the drives with a quick format is proposed. Which NIST SP 800-88 tier is actually appropriate?
**Purge** (such as verified cryptographic erase of the media encryption key plus firmware sanitization) or **Destroy** (physical shredding). A quick format leaves underlying flash blocks intact and recoverable. Keep a certificate of sanitization for every retired serial number.
:::

## Executing the travel agency's six-week remediation

```text
Week 1  Discovery: run DLP scan across mail, shares, CRM exports, endpoints.
        Result: 18,400 passport records spread across 9 repositories.
Week 2  Classification & roles: label passports "Restricted".
        Owner: Head of Customer Ops. Custodian: CRM engineering team.
Week 3  Consolidation: centralize copies inside EU-region CRM vault;
        delete unauthorized duplicates after owner approval.
Week 4  Controls: block external email egress of passport numbers via DLP;
        mask numbers in support UI; geo-block contractor access outside EU/BR.
Week 5  Retention: auto-purge passport images 90 days post-trip (POL-DP-7).
Week 6  Disposal: cryptographic erase (Purge) on retired SSDs; archive certificates.
```

Each data state now has explicit coverage: encryption and access control at rest inside the EU vault, TLS 1.3 in transit, and masked UI fields in use.

:::warning Labels without enforcement fail audits
Applying a "Confidential" stamp means little if employees can still email unencrypted exports externally or store copies on local desktops. Pair every classification label with automated **DLP rules**, concise handling tables, retention schedules, and documented ownership.
:::

:::exam-lens What SY0-801 tests on sp8-3.3
Match protection methods to **at rest**, **in transit**, and **in use**. Distinguish **data owner**, **controller**, **processor**, and **custodian** inside privacy scenarios. Differentiate **masking** from **tokenization**, understand **sovereignty/geolocation** limits, and select **clear**, **purge**, or **destroy** under **NIST SP 800-88**.
:::
