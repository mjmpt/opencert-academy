---
id: aplus-l-2-4.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.2]
lang: en
title: "Change management basics"
summary: "How change management works: documented requests, purpose and scope, risk analysis, test results, rollback plans, approval by a change advisory board, maintenance windows, implementation and post-change review."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/128/final
    title: "NIST SP 800-128 Guide for Security-Focused Configuration Management"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5 Security and Privacy Controls"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
  - url: https://www.comptia.org/en-us/certifications/a/core-2-v15/
    title: "CompTIA A+ Core 2 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1202"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

On a Tuesday at 11:00, a technician updated the firmware of the office's core switch "because the update was available". The switch rebooted, took 12 minutes to come back, and the call center lost every call during that time. Nobody had approved the change, there was no rollback plan, and the update changed a default VLAN setting that broke two printers. Change management exists to prevent exactly this.

## What you need to know

### Why change management

Most outages come from changes. A change process makes sure that changes are planned, reviewed, scheduled at a low-impact time, tested, reversible and documented. It also gives the business a say in when disruption happens.

### Elements of a change request

| Element | What it contains |
|---|---|
| Documented business process | The standard way changes are requested and approved |
| Purpose of the change | Why it is needed (security fix, new feature, end of support) |
| Scope | What systems, sites and users are affected |
| Change type | Standard (pre-approved, routine), normal (needs review), emergency (urgent fix) |
| Date and time | Proposed maintenance window |
| Affected systems and impact | Downtime, users affected, dependencies |
| Risk analysis | Risk level (low, medium, high), what could go wrong |
| Test results | Evidence from a test or pilot environment |
| Rollback plan | How to undo the change if it fails, and the decision point |
| Implementation plan | Step-by-step actions and owner |
| Change board approval | Sign-off from the change advisory board (CAB) or approver |
| End-user acceptance | Confirmation from users that the change works for them |
| Post-change review | Was it successful? Any issues? Lessons learned |

### Change types

- **Standard changes** are low-risk, routine and pre-approved (for example, adding a user to a standard group, replacing a toner).
- **Normal changes** follow the full process.
- **Emergency changes** fix urgent problems such as an actively exploited vulnerability or an outage. They may be approved quickly by a smaller group, but are documented and reviewed afterward.

### Change advisory board (CAB)

A CAB reviews normal changes, checks risk, schedules, conflicts with other changes and business events, and approves or rejects. In small organizations, the CAB may be the IT manager plus a business representative.

### Maintenance windows

A maintenance window is an agreed time for changes, such as Sunday 06:00 to 08:00, when impact is lowest. Users are informed in advance. Change freezes may apply around critical business periods such as financial year end.

### Configuration management

After a change, update configuration records, diagrams and baselines so documentation matches reality. Unrecorded changes cause confusion in later troubleshooting.

### Communicating changes to users

Users accept planned disruption much better than surprises. A good change notice says what will change, when, how long it will take, what users will notice, what they should do (save work, restart, sign in again) and who to contact. Send it early enough to plan around, usually a few days before, and send a short reminder on the day. After the change, confirm it is complete and say how to report problems. For changes that alter how people work, such as a new sign-in method, add a short guide with screenshots.

### Rollback in practice

A rollback plan is only useful if it was thought through before the change. It names the point at which the team decides to roll back (for example, "if phones are not working by 06:40"), the exact steps, the time they take, and how to confirm the system is back to normal. Configuration backups taken just before the change, VM snapshots and the previous firmware image are common rollback tools. Practice rollbacks in a test environment for high-risk changes.

### Standard changes catalog

Keep a short list of approved standard changes with their steps: adding a printer, installing approved software, resetting a VPN profile. Technicians can perform these without CAB review, which keeps the process light and the CAB's time for real risks.

## How it works in practice

How the switch firmware update should have gone:

```text
Change request CR-2026-118
Purpose:    Firmware 17.9.4 fixes a security vulnerability on the core switch
Scope:      Core switch SW-CORE-01; all wired users, phones, printers
Type:       Normal
Risk:       Medium (reboot required; config defaults may change)
Testing:    Applied to spare lab switch; release notes reviewed: default VLAN behavior changes
            -> add explicit VLAN config before upgrade
Window:     Sunday 06:00 to 07:00; call center closed
Plan:       1 back up running config; 2 add explicit VLAN settings; 3 upload firmware;
            4 reboot; 5 verify ports, VLANs, phones, printers
Rollback:   If not verified by 06:40, boot previous firmware image and restore config
Approval:   CAB on Wednesday; business owner (call center manager) agrees
Comms:      Email to staff Thursday; status page during window
Post-review: Monday stand-up; update network documentation with new firmware version
```

### Emergency change example

A critical vulnerability in the VPN appliance is being actively exploited. The IT manager approves an emergency change by phone, the patch is applied the same evening, and the change is documented and reviewed at the next CAB meeting. Speed is allowed; skipping documentation is not.

### Working with the process

Change management works when it is proportionate. Too much paperwork for small changes makes people avoid the process. Use standard changes for routine work, keep forms short, and give the CAB clear information so approvals are quick. Track failed changes and the reasons, because repeated failures show where testing or planning needs work.

Review the change calendar each week so related changes do not collide in the same window.

Record conflicts and their resolution in the change log.

## Common pitfalls

- **Making changes "because the update was available"** during business hours.
- **No rollback plan**, or one that was never tested.
- **Skipping release notes**, missing changed defaults.
- **Not updating documentation** after the change.
- **Treating every change as an emergency** to avoid the CAB.

## Exam focus

- Explain the elements of change management: documented process, purpose, scope, risk analysis, test results, rollback plan, change board approval, end-user acceptance, implementation and review.
- Distinguish standard, normal and emergency changes.
- Explain maintenance windows, change freezes and the CAB's role.

## Summary

- Most outages come from changes; plan them.
- Every normal change has purpose, scope, risk, test results, rollback and approval.
- Schedule changes in agreed maintenance windows and inform users.
- Emergency changes move fast but are documented and reviewed.
- Update documentation after every change.
