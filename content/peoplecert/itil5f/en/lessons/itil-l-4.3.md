---
id: itil-l-4.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.3]
lang: en
title: "Governance and its enabling activities"
summary: "Explain governance, its purpose, and the activities that enable it."
origin: ai-draft
sources:
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["Alignment between governance, practices and continual improvement", "Holistic thinking across people, technology and partners"]
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An energy retailer discovers that regional teams approved their own supplier contracts, data retention exceptions, and weekend system changes for two years. Each decision made local sense, yet the organisation cannot answer who accepted total risk or whether regulators will see one coherent position. The board asks for governance that directs and oversees without turning every operational choice into a committee item, and for the enabling activities that keep direction real: policies, decision rights, performance review, and audit evidence.

## What you need to know

### Governance directs, oversees, and accounts

Governance is the means by which an organisation directs and controls its activities. It sets direction aligned to strategy, defines decision rights and limits, oversees performance and risk, and ensures accountability. Governance does not run daily operations, and confusing oversight with execution slows both. The retailer failure is a governance failure precisely because local execution continued happily while total direction and accountability vanished.

Classify board level direction, limits, and assurance as governance. Classify running a change or closing a ticket as execution inside governance limits.

### Enabling activities make governance usable

Governance works through enabling activities: defining structures and decision rights, setting policies, planning and prioritising, monitoring performance, managing risk, and ensuring compliance evidence. Each activity needs an owner and a rhythm. Prioritisation connects strategy to limited capacity. Monitoring connects outcomes to corrections. Risk and compliance activity connects appetite to decisions that approach limits.

In a scenario, look for the missing enabling activity. Unapproved contracts point to decision rights. Surprise findings point to monitoring or evidence gaps.

### Thresholds make governance operational

Governance becomes real at thresholds: spend limits, risk levels, error budgets, and escalation triggers that everyone can quote without phoning a committee. Below threshold, teams act and learn. Above it, defined forums decide quickly with the right evidence. Thresholds replace both micromanagement and abdication. The absence of thresholds explains a familiar pattern in reviews: many people informed, nobody authorised, decisions arriving after the damage.

In scenarios, look for the number or condition that forces escalation. Governance without thresholds is commentary.

### Governance reviews its own thresholds

Thresholds age. A spend limit set when projects were small chokes normal work years later, while a risk threshold written before a new regulation permits behaviour the organisation no longer accepts. Periodic governance review retires stale thresholds, adds missing ones, and checks that escalation paths still reach people with authority to decide. Governance that never reviews itself turns from enabler into archaeology that teams route around.

Schedule threshold reviews with the same seriousness as audits. Stale guardrails are worse than none because they lend false confidence.

### Governance balances freedom and control

Good governance grants operational freedom inside explicit limits and reserves exceptions for accountable decision makers. Too little governance produces the retailer pattern of invisible local commitments. Too much produces queues where every small choice waits for senior blessing. The balance is risk based: routine work inside policy flows freely, boundary cases escalate with evidence, and patterns of exceptions trigger policy review.

Choose risk based escalation over universal approval or universal freedom. Exam options reward the middle path with named limits and exception owners.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the retailer governance reset and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Design the retailer governance reset with decision rights, limits, and assurance rhythm.

1. Inventory existing local approvals and classify each by risk, cost, and regulatory exposure.
2. Publish decision rights: what regions decide alone, what needs central consent, what the board reserves.
3. Set policy limits for contracts, retention exceptions, and weekend changes with named exception owners.
4. Create a monthly performance and risk review that reads outcomes, exceptions, and audit evidence together.
5. Route repeated exceptions into policy review so limits learn instead of merely blocking.
6. Record every reserved decision in the governance register with rationale and review date.

```text
decision rights: regional, central, board reserved
limits: contracts, retention, weekend change
monitoring: outcomes, exceptions, audit evidence
risk appetite: stated, exceptions owned
review rhythm: monthly, policy learning included
```

The reset restores direction without nationalising every choice. Regions keep speed inside published limits. Exceptions gain owners and evidence. Repeated exceptions teach the policy where reality has moved, which keeps governance legitimate instead of theatrical.

| Governance element | Question answered | Failure when absent |
|---|---|---|
| Direction | Where are we heading? | Local plans drift apart |
| Decision rights | Who may decide what? | Untraceable approvals |
| Limits and policies | What freedom exists? | Hidden risk accumulation |
| Monitoring and assurance | Is it working lawfully? | Surprise audit findings |

## Common pitfalls

- **Confusing governance with operations.** Oversight that runs tasks slows execution and blurs accountability.
- **Approving everything centrally.** Universal queues teach teams to hide decisions instead.
- **Setting limits with no owners.** Unowned exceptions become the real policy within weeks.
- **Monitoring without consequences.** Reviews that never change limits or funding are theatre.
- **Ignoring repeated exceptions.** Patterns signal policy that reality has outgrown.

## Exam focus

- Separate governance direction and oversight from operational execution.
- Name decision rights, policy limits, and exception owners in governance answers.
- Use risk based escalation inside clear limits.
- Close the loop from monitoring evidence to policy learning.

## Summary

- the retailer governance reset Start from the stated outcome, name the owner, and check the record that proves the result.
- **Governance directs, oversees, and accounts**: Governance is the means by which an organisation directs and controls its activities.
- **Enabling activities make governance usable**: Governance works through enabling activities: defining structures and decision rights, setting policies, planning and prioritising, monitoring performance, managing risk, and ensuring compliance evidence.
- **Thresholds make governance operational**: Governance becomes real at thresholds: spend limits, risk levels, error budgets, and escalation triggers that everyone can quote without phoning a committee.
- **Governance reviews its own thresholds**: Thresholds age.
- **Governance balances freedom and control**: Good governance grants operational freedom inside explicit limits and reserves exceptions for accountable decision makers.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
