---
id: cgrc-l-7.4
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-7.4]
lang: en
title: "Decommissioning systems: data disposition, access removal and authorization closure"
summary: "Decommissioning is an approved lifecycle phase, not switch off. Data disposition follows retention, privacy and hold duties. Access and trust end with verified checklist evidence. Backups and replicas are included in closure scope. Formal authorization closure prevents zombie systems."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/88/r2/final
    title: "SP 800-88 Rev. 2, Guidelines for Media Sanitization (NIST)"
    checked: 2026-12-10
    expect: ["media sanitization"]
  - url: https://csrc.nist.gov/pubs/sp/800/122/final
    title: "SP 800-122, Guide to Protecting the Confidentiality of Personally Identifiable Information (NIST)"
    checked: 2026-12-10
    expect: ["personally identifiable information"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["risk management framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A university retires its legacy admissions system after migration to a vendor platform. The budget line closes, the servers get unplugged, and six months later an auditor finds admissions records on a powered down server awaiting disposal, active accounts in the old directory, and backups still rotating under a forgotten retention job. Nobody owns the remaining data, the vendor contract destruction duties were never invoked, and the authorization record still shows an operating system. Decommissioning was treated as switching off, not as a governed closure.
:::

## What you need to know

### Decommissioning is a governed phase with an approval

Retirement decisions need plans approved like other lifecycle changes: data disposition per record type, retention and legal hold checks, account and certificate closure, contract termination duties, backup handling and authorization retirement. The plan names owners and dates for residual assets. Switching off hardware starts the phase. It does not complete it. Assessors sample decommissioned systems precisely because closure duties are forgotten once budgets move on.

### Data disposition follows retention and privacy duties

Records need disposition by category: retain under schedule with protection, archive under legal hold, return to owners, or sanitize and destroy with verification. Media sanitization methods match sensitivity and disposal route, with certificates or logs as evidence. Personal data in backups, replicas and test copies enters the same plan, because forgotten copies defeat the destruction of primaries. Privacy duties survive system shutdown, as do retention obligations.

### Access and trust must actually end

Accounts disabled, privileged credentials revoked, certificates and keys retired, partner connections terminated and monitoring alerts closed prevent a retired system from persisting as a shadow entry point. Directory objects, API keys and vendor access often outlive servers. Closure checklists should verify each trust element against authoritative sources, with evidence. An unplugged server whose accounts still authenticate elsewhere is a finding, not a retirement.

### Authorization and records close formally

Retired systems leave the authorization inventory through formal closure: risk acceptance ends, monitoring stops by decision, records move to retention custody, and lessons feed successor systems. Compliance statements stop claiming the system. Contracts invoke exit, data return and destruction clauses with proof. Formal closure prevents zombie systems from appearing in audits, budgets and attack surface inventories years later, when ownership memory has faded.

### Closure evidence the next auditor can sample

Decommissioning evidence needs the same qualities as operating evidence: dated, scoped, verifiable and retrievable after the team disperses. Sanitization logs signed by operators and verifiers, account disablement exports from authoritative directories, certificate revocation records, contract exit letters and the authorizer closure decision form a sample an auditor can test years later. Closure performed without that record becomes rumor with powered down hardware.

Backup and replica handling needs special honesty. Retention duties may require copies to survive primary destruction, under legal hold or schedule, with protection and expiry stated. Convenience deletion that violates retention creates a different finding. Plans should disposition each copy explicitly, including rotation expiry dates and destruction verification when copies age out. Auditors who find forgotten rotating backups correctly treat the whole closure as unreliable.

Successor system lessons close the loop. Migration mapping errors, orphaned trust elements and retention surprises from closure planning should inform the vendor platform authorization and future retirements. Decommissioning checklists updated with lived failures become program assets. Systems retired without lessons teach the same closure mistakes to the next migration team.

Objective 7.4 decision pattern: decommission through an approved plan covering data disposition by retention, hold and privacy duties, verified media sanitization including backups and replicas, complete revocation of accounts, keys, certificates and partner trust, vendor exit duties, and formal authorization closure. Powering off hardware starts closure and never completes it. Evidence must remain sampleable years later, with lessons feeding successor systems and inventories cleaned of zombie entries.

Two traps recur in closure stems. The first treats powering off hardware as decommissioning while backups, accounts and trust elements persist. The second destroys data without retention, hold or privacy disposition decisions. Answers that plan disposition before shutdown, sanitize every copy with verification and close authorization formally prevent zombie systems and shadow access.

## How it works in practice

Run the admissions system decommissioning as a governed closure project.

1. Inventory data, backups, accounts, certificates, connections and contracts tied to the legacy system.
2. Set disposition per record category with retention, hold, return or sanitization decisions and owners.
3. Execute sanitization with verification evidence for media and copies.
4. Disable accounts, revoke trust elements and terminate partner connections with checklist proof.
5. Close the authorization formally, update inventories and invoke vendor exit duties.

```text
DECOMMISSIONING CHECKLIST (excerpt)
Data: Admissions records retained 7 years under schedule, archive encrypted, owner registrar
Sanitization: Scratch disks cleared per media procedure, verification log signed
Copies: Backups expire in 90 days under plan, test copy destroyed with certificate
Access: 214 accounts disabled, 9 privileged revoked, keys retired, vendor access ended
Authorization: Closed by authorizer decision, inventory updated, lessons filed
```

Execute closure as evidence production. Inventory every data copy, account, key and connection, disposition records by category with owners, sanitize with signed verification, revoke trust completely, invoke vendor exit duties, and close authorization formally. File the checklist where the next auditor samples it.

### Comparison

| Closure element | Proof required | Forgotten item symptom |
| --- | --- | --- |
| Data disposition | Retention or destruction evidence per category | Records on powered down server |
| Media handling | Sanitization log for sensitivity level | Uninventoried disks at disposal |
| Access removal | Directory and key revocation checklist | Active shadow accounts |
| Authorization closure | Authorizer closure decision | Zombie system in inventory |

The closure table lists proof per element and the forgotten item symptom. Exam options that include backups, trust revocation and formal authorization closure beat options that stop at hardware disposal. Decommissioning is complete when evidence proves it, not when equipment goes quiet.

Retention custody after closure needs a named owner outside the project team. Archives, sanitized media logs and destruction certificates must remain retrievable through the retention period, across staff changes and vendor exits. Assign custody, storage location and retrieval duties in the closure decision itself. Auditors sample retired systems years later with exactly the same evidence standards applied to operating ones, and programs that archive closure evidence pass those samples calmly.

## Reconcile closure evidence before releasing assets

A closure review should match every disposition decision to an asset or data-copy inventory. In the university admissions case, the migration team reports that the primary database moved, but the old server and rotating backups remain. Confirm which records are subject to retention, which are under a hold, which were returned to an owner, and which may be sanitized. Do not let a general “data migrated” status stand in for these separate decisions. The registrar or other records authority should own retention decisions, while system owners provide technical inventory and execution evidence. Record the relationship between each source copy and its destination or final disposition.

An apparent sanitization gap can have competing explanations. A media log may be missing even though approved sanitization occurred, or the disk may still contain data because a process was never run. Check the asset identifier against the disposal ticket, method record, verifier sign-off, and custody trail. If the documentation is incomplete, do not infer success from the asset’s absence from the rack. Locate the media through the approved inventory process and hold disposal until status is established. If sanitization cannot be verified, follow the organization’s approved response and re-sanitization path. Keep the evidence honest about what happened and when.

Backup retention may explain why some copies remain after primary records are removed. That does not automatically mean closure failed, but the remaining copies need owners, protection, expiry dates, and a defined disposition method. Confirm that rotation jobs will stop or expire as planned, that legal holds are honored, and that test copies are included. A backup that cannot be mapped to a schedule is an unresolved asset. Do not delete retained records merely to make a checklist look complete. Where retention requires continued custody, the closure record should show the custodian and retrieval path after the service team disbands.

Access removal needs evidence from authoritative systems. Compare the application account list with directory records, privileged account inventories, certificate and key records, vendor access, integrations, and remote support arrangements. An account disabled in the application may still be active in a directory or shared service. Confirm revocation rather than relying on an owner’s email that access “should be gone.” Review monitoring and alerting destinations too, so closure does not leave a stale owner or suppress alerts for a still-running dependency. Record exceptions and the authority that accepted the residual issue.

Authorization closure is a formal governance action after operational and records duties are addressed. The closure decision should identify the system boundary, effective date, remaining retained data, residual dependencies, evidence location, and accountable custodians. Update inventories and compliance statements so they no longer claim that the retired system is operating under an active authorization. If a successor service inherits data or controls, record the transfer and confirm its own governance basis. Close lessons into the next lifecycle plan, especially where orphaned accounts, forgotten copies, or unclear ownership delayed retirement. A decommissioning project is complete when these decisions can be reconstructed and sampled later.

:::predict Retirement evidence: the primary admissions database was migrated and the server is powered off; a legal hold covers one archive, backups rotate for 60 more days, the old directory still has 3 service accounts, and no media verification record exists. What must happen before authorization closure and asset disposal?
Assign and document custody and expiry for retained copies, verify or remediate the service accounts, establish the media’s disposition and sanitization evidence, and complete the approved closure record with owners and residual dependencies. Power state and migration completion do not establish safe disposition or closure.
:::

:::warning Common pitfalls
- Treating power off as decommissioning complete.
- Forgetting backups, replicas and test copies in disposition.
- Accounts, keys and partner trust left active after retirement.
- Vendor exit and destruction clauses never invoked.
- Authorization records still claiming an operating system.
:::

:::exam-lens Exam focus
- Plan decommissioning with approved data disposition before shutdown.
- Sanitize media and copies by sensitivity with verification evidence.
- Revoke accounts, credentials and connections completely.
- Close authorization and contract duties formally with records retained.
:::

## Summary

- Decommissioning is an approved lifecycle phase, not switch off.
- Data disposition follows retention, privacy and hold duties.
- Access and trust end with verified checklist evidence.
- Backups and replicas are included in closure scope.
- Formal authorization closure prevents zombie systems.
