---
id: snowcsa-l-5.5
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-5.5]
lang: en
title: "Apply Security Center guidance and shared responsibility"
summary: "Use Security Center tools and hardening guidance, patch promptly, and separate customer duties from ServiceNow duties."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/platform-security/security-center/sec-center-v2.html
    title: "Security Center (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["tools that help your organization maintain the security of your ServiceNow"]
  - url: https://www.servicenow.com/docs/r/platform-security/security-center/best-practices.html
    title: "General security guidelines (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Shared Responsibility Model defines the partnership"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An audit finds instances with default settings, unpatched platform versions, and administrator accounts shared between three engineers. The administrator works the hardening list with the security team: Security Center findings triaged, settings applied in test, patching scheduled, and shared accounts replaced with named accounts. The ticket closes with evidence per finding, not with a claim that security is handled.

## What you need to know

### Security Center consolidates the security tooling

ServiceNow Security Center is an application that consists of tools that help an organisation maintain the security of the instance. Its hardening tool reduces risk by limiting weaknesses that could be exploited and implements recommended settings to secure the instance further. Scanners and auditor checks surface findings in one console instead of scattered reports. Administrators run the checks on a schedule, triage by risk, and track closure in tickets, because a finding list nobody works is audit evidence against the team rather than protection for it.

Findings without owners are liabilities. Triage every Security Center result into tickets.

### Hardening settings are applied, tested, and recorded

General security guidance covers hardening settings, patch installation as soon as possible, and reviewing the shared security model. Settings change instance behaviour, so each one is tested in a lower instance with the affected features exercised. Some settings trade convenience for protection, such as stricter session or import behaviour, and owners must accept those trades explicitly. The record per setting states old value, new value, test evidence, and rollback, matching the property discipline from instance configuration work.

Test hardening settings low. Record before and after values like any property change.

### Patching is a customer action on a vendor cadence

Install patches and platform updates as soon as possible is the guidance posture, because unpatched instances carry known weaknesses with published exploits. Patching windows still need testing for customisations, but delay measured in quarters is a risk decision that belongs to the security owner, not to habit. Administrators track patch level per instance in the estate inventory, so audit questions about version coverage answer from data. Clone and upgrade testing exist to make patching fast enough to be prompt.

Patch delay is a risk decision with an owner. Track version per instance.

### Responsibility is shared by design

The Shared Responsibility Model defines the partnership between ServiceNow and the customer, both with specific responsibilities. In practical terms the customer configures instance security, identities, roles, and data practices, while ServiceNow secures the platform infrastructure and provides security tooling. Colocation and cloud providers carry their own facility responsibilities beside both parties. Audit conversations fail when each side assumes the other owns a control, so administrators map every finding to its owner on day one and record the mapping in the security ticket.

Map every finding to its owner on day one. Assumed ownership is how controls fall between parties.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the audit hardening cycle and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Work one audit cycle: scan in test, apply two hardening settings, schedule patching, and replace a shared account.

1. Run Security Center checks in the test instance and export the finding list.
2. Triage findings by owner: customer configuration versus platform responsibility.
3. Apply the two highest risk settings in test with before and after values recorded.
4. Replace the shared administrator account with named accounts and group roles.
5. Record patch level per instance and the scheduled patch window in the ticket.

```text
Findings triaged: customer-owned settings 6, platform items referred 2
Applied in test: hardening settings with before/after values
Accounts: shared admin retired, named admins via group roles
Patching: test instance first, production window booked
```

The audit entry assigns every line an owner and an evidence state. Referred platform items are recorded as referrals with identifiers, not silently dropped, which is how the shared model stays honest in both directions.

| Duty area | Customer owns | ServiceNow owns |
|---|---|---|
| Instance configuration | Roles, ACLs, hardening settings | Platform capabilities and tooling |
| Identities | Accounts, groups, authentication policy | Platform identity services |
| Patching action | Scheduling and testing windows | Patch availability and guidance |
| Infrastructure | Use of platform within policy | Datacentre and platform operation |

## Common pitfalls

- **Scans run once for the audit.** Findings decay immediately. Schedule checks and own the queue.
- **Hardening production without test evidence.** Settings change behaviour. Prove low first.
- **Shared administrator accounts.** Attribution dies. Named accounts with group roles instead.
- **Patching by habit delay.** Unpatched weaknesses are published knowledge. Schedule prompts windows.
- **Assuming the vendor owns customer configuration.** Roles and ACLs are customer duties in the shared model.

## Exam focus

- Use Security Center as the finding source of truth.
- Apply hardening settings with test evidence and recorded values.
- Patch promptly with tested windows per instance.
- Map duties explicitly under the shared responsibility model.

## Summary

- The audit hardening cycle comes first: read the current state before changing anything.
- **Security Center consolidates the security tooling**: ServiceNow Security Center is an application that consists of tools that help an organisation maintain the security of the instance.
- **Hardening settings are applied, tested, and recorded**: General security guidance covers hardening settings, patch installation as soon as possible, and reviewing the shared security model.
- **Patching is a customer action on a vendor cadence**: Install patches and platform updates as soon as possible is the guidance posture, because unpatched instances carry known weaknesses with published exploits.
- **Responsibility is shared by design**: The Shared Responsibility Model defines the partnership between ServiceNow and the customer, both with specific responsibilities.
- Prove the end state with a fresh check as the affected user where access is involved.
