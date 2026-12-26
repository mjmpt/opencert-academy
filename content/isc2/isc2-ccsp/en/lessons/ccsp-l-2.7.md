---
id: ccsp-l-2.7
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-2.7]
lang: en
title: "Data retention, deletion, archiving and legal hold"
summary: "How to plan and implement data retention policies in the cloud, deletion procedures and mechanisms including cryptographic erase, archiving procedures and retrievability, and legal hold."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
    title: "NIST SP 800-88 Rev. 1, Guidelines for Media Sanitization"
    checked: 2026-11-24
    expect: ["sanitization"]
  - url: https://csrc.nist.gov/glossary/term/cryptographic_erase
    title: "Cryptographic erase (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["cryptographic erase"]
  - url: https://commission.europa.eu/law/law-topic/data-protection_en
    title: "Data protection (European Commission)"
    checked: 2026-11-24
    expect: ["data protection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A telecom company keeps call records, customer contracts, support recordings and marketing data in several cloud services. Some records are kept forever "just in case", others are deleted after 30 days although tax law requires seven years, and when litigation started last year, the legal team discovered that support recordings had already been deleted by an automatic rule. The new data governance lead asks the cloud security manager to design retention, deletion, archiving and legal hold properly.
:::

## What you need to know

### Retention policies

A **retention policy** states, per data category, how long data is kept, why (legal, regulatory, contractual or business reason), where, in what form, and who owns it. It balances two pressures:

- **Keep long enough**: laws and regulations (tax, financial, telecom, health), contracts, litigation risk, business needs.
- **Do not keep longer than needed**: privacy principles such as storage limitation in the GDPR, breach impact, storage cost.

A **retention schedule** lists categories with periods and triggers ("7 years after contract end", "30 days after call").

### Deletion procedures and mechanisms

- **Logical deletion** removes data from the application view; copies may remain in backups, replicas and logs.
- **Lifecycle rules** in cloud storage delete objects automatically after a period.
- **Database deletion** with purge jobs, and expiration features (time to live) where supported.
- **Cryptographic erase**: destroying the keys that encrypt data makes all copies unreadable, including those on disks the customer cannot access.
- **Provider media sanitization**: covered by the provider's processes (NIST SP 800-88 methods) and assurance reports.
- **Verification**: record what was deleted, when, by which process, and how backups age out.

### Archiving

**Archiving** moves data that is no longer active to cheaper, long-term storage while keeping it retrievable and intact for the retention period:

- Use archive storage classes, with awareness of retrieval times and costs.
- Protect integrity (hashes, object lock, write-once storage).
- Keep data **readable**: formats, schemas and software needed to read it in ten years, plus the keys.
- Document how to retrieve archives and test it periodically.
- Apply access control and encryption as for live data.

### Legal hold

A **legal hold** (litigation hold) suspends normal deletion for data relevant to actual or anticipated litigation, investigation or audit. It overrides retention schedules until legal releases it. Requirements:

- A process for legal to issue holds quickly, specifying scope (custodians, systems, date ranges, keywords).
- Technical ability to preserve data in place (hold features in SaaS and storage, object lock in legal hold mode, suspension of lifecycle rules and key destruction).
- Communication to custodians not to delete data.
- Records of when holds started and ended.
- Defensible preservation, so evidence is complete and unaltered.

### Retention in SaaS and backups

SaaS services often keep deleted items in recycle bins, version histories and provider backups for set periods. Know those periods for each service, configure retention policies inside the SaaS where available, and include them in the retention schedule. For your own backups, align backup retention with the longest data retention needs only where necessary; long backup retention keeps deleted personal data alive. Many organizations keep short operational backups (weeks) and separate, curated archives for long retention, rather than keeping full backups for years.

## How it works in practice

The manager's design for the telecom company:

1. **Retention schedule** agreed with legal and business owners:

| Category | Retention | Trigger | Store |
|---|---|---|---|
| Call detail records | 12 months | Call date | Data warehouse, then deleted |
| Billing and tax records | 7 years | Fiscal year end | Archive with object lock |
| Customer contracts | 7 years | Contract end | Document management, then archive |
| Support call recordings | 2 years | Call date | Object storage with lifecycle |
| Marketing profiles | 24 months of inactivity | Last activity | CRM, then deleted |

2. **Mechanisms**: lifecycle rules per bucket, warehouse partition expiration, CRM purge jobs, and per-category encryption keys so that whole categories can be crypto-erased at the end of retention.
3. **Archive**: billing records in archive storage with object lock in compliance mode for 7 years; yearly retrieval test of a random sample.
4. **Legal hold process**: legal opens a hold in the ticket system; the data team applies holds in the SaaS tools, sets legal hold on the relevant objects (which blocks deletion regardless of lifecycle rules), and suspends key destruction for affected categories; the hold record lists scope and date.
5. **Deletion evidence**: monthly report of deletion jobs with counts, plus backup expiry dates.

```
Legal hold LH-2026-014
Scope: support recordings for accounts 100233, 100877; 2025-01-01 to 2026-06-30
Systems: recordings bucket (object legal hold set on 1,412 objects), CRM case notes (hold applied)
Key destruction: suspended for key "support-recordings-2025"
Issued: 2026-11-10 by Legal; Release: pending
```

In the next dispute, the recordings are preserved even though the two-year lifecycle rule would have deleted some of them.

### Deletion requests from individuals

Privacy laws give people a right to erasure in many cases. Deletion requests must reach all copies within legal deadlines, except where retention is legally required or a legal hold applies. Explain backup handling in the privacy notice (data in backups expires on the backup schedule and is not restored into live systems).

### Worked example: media disposition

A storage device leaves service after holding regulated records. The asset owner first checks the data classification, retention obligations, and whether the device will be reused, returned, or destroyed. The sanitization method must match the medium and the destination. A routine file deletion does not show that residual data is unrecoverable. For a provider managed device, obtain the contractual sanitization evidence and connect it to the asset record. For an internally controlled device, an authorized operator records the method, device identifier, date, and verification result. If the method cannot be verified, keep the device under controlled custody and escalate for an approved alternative. Reuse requires confidence that the prior information is no longer available to the next authorized user. The record should also show who approved the disposition and where the media went. This creates a traceable decision without exposing the data during disposal.

:::predict An archive reaches its scheduled expiry while a legal hold covers several records. How should the storage team handle the disposal request?
Suspend disposal for the covered records, confirm the hold scope with counsel and preserve the applicable copies and access history. Separate unrelated records for ordinary retention review. Require recorded release of the hold before the protected material enters the destruction queue.
:::

```oca-lab
{
  "id": "ccsp-2-7-review",
  "type": "branch",
  "title": "Review an archive disposal request",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A disposal job includes an archive named in a hold. What should the custodian do first?",
      "choices": [
        {
          "label": "Run the job because the retention date has passed.",
          "verdict": "avoid",
          "outcome": "Required evidence could be lost.",
          "explain": "Expiry alone does not release a hold."
        },
        {
          "label": "Pause disposal for that archive and confirm scope with counsel.",
          "verdict": "best",
          "outcome": "The relevant records remain available.",
          "explain": "The hold can override scheduled disposal for material in scope.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Counsel releases the hold. What evidence is needed before closing the disposal ticket?",
      "choices": [
        {
          "label": "Check other obligations, then retain approval and sanitization evidence for eligible media.",
          "verdict": "best",
          "outcome": "The disposal decision is traceable.",
          "explain": "A released hold removes one restriction. Other retention duties and media handling rules still apply."
        },
        {
          "label": "Mark the device destroyed when the hold is lifted.",
          "verdict": "avoid",
          "outcome": "The record would claim an action that has not been verified.",
          "explain": "A legal release provides no evidence of what happened to the media."
        }
      ]
    }
  },
  "prompt": "An archive reaches its scheduled expiry while a legal hold covers several records. How should the storage team handle the disposal request?"
}
```

:::warning Common pitfalls
- **Keeping everything forever.** It increases breach impact and violates privacy rules. Set retention per category.
- **Deleting before legal minimums.** It can break tax or sector rules. Check obligations with legal.
- **Forgetting backups and replicas.** Deleted data survives elsewhere. Plan their expiry or crypto-erase.
- **Archives nobody can read.** Formats and keys get lost. Test retrieval and keep the tools.
- **Lifecycle rules that ignore legal holds.** Evidence is destroyed. Make holds override deletion.
- **No deletion evidence.** You cannot prove compliance. Log deletion jobs.

- **Legal holds applied by email only.** People forget and systems keep deleting. Apply holds technically in each system.
:::

:::exam-lens Exam focus
- Write retention policies that balance legal requirements and privacy principles.
- Choose deletion mechanisms, including lifecycle rules and cryptographic erase, and verify them.
- Design archives that stay intact, readable and retrievable.
- Implement legal holds that override normal deletion.
:::

## Summary

- Retention schedules state how long, why and where data is kept.
- Deletion must reach all copies; cryptographic erase covers what you cannot touch.
- Archives must remain intact, readable and retrievable.
- Legal holds suspend deletion for relevant data until released.
- Keep evidence of deletion and holds.
- Include SaaS recycle bins and backups in the retention schedule.
