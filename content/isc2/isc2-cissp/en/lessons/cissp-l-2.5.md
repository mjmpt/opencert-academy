---
id: cissp-l-2.5
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-2.5]
lang: en
title: "Ensure appropriate asset retention, end of life and end of support"
summary: "Retention schedules and what to do when hardware and software reach end of life or end of support."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
    title: "SP 800-88 Rev. 1, Guidelines for Media Sanitization (NIST)"
    checked: 2026-11-23
    expect: ["media sanitization"]
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)"
    checked: 2026-11-23
    expect: ["patch management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A county government runs a permit system on a server operating system whose vendor ended support two years ago. The application vendor says upgrading would cost more than the annual budget for the department, so the IT team keeps the server on an isolated VLAN and hopes. Separately, a records officer wants to shred paper permit files older than five years to save space, but the state archives law says some permits must be kept for thirty years and tax audits can reach back seven. The security manager is asked for a retention and lifecycle policy that handles data records and hardware and software that reach the end of their life.
:::

## What you need to know

### Two meanings of retention and one of lifetime

The topic joins three ideas.

1. **Data retention**: how long information must or may be kept.
2. **Asset retention**: how long hardware and software remain in service and supported.
3. **End of life (EOL) and end of support (EOS)**: when a vendor stops selling, updating or patching a product.

### Retention of information

Retention periods are driven by:

- **Law and regulation**: tax, employment, health, financial, anti-money laundering and sector rules that set minimum periods.
- **Privacy law**: personal data must not be kept longer than necessary for its purpose, which sets a maximum.
- **Contracts**: customer or partner terms.
- **Business need**: operational and historical value.
- **Litigation**: legal holds override normal destruction.

The result is a **retention schedule**: for each record type, a period, a trigger (such as the closing of a case or the end of employment), a storage rule and a disposal method. Schedules are approved by legal and the business owner, reviewed regularly and applied to backups and archives too.

Both too short and too long carry risk. Deleting early can break legal duties or lose evidence. Keeping too long grows breach impact and discovery costs.

### Records management

Records are information kept as evidence of activity. Records management defines creation standards, classification, storage, retrieval, retention and disposition. Security supports integrity (records cannot be altered), availability for the whole retention period and confidentiality.

Long retention raises technical issues. Media decay, file formats become obsolete and encryption keys must still be available. Plan for periodic migration to current media and formats, key archiving and readability tests.

### Backups and archives

Backups are for recovery. Archives are for long-term retention. Mixing them causes trouble. Backup retention should match recovery needs and legal rules. Where law demands deletion of personal data, document how backups age out and how restored data is re-purged.

### End of life and end of support

| Term | Meaning | Risk |
|---|---|---|
| End of sale | Vendor stops selling the product | Spare parts become harder to find |
| End of life | Vendor stops developing the product | No new features |
| End of support or end of service | Vendor stops patches and help | New vulnerabilities stay open, compliance can fail |
| Extended support | Paid continuation of patches | Costly but gives time |

Unsupported software cannot be patched, so each new vulnerability is permanent. Auditors and card brands often treat unsupported systems as findings. Hardware at end of life is more likely to fail, and replacement parts may be unavailable.

### Managing EOL and EOS

- Track life cycle dates for every asset in the inventory.
- Plan replacement before support ends and budget for it.
- Where replacement is not possible, use compensating controls: network isolation, strict access, application allow-listing, virtual patching with an intrusion prevention system, enhanced monitoring, and a documented risk acceptance with an end date.
- Buy with support length in mind. Ask suppliers for lifecycle commitments.
- Consider open source and cloud services that shift lifecycle duty to the provider, while recognizing new dependencies.

### Secure disposal at end of life

When assets are retired, sanitize or destroy data bearing media, remove licenses, update inventory, revoke certificates and credentials tied to the device, and keep records. Refurbishing, donation and resale need especially strong sanitization.

### Digital preservation concerns

For records that must last decades, protect against bit rot with checksums and periodic verification, keep documentation on formats, and store copies in separate locations. Cryptographic algorithms may weaken over time, so signed records may need re-signing or time-stamping.

## How it works in practice

### Building the county's retention schedule

| Record type | Minimum retention | Trigger | Maximum / disposal | Basis |
|---|---|---|---|---|
| Building permit file | 30 years | Permit closure | Transfer to state archive | State records law |
| Permit applicant payment data | 7 years | Transaction date | Secure deletion | Tax audit period |
| Citizen complaint emails | 3 years | Case closure | Deletion | Policy, privacy limit |
| Security logs | 1 year online, 3 years archive | Log date | Deletion | Policy and audit needs |
| Employee records | 7 years | Termination | Secure deletion | Employment law |

The records officer's shredding plan is reviewed against the table before anything is destroyed. A legal hold check runs first.

### Handling the unsupported server

1. Record the facts: operating system out of support since 2024, application dependency, cost of upgrade.
2. Assess risk: the server holds applicant personal data, has an exposed administration port internally and cannot be patched.
3. Choose treatment: replace within 12 months, and use compensating controls until then.

```
Risk acceptance record
System:         Permit server PERM-01
Issue:          OS past end of support since 2024-10-31
Impact:         Medium-High (applicant data, public service)
Compensating:   Isolated VLAN, allow-list of 3 client hosts,
                host intrusion prevention, daily backup tested monthly,
                monitoring of admin logins
Owner:          Director of Planning
Approved by:    CIO and risk committee
Expires:        2027-10-31; replacement project funded in FY27 budget
```

The record has an owner, a deadline and compensating controls, which turns an unmanaged problem into a managed one.

### Tracking life cycle dates

An inventory field for support end date allows a report of assets that expire in the next 12, 24 and 36 months. Finance gets this report for budgeting.

:::predict Evidence: A server is out of vendor support next quarter, while its replacement is delayed and a critical patch is available. What should the asset owner do now?
Verify and test the critical patch on a representative system, then schedule deployment with a rollback plan. The asset owner should document the support deadline, accountable approver, compensating controls, and a dated retirement plan while the replacement is delayed. Isolation alone does not restore vendor support or make an undocumented exception acceptable.
:::

### Worked example: Applying the decision

Record the support end date and patch exposure, identify the service owner, and set a time bound risk decision. The owner should verify the patch against a representative system, schedule deployment, and retain a tested rollback path. If the replacement cannot arrive before support ends, document the business need, compensating controls, accountable approver, and a firm retirement date. Restrict network reachability to required peers, remove unnecessary services, review administrative access, and increase monitoring during the exception. These controls reduce exposure but do not restore vendor support. Procurement should receive the replacement date early enough to arrange budget and migration capacity. The inventory should link the exception to the device identifier, software version, patch status, support deadline, and change record. After deployment, operations checks service health and confirms the reported version. At retirement, the team verifies data migration, removes the asset from monitoring and identity systems, and sanitizes its media under the organization’s approved process. An exception without an owner or expiry date is not a lifecycle plan.



```oca-lab
{
  "id": "cissp-branch-2-5-md",
  "type": "branch",
  "title": "Bound the unsupported-server exception",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The replacement server is delayed and the current system reaches end of support next quarter. What belongs in the exception?",
      "choices": [
        {
          "label": "Keep it running without recording the support deadline.",
          "verdict": "avoid",
          "outcome": "The service continues on an unsupported version without an approved owner or expiry.",
          "explain": "A disconnected VLAN does not provide vendor patches or a reviewable risk decision."
        },
        {
          "label": "Name an owner, deadline, exposure, compensating controls, and retirement date.",
          "verdict": "best",
          "outcome": "The exception names an owner, evidence, controls, and a retirement deadline.",
          "explain": "A bounded exception makes the exposure and planned exit auditable.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A patch was scheduled. What closes the change?",
      "choices": [
        {
          "label": "Assume the deployment succeeded because no one reported an issue.",
          "verdict": "avoid",
          "outcome": "The unsupported version may remain active and the inventory can be wrong.",
          "explain": "Close the change only after checking deployment evidence and service health."
        },
        {
          "label": "Verify the deployed version and service health, then update the inventory.",
          "verdict": "best",
          "outcome": "The deployed version, service health, and inventory are verified.",
          "explain": "A post-change check proves the patch reached the intended asset and the service remains usable."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **One retention period for everything.** Different records have different legal drivers.
- **Ignoring maximum retention in privacy law.** Keeping data indefinitely can be a violation.
- **Running unsupported systems without a plan.** An undocumented exception is an unmanaged risk.
- **Letting backups outlive the schedule.** Old backups can reintroduce deleted data.
- **No legal hold process.** Routine deletion can destroy evidence.
- **Forgetting that long-lived data needs readable formats and keys.**
:::

:::exam-lens Exam focus
- Construct a retention decision from law, contract, privacy limits and business need.
- Know the difference between EOL and EOS and why unsupported systems are risky.
- Choose compensating controls when replacement is not immediately possible.
- Include backups, archives and legal holds in retention thinking.
- Pick answers that record risk acceptance with owner and expiry.
:::

## Summary

- Retention is a balance between minimum duties and maximum privacy limits.
- A retention schedule names period, trigger, storage and disposal for each record type.
- EOS means no patches, so each new vulnerability stays open.
- Track life cycle dates and plan replacement before support ends.
- Use compensating controls and expiring risk acceptance when replacement must wait.
- Dispose of retired assets with verified sanitization and updated records.
