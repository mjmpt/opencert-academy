---
id: sscp-l-1.5
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-1.5]
lang: en
title: "Asset management lifecycle for hardware, software and data"
summary: "Asset registers connect each item to an owner, location, value and lifecycle state. Discovery finds unknown devices, while classification marks what data must be protected. Lifecycle stages run from procurement and issue through maintenance to verified disposal. Software assets need licence and patch state, not only a name in a spreadsheet. Disposal must remove data and access rights, with a certificate or record as evidence."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
    title: "NIST SP 800-88 Rev. 1, Guidelines for Media Sanitization (NIST)"
    checked: 2026-12-10
    expect: ["Guidelines for Media Sanitization"]
  - url: https://www.cisecurity.org/controls/v8
    title: "CIS Critical Security Controls Version 8 (CIS)"
    checked: 2026-12-10
    expect: ["CIS Critical Security Controls Version 8"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
During an insurance review, a logistics firm cannot say how many laptops exist, which software versions run on them, or where three retired servers were sent after replacement. Finance has purchase records, IT has a partial spreadsheet, and the warehouse has a cage of old drives with no labels. The insurer asks for a single trustworthy inventory before renewal. This lesson covers the lifecycle discipline that produces that inventory: register what exists, classify the data on it, maintain it through use, and dispose of it with evidence.
:::

## What you need to know

### The asset register as the system of record

An asset register is the authoritative list that connects each physical device, software product and data set to an owner, a location, a user where relevant, and a lifecycle state. Hardware rows carry serial numbers, model, purchase date, warranty state and assigned custodian. Software rows carry product, version, licence entitlement, install count and support state. Data rows carry classification, owner, location and retention rule. The register must reconcile with finance purchases, network discovery and physical spot checks, because each source alone misses items. Finance knows what was bought but not what arrived. Discovery sees what is connected but not what is stored switched off. A walk around the building finds the cage of old drives that no system reported. Reconciliation meetings that compare the three views are where unknown assets surface. Exam stems usually describe one view alone and ask what is missing. The answer is the other view plus reconciliation, owned by a named custodian.

### Classification and handling by value

Not every asset deserves the same effort. Classification sorts assets and data by sensitivity and business value so controls match importance. Public web content, internal procedures, confidential client records and regulated personal data each attract different handling rules for storage, copying, transport and disposal. Labels travel with the asset: a laptop holding client records inherits stricter encryption, backup and disposal duties than a training room machine. Classification also drives priority during incidents and patching. The servers holding regulated data get patched first and monitored closest. A common failure is classifying files but not the hardware and accounts that hold them, which leaves the register unable to answer where confidential data lives. Another failure is classification with no owner to review it, so yesterday sensitive data stays locked down forever while new sensitive data sits unlabelled. Assign owners, review labels when data changes purpose, and tie each label to concrete handling rules.

### Lifecycle stages from arrival to disposal

Assets move through predictable stages: plan and procure, receive and register, configure and issue, operate and maintain, then retire and dispose. Weaknesses concentrate at the joins. Equipment arrives through a side door and joins the network before registration. Leavers keep laptops because nobody recalls them. Retired drives sit in cages because disposal feels risky and nobody owns the paperwork. Each join needs a gate: no network access before registration and baseline configuration, a recall step tied to the leaver process, and a disposal step that requires data sanitisation plus record closure. Maintenance during use matters too, including patching, warranty tracking and reassignment checks when a device changes hands. Exam options often fix one stage while ignoring the joins. Choose the answer that closes the hand off where assets actually escape, and confirm that finance, discovery and physical checks all feed the same register.

### Software and data specifics

Software inventory answers different questions from hardware. Which products and versions are installed. Which installations are licensed. Which components carry known vulnerabilities. Which products are unsupported and must be replaced or isolated. Licence reconciliation prevents both fines for overuse and waste from shelfware nobody runs. Data inventory asks where copies live, including backups, exports, email attachments and personal drives that quietly extend the footprint. Data minimisation shrinks that footprint: delete what retention no longer requires, and stop creating uncontrolled copies. At disposal, hardware needs verified sanitisation or destruction proportionate to the data classification, software needs licence removal and account closure, and data needs retention aware deletion or archiving. Evidence closes each path: a sanitisation record for drives, a licence true up for software, and a deletion log for data sets. Practitioners who treat disposal as throwing equipment away fail both the audit and the incident that follows.

## How it works in practice

The firm reconciles three sources into one register. The extract below shows the join that found the missing servers and the disposal evidence that closed them.

```text
Reconciliation extract, logistics firm
Sources compared: finance purchases 2024 to 2026, network discovery scan, cage count
Found by discovery only: 6 laptops with no register row, added with owners assigned
Found by finance only: 3 servers written off in 2025, no disposal evidence on file
Found by cage count: 11 drives awaiting sanitisation, 4 labelled client data

Disposal record for the 3 servers, created this week:
  Drives removed, serial numbers logged against register rows
  Sanitisation method matched to classification, certificates filed
  Accounts and monitoring entries disabled, licences reclaimed
  Finance notified, register state changed to disposed with date
```

Reconciliation found assets in both directions: devices on the network with no owner, and purchased devices with no ending. The disposal record then closed the loop that telemetry alone cannot close, because a switched off server leaves no network trace. Note how classification drives the sanitisation duty for the labelled drives in the cage. Unlabelled drives would have needed investigation first, which is why labelling at intake saves painful decisions at retirement. In exam stems, ask three questions of any asset story: what source found the item, who owns it now, and what evidence closes its lifecycle. Answers that skip ownership or disposal evidence are incomplete even when the inventory count looks tidy.

### Comparison

| Lifecycle stage | Typical escape | Gate that closes it |
| --- | --- | --- |
| Procurement and receipt | Device joins network before registration | Register and baseline before network access |
| Issue and use | Leaver keeps laptop, loans go unrecorded | Custodian assignment tied to leaver process |
| Maintenance | Unsupported software stays in service | Patch and support state reviewed in register |
| Reassignment | Device changes hands with old data intact | Wipe and reissue check against classification |
| Retirement | Drives wait unlabelled in a cage | Sanitisation record proportionate to data label |

Assets escape at hand offs between stages. Gates at receipt, leaver recall, reassignment and disposal close the paths that inventories usually miss.

:::predict A returned laptop has a disposal certificate, but its serial number differs by one digit from the asset register. Can the custodian close the retirement?
Keep the record open and reconcile the physical label, transfer receipt and certificate with the disposal provider. The certificate could belong to another device. Preserve the correction history when the discrepancy is resolved.
:::

```oca-lab
{
  "id": "sscp-1.5-review",
  "type": "branch",
  "title": "Follow an asset through disposal",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The recycler receipt lists 24 devices. The manifest lists 25. What should the custodian check first?",
      "choices": [
        {
          "label": "Match individual serial numbers against the signed pickup record.",
          "verdict": "best",
          "outcome": "The missing device can be identified.",
          "explain": "A total alone cannot identify where custody changed.",
          "next": "second"
        },
        {
          "label": "Reduce the inventory count to match the receipt.",
          "verdict": "avoid",
          "outcome": "The discrepancy disappears from the count.",
          "explain": "Editing the count removes the signal without locating the asset."
        }
      ]
    },
    "second": {
      "prompt": "The last device is found in a locked cabinet awaiting pickup. How should the register change?",
      "choices": [
        {
          "label": "Apply the certificate from the other 24 devices.",
          "verdict": "avoid",
          "outcome": "The register overstates disposal coverage.",
          "explain": "A certificate for a different serial number cannot establish the fate of this device."
        },
        {
          "label": "Record its actual location and retain the pending disposal status.",
          "verdict": "best",
          "outcome": "Custody remains with the organization.",
          "explain": "The device has yet to reach the recycler."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Trusting one source such as finance purchases as if it were a complete inventory.
- Classifying data while leaving the devices and accounts that hold it unlabelled.
- Letting leavers and loans keep devices because recall belongs to nobody.
- Disposing of hardware by sale or landfill routine without sanitisation evidence.
- Tracking software names while ignoring versions, licences and unsupported components.
:::

:::exam-lens Exam focus
- Reconcile finance, discovery and physical counts into one owned asset register.
- Apply classification to data, hardware and software with matching handling rules.
- Close lifecycle hand offs at receipt, issue, reassignment, recall and disposal.
- Verify disposal with sanitisation, licence and account closure evidence.
- Use inventories to prioritise patching, monitoring and incident scope.
:::

## Summary

- Asset registers connect each item to an owner, location, value and lifecycle state.
- Discovery finds unknown devices, while classification marks what data must be protected.
- Lifecycle stages run from procurement and issue through maintenance to verified disposal.
- Software assets need licence and patch state, not only a name in a spreadsheet.
- Disposal must remove data and access rights, with a certificate or record as evidence.
