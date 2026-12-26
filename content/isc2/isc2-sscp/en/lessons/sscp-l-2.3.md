---
id: sscp-l-2.3
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-2.3]
lang: en
title: "Identity management lifecycle from joiner to leaver"
summary: "Identity lifecycle covers request, approval, provisioning, changes, review and removal. Joiner, mover and leaver events drive account and access changes within defined times. Human resources and contract records are authoritative sources for identity changes. Access reviews remove rights that roles no longer need, including dormant entitlements. Service and shared accounts need owners, vaulting and rotation like human identities."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/63/b/final
    title: "NIST SP 800-63B, Digital Identity Guidelines (NIST)"
    checked: 2026-12-10
    expect: ["Digital Identity Guidelines"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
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
An employee moves from sales to finance, keeps the old sales file shares and reporting tools, gains payment approval rights, and is never recertified in either role. A month later an auditor samples the account and finds dormant access from the previous job plus a service account owned by the same employee for a reporting script. Nobody made a single dramatic error. The identity lifecycle simply had no owner for moves, reviews or service accounts. This lesson sets out the full lifecycle so access follows the person accurately through every change.
:::

## What you need to know

### Lifecycle stages and authoritative sources

Identity management follows people through joining, moving and leaving. Joiner processes create accounts and baseline access for the new role after approval. Mover processes adjust rights when duties change, removing old entitlements as new ones are granted. Leaver processes disable and then delete accounts, revoke sessions and tokens, reclaim devices and close physical access. Authoritative sources feed these events: human resources records for employees, contract management for contractors, and a service owner register for non human identities. Feeding the lifecycle from email requests and memory guarantees drift, because moves and departures that nobody forwards never become tickets. Automated feeds from the authoritative source, with manager confirmation for role based entitlements, keep the person record and the account record aligned. Exam stems signal lifecycle failure with phrases such as moved teams last year, temporary access that stayed, or contractor who left in spring. The answer repairs the event feed or the mover step, not merely the one offending account.

### Provisioning and entitlement design

Provisioning creates accounts with the least access the role needs on day one, using templates tied to job families rather than manual copying from a predecessor account. Copying a leaver account is fast and quietly inherits years of accumulated rights that have nothing to do with the new job. Role templates, progressive access requests and manager approval for sensitive entitlements prevent that inheritance. Emergency access follows a separate, alarmed path with expiry, so urgency does not normalise standing privilege. Entitlement design also separates authentication identity from application rights. One identity can hold many roles, and reviews should examine each role in each application. Temporary projects grant time boxed access with an owner who confirms completion. Exam options that copy accounts, grant broad group membership for convenience or leave requesters approving their own access fail provisioning discipline. Choose templated least privilege with approvals matched to sensitivity, and trace every standing right to a current duty.

### Reviews, dormant access and movers

Access accumulates because additions are requested loudly while removals are nobody job. Periodic reviews ask account owners and managers to recertify entitlements, and dormant access reports surface accounts unused for long periods. Movers are the highest risk group because old and new rights overlap during transition and then persist. A mover checklist should grant new role access, revoke old role access on a stated date, transfer owned files and service accounts, and retrain on new duties. Dormant human accounts are disabled quickly, dormant service accounts are investigated before deletion because hidden dependencies break silently. Reviews fail when certifiers rubber stamp long lists. Sampling evidence, highlighting sensitive entitlements and flagging unused rights make reviews meaningful. Exam stems about auditors finding excessive access usually want a review cycle plus mover handling and dormant cleanup, with owners and dates. The account that nobody can explain is the finding, even if the person who created it acted sensibly at the time.

### Service accounts and shared identities

Applications, schedulers and integrations run as service accounts that can hold powerful rights with no human watching. Each service identity needs a named owner, a purpose record, vaulted secrets, rotation on a schedule and after staff departure, and monitoring like a human account. Shared human accounts are worse: several people use one identity, so logs cannot attribute actions and leaver removal becomes guesswork. Where shared access is unavoidable during transition, add individual accountability through session records and remove the sharing as soon as a named account path exists. Robot and API identities follow the same rules, with scoped tokens, expiry and alerts on unusual volumes. Orphaned service accounts owned by leavers are a classic audit finding and a classic attack path. Exam answers should inventory non human identities alongside people, assign ownership that survives staff changes, and rotate secrets when custodians leave. Identity lifecycle completeness is measured by the accounts nobody remembers creating.

## How it works in practice

The firm fixes the mover case with a checklist and a review extract. The account actions below were recorded against the employee record.

```text
Mover record, sales to finance, effective date agreed with both managers
Granted for new role:
  Finance applications group, payment approval step 1 (limit recorded)
  Finance file shares for current duties only
Removed for old role:
  Sales reporting tools and sales shares, removal date set 5 working days after move
  Sales distribution lists changed to finance lists
Transferred ownership:
  Reporting script service account owner changed to finance systems lead
  Script secret rotated, old value retired, job tested after rotation
Review scheduled:
  Access recertification in 30 days with new manager, dormant check included
  Leaver feed confirmed active from human resources record, no manual ticket needed
```

The mover checklist attacks accumulation directly: new rights arrive with old rights removal dates, owned service accounts change custodian, and a thirty day recertification catches what the move missed. The authoritative human resources feed removes memory from leaver handling, while secret rotation closes the path where a departed custodian retains script access. Note the payment approval limit recorded beside the grant. Entitlements need boundaries, not just group names. In exam stems, follow the person across events. Joiner without templates, mover without removal, leaver without disablement and service accounts without owners are four forms of the same lifecycle gap.

### Comparison

| Event | Account action | Evidence that it happened |
| --- | --- | --- |
| Joiner | Create identity and role template access | Approved request linked to authoritative record |
| Mover | Grant new role, remove old role on a date | Checklist with both manager sign offs |
| Leaver | Disable promptly, revoke sessions, then delete | Feed timestamp and session revocation log |
| Dormant account | Disable and investigate before removal | Last sign in report with owner decision |
| Service account owner leaves | Transfer ownership and rotate secrets | Register update plus rotation record |

Access should follow authoritative events with dates and owners. Manual memory is not a lifecycle step, and movers need removal dates as firmly as grant dates.

:::predict A transfer ticket adds payroll access on Monday. The former manager confirms that purchasing duties ended on Friday, but the old approval group still contains the user. Which lifecycle action is missing?
Complete the removal side of the transfer. Reconcile the purchasing group and any direct grants with the approved new role. Verify effective access after the change and document any separately authorized overlap.
:::

:::warning Common pitfalls
- Copying a predecessor account for a joiner and inheriting years of accumulated rights.
- Granting new role access for movers while old role rights stay open indefinitely.
- Relying on forwarded emails for leaver events instead of an authoritative feed.
- Rubber stamping access reviews with long lists and no dormant account checks.
- Ignoring service accounts owned by leavers and their unrotated secrets.
:::

:::exam-lens Exam focus
- Drive joiner, mover and leaver actions from authoritative records with defined times.
- Provision from role templates with approvals matched to entitlement sensitivity.
- Remove old rights for movers and recertify access including dormant accounts.
- Inventory service and shared identities with owners, vaulting and rotation.
- Revoke sessions and tokens at leaving, not only at account deletion.
:::

## Summary

- Identity lifecycle covers request, approval, provisioning, changes, review and removal.
- Joiner, mover and leaver events drive account and access changes within defined times.
- Human resources and contract records are authoritative sources for identity changes.
- Access reviews remove rights that roles no longer need, including dormant entitlements.
- Service and shared accounts need owners, vaulting and rotation like human identities.
