---
id: cisa-l-4A2
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4A2]
title: "Track IT assets from acquisition through disposal"
summary: "A regional retailer is replacing point-of-sale terminals. The asset list contains devices that have moved between stores, while several retired units remain in a warehouse with customer data on their storage media."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["IT Asset Management", "Evaluate the organization's policies and practices related to asset life cycle management"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Media Protection", "System and Services Acquisition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
A regional retailer is replacing point-of-sale terminals. The asset list contains devices that have moved between stores, while several retired units remain in a warehouse with customer data on their storage media.
:::


## Asset management follows the full lifecycle

IT asset management identifies and controls technology from planning and acquisition through assignment, maintenance, change, and disposal. The asset record helps the organization know what it owns or uses, where it is, who is responsible, what data it holds, and whether it is supported.

The retailer's terminals moved between stores, and retired devices still contain customer data. A procurement list alone cannot show current location or disposition. The audit should compare records with physical and system evidence, then trace selected assets through ownership and lifecycle events.

:::brief A retired device is still active in a store account
A terminal was returned to a warehouse but remains registered to a store and can still authenticate. The asset record shows “retired,” while the endpoint management system reports it online. The auditor should determine whether the device was sanitized, access was revoked, and the record status reflects actual condition.
:::

## Build a reliable inventory

An inventory can include devices, servers, software, cloud resources, network components, licenses, and data-bearing media. The organization should define what must be recorded and who maintains each record. Important fields may include identifier, owner, location, purpose, classification, configuration, acquisition date, support status, and disposal state.

Reconcile inventory sources. Procurement records show purchases. Endpoint tools show active devices. Network discovery identifies connected systems. Cloud billing shows subscriptions. Physical counts can confirm equipment. No one source is complete. Compare sources and investigate unmatched assets, duplicate records, and stale entries.

Ownership should match accountability. A device assigned to a store may be operated by a contractor. A cloud service may be funded by a business team but administered by central IT. Identify the owner responsible for access, maintenance, data handling, and retirement decisions.

## Control acquisition and assignment

Acquisition should follow approved needs and security requirements. Review business justification, approved specifications, supplier risk, licensing, support, and compatibility. Unapproved purchases can create unsupported systems or data exposure. The auditor should determine whether employees can procure tools outside the normal process and whether the organization detects them.

Before use, record the asset and apply a suitable baseline. Assign it to an owner and location. Configure access and monitoring. For devices that process sensitive data, define encryption, backup, remote access, and loss reporting requirements. Assignment should be recorded when assets move between teams or sites.

Software and cloud assets need similar attention. The organization should know who subscribes, who has admin rights, what data is processed, and when renewal or retirement occurs. A license list may not show shadow subscriptions purchased with a business card.

| Lifecycle phase | Control objective | Audit evidence |
| --- | --- | --- |
| Plan and acquire | Obtain approved, supportable assets | Business case, specification, supplier review |
| Receive and register | Establish identity and ownership | Receipt record, inventory entry, baseline |
| Assign and use | Limit access and protect data | Assignment, configuration, access review |
| Maintain and change | Keep asset supported and controlled | Patch, maintenance, change and incident records |
| Transfer | Update location and responsibility | Transfer approval, updated inventory, access change |
| Retire and dispose | Remove access and protect residual data | Decommission record, sanitization evidence, disposal receipt |

## Maintain, patch, and monitor assets

Assets need maintenance according to criticality, vendor support, and risk. Track software versions, warranty or support status, patching, configuration, and recurring failures. Unsupported assets may require replacement, isolation, or compensating safeguards. A lifecycle exception should have an owner, rationale, approval, and review date.

Asset records support patch management. If a vulnerability affects a product, the organization needs to know which assets use it. Incomplete inventories slow response. Audit can select a critical asset and compare its version and patch status to system evidence. It can also check whether exceptions were approved and whether compensating monitoring exists.

Monitor for unauthorized or unmanaged assets. Network discovery, endpoint management, procurement reconciliation, and staff reporting can identify differences. A newly discovered device should be assessed, assigned, and either brought under control or removed. Discovery without response does not reduce exposure.

## Protect assets in transit and at rest

Physical movement changes risk. Devices may be lost, stolen, or left at a site without owner approval. Define transfer, transport, loan, and return processes. Track chain of responsibility for high-risk devices and media. Use approved safeguards when equipment moves outside controlled locations.

Data-bearing assets require suitable protection. Determine what information is stored, whether encryption and access controls apply, and how backups or removable media are handled. The organization should have a process to report loss and assess exposure. A missing device can be a security incident even if it is later recovered.

## Retire and dispose securely

Retirement should remove the asset from service, revoke credentials, disconnect network access, preserve required records, and protect residual data. Disposal can involve reuse, return to a supplier, recycling, resale, or destruction. The method should match the media and information risk.

Verify sanitization or destruction with evidence. A label marked “wiped” is not enough if the process is undocumented or the wrong device identifier was used. Reconcile disposed items to inventory and disposal records. Check vendor receipts, sanitization logs, and approvals for selected assets.

Retirement is also a software and cloud concern. Cancel subscriptions, remove accounts, transfer needed data, revoke keys, and confirm provider-held information is handled according to requirements. A contract ending does not automatically remove every access path.

## Work through the terminal replacement

The audit selects devices from procurement, endpoint management, and store inventories. It compares identifiers and current locations, then visits a sample of stores and the warehouse. For retired devices, it inspects decommission approvals, credential revocation, data sanitization evidence, and disposal records.

The team finds that a group of warehouse terminals is still registered in the management system. It checks whether the devices can authenticate and whether customer data remains. If the records are stale but devices are sanitized and access revoked, the finding concerns inventory integrity. If devices remain active and unsanitized, the exposure is more significant. The report should distinguish these conditions.

## Use exceptions to improve the inventory

Investigate repeated inventory mismatches rather than correcting individual rows without understanding the cause. A device may be missed because receiving does not notify IT, transfers use informal messages, or retirement status is not synchronized to endpoint tools. Identify the process break, assign an owner, and verify that a later asset movement updates each relevant record. This reduces the chance that the same gap recurs.

## What this objective tests

Look for accurate inventory, accountable owners, approved acquisition, controlled assignment and transfer, ongoing support, and verified disposal. The strongest answer follows an asset's identity and data through its full lifecycle.

:::exam-lens Reconcile records with the asset's real state
Choose the response that compares inventory with technical or physical evidence and verifies ownership, access, data protection, and disposition. A database status alone does not establish that an asset was retired securely.
:::
