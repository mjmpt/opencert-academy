---
id: cism-l-3.a5
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-3a5]
title: Build an asset inventory that supports real decisions
summary: "Identify information assets, accountable owners, sensitivity, dependencies, and handling needs across their lifecycle."
scenario: "During a retention project, a health provider discovers a spreadsheet of patient referrals on a shared analytics drive. No team claims ownership, and the spreadsheet contains fields not listed in the data inventory."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["information asset identification and classification"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Security and Privacy Controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Identify what the organization needs to protect

An information asset is information or a capability that has value to the organization. Examples include customer records, a scheduling process, a software service, recovery data, or a business relationship. An inventory helps the organization understand what exists, who owns it, how it is used, and which safeguards and obligations apply.

The referral spreadsheet shows why an application list is not enough. It is an information copy with its own location, users, purpose, and retention. The provider should determine whether the file contains personal or health information, which process created it, and whether it is still needed. Do not delete it immediately if legal hold, care, or audit requirements may apply. First establish authority and context.

Inventory scope should include information in systems, exports, backups, logs, collaboration spaces, test environments, and supplier services where relevant. It should also include important dependencies. An asset may be a digital record, a service that processes it, or a process needed to restore access. The level of detail should support decisions rather than create an unmaintainable catalog.

## Assign an accountable owner

An asset owner is a business role accountable for the asset’s purpose, classification, access needs, and lifecycle decisions. Technical custodians operate storage and systems. Security advises on safeguards. Privacy and legal staff interpret obligations. One role should not be assumed to replace the others.

For the spreadsheet, the analytics team may have created the file, but the referral process owner may determine its business purpose. A system administrator can locate copies and preserve evidence. A privacy officer can advise on handling requirements. The owner should decide whether the data is still needed and who may access it.

Ownership should be assigned to a role, with a named contact or delegate for practical work. Review ownership when teams reorganize or a service moves to a provider. A stale owner field can cause access reviews to fail and incident response to stall.

## Classify by handling needs

Classification expresses sensitivity or handling requirements. The organization should define categories and how they map to controls. Categories might distinguish public, internal, confidential, or restricted information, but labels are only useful when teams understand what they mean. The classification should consider content, context, business purpose, legal duties, and potential impact.

Do not infer sensitivity from a file name or storage location. A spreadsheet called “referrals-final” can contain data that requires stronger protection. A dataset can also combine fields that were low risk separately but reveal sensitive facts together. Classification may need review when information is aggregated, linked, or repurposed.

Classification informs access, sharing, encryption, retention, logging, and disposal. It does not automatically prescribe one technology. The owner and security team should translate handling rules into system requirements. If a team cannot identify what category applies, provide a decision path rather than allowing each employee to guess.

| Inventory attribute | Example for the referral file | Why record it |
| --- | --- | --- |
| Purpose | Route referrals for a defined service | Confirms legitimate use |
| Owner | Referral operations director | Names decision authority |
| Location | Shared analytics drive and any exports | Reveals copies and access path |
| Classification | Category set under provider rules | Drives handling controls |
| Retention | Approved period or event-based rule | Supports lifecycle and deletion |
| Dependency | Analytics process and identity group | Informs recovery and access review |

## Track information through its lifecycle

Information changes state. It may be collected, validated, used, shared, transformed, archived, retained, or deleted. The inventory should reflect important transitions and copies. Derived datasets and logs may require handling rules even when they do not contain the original full record.

Map how the referral spreadsheet was created. Did an application export it? Did a user copy it for an analysis? Did an external partner provide data? Identify downstream reports and backups. Determine whether the file is part of a business record or an unnecessary working copy. These facts affect whether to preserve, restrict, move, or delete it.

Lifecycle ownership needs defined events. A record may be retained for a period, until a case closes, or while a legal hold applies. The owner should know which event starts or ends the obligation. A deletion control needs evidence that relevant copies are handled, not only that the primary file disappeared from one folder.

## Keep inventory information reliable

Inventory data can become stale as services and teams change. Assign update triggers to project intake, procurement, architecture changes, new data uses, acquisitions, incidents, and decommissioning. A team should update the inventory when it creates a new export or integrates a supplier, not wait for annual review.

Automated discovery can find repositories or records, but it does not always determine purpose or ownership. Use it as evidence. Route unknown assets to a business owner. If ownership remains unresolved, record the gap and restrict exposure as appropriate while leadership assigns responsibility.

Reconcile inventory with other sources. Compare application records, data flow diagrams, cloud accounts, contracts, retention schedules, and access groups. Investigate differences. A “complete” inventory may still miss shadow copies or supplier-held information.

## Use asset information to prioritize controls

Asset information supports risk assessment and program decisions. Knowing the owner, impact, dependencies, and classification helps prioritize protection and recovery. It also improves incident scope analysis. If a dataset is unowned and unclassified, the organization may not know which parties should be notified or which recovery path matters.

Review access against business purpose. A group that was suitable for an old analytics project may retain access after the project ends. Owners should confirm legitimate users and duration. Technical teams implement changes and retain records. Security monitors patterns and exceptions.

For the referral file, the provider should make a controlled decision. If it is required, move it to an approved location, apply suitable access, document retention, and update the inventory. If it is no longer needed, verify that no hold applies, remove it through the approved process, and record evidence. If facts remain uncertain, restrict broad access while the owner resolves them.

## Apply the exam lens

When an unknown information copy appears, first establish its content, purpose, owner, location, dependencies, and obligations. Classification should guide handling, but do not guess from a filename. Preserve required records and avoid broad deletion before checking authority.

A strong answer makes the asset visible and assigns a business owner. Then it connects classification and lifecycle rules to controls that can be verified. Inventory rows are useful only when they reflect real assets and support access, risk, and recovery decisions.

:::brief Referral file disposition
The referral operations director confirms that the spreadsheet is needed for an open case. The team restricts access, transfers the file into the managed records service, records its classification and retention event, and checks for exported copies before closing the discovery ticket.
:::
