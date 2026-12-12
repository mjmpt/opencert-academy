---
id: itil-l-6.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-6.2]
lang: en
title: "AI governance and capability"
summary: "Explain AI governance and use capability assessment to grow AI use responsibly inside the value system."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI governance does not operate in isolation", "Complexity-Ready ITIL (Version 5)", "automate work, enhance decision-making", "designing, delivering, managing, and improving"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A bank allows business units to adopt AI assistants at speed. Within a quarter, one unit drafts customer letters without review, another feeds contract data into an unapproved tool, and a third reports excellent time savings nobody can audit. The chief risk officer does not ban AI. Instead the bank sets AI governance: approved use cases, data rules, human accountability, risk tiers, and evidence of capability per unit. AI use continues, but now each unit must show the capability to run its use case safely before the scope widens.

## What you need to know

### AI governance directs and controls AI use

AI governance is the system of accountabilities, policies, risk controls, and evidence that directs how AI is selected, deployed, and monitored across products and services. It connects AI decisions to organisational governance so that speed does not outrun oversight, accountability, risk management, and trust. Governance tiers use cases by potential harm: drafting an internal summary needs lighter control than actions that affect customers, money, or regulated records. Governance does not operate in isolation; it plugs into existing service governance, supplier management, and continual improvement.

Select governance options that name owners, risk tiers, data rules, and review evidence. Reject blanket bans and blanket permissions equally.

### The AI capability model assesses readiness to scale

The ITIL AI Capability Model helps an organisation judge where its AI capability is strong or weak before extending AI use. Assessment looks at the practical ability to run AI inside real value streams: leadership and accountability, data quality and access rules, tooling under control, skilled people, and measurement of outcomes and risks. Units score their current capability, identify the weakest element, and improve that element before wider adoption. Capability assessment turns maturity talk into a sequenced investment plan.

Use capability language when a scenario asks what to fix before scaling AI. The weakest assessed element sets the pace, not the strongest.

### Governance plugs into the value system

AI governance activities distribute across the value system. Guiding principles keep use aligned to value and risk appetite. Governance sets policy and escalation thresholds. Value chain activities apply controls where AI assists work, from discovery to support. Management practices own the detail: supplier controls for model providers, security reviews for data flows, and continual improvement that samples AI output quality and retires failing uses. This distribution stops governance from becoming a central bottleneck that teams route around.

Trace an AI control to its value system home. Policy lives in governance. Execution lives in chain activities and practices. Learning lives in continual improvement.

### Evidence keeps AI use trustworthy

Trustworthy AI use produces evidence: inventories of use cases, risk tier decisions, accuracy samples, incident records for AI failures, and periodic capability reviews. Evidence lets leaders widen scope where results hold and narrow it where they do not. The bank case replaced unit level improvisation with a use case register, tiered review, and quarterly capability evidence. Time savings claims survived only where sampling supported them, and two high risk uses moved to human drafting until data quality improved.

Prefer answers that demand registers, samples, and reviews over answers that rely on intentions or vendor claims.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the bank AI governance rollout and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Build AI governance and a capability baseline for bank business units adopting assistants.

1. Register every AI use case with owner, lifecycle activity, data used, and risk tier.
2. Set approval rules per tier: what may auto-run, what needs review, what needs executive sign-off.
3. Assess capability per unit across accountability, data, tooling, skills, and measurement.
4. Fund the weakest capability element first, and hold wider rollout until evidence improves.
5. Sample output quality and log AI incidents inside normal service management records.
6. Review the register quarterly: retire failing uses, widen proven ones, publish the evidence.

```text
register: use case, owner, data, risk tier
rules per tier: auto-run, review, sign-off
capability baseline: accountability, data, tooling, skills, measurement
weakest element funded first
evidence: quality samples, incident log, quarterly review
```

The bank example shows governance as an enabler rather than a brake. Tiered rules let low risk drafting move fast while customer affecting uses earn trust through capability evidence. Capability assessment gives the sequence: fix the weakest element, prove it with samples, then widen scope. That sequence mirrors continual improvement and keeps AI growth inside the value system instead of beside it.

| Governance element | Decision it controls | Evidence it produces |
|---|---|---|
| Risk tiers and approvals | How much oversight each use case needs | Tier decisions recorded per use case |
| Capability assessment | Which weakness to fix before scaling | Baseline scores and funded actions |
| Monitoring and improvement | Whether AI use stays, widens, or stops | Quality samples and incident trends |

## Common pitfalls

- **Governing by slogan.** Rules without registers, tiers, and samples change nothing.
- **Centralising every approval.** Bottleneck governance pushes teams to unapproved tools.
- **Scaling on vendor claims.** Capability evidence from your own data decides scope.
- **Ignoring supplier AI.** Model providers need the same contract and data controls as any supplier.
- **Never retiring a failed use.** Continual improvement must be able to stop an AI assist.

## Exam focus

- Define AI governance as accountability, policy, risk control, and evidence.
- Use the capability model to find the weakest element before scaling AI use.
- Place AI controls inside governance, chain activities, practices, and improvement.
- Demand registers, samples, and reviews as the evidence base for trust.

## Summary

- the bank AI governance rollout Start from the stated outcome, name the owner, and check the record that proves the result.
- **AI governance directs and controls AI use**: AI governance is the system of accountabilities, policies, risk controls, and evidence that directs how AI is selected, deployed, and monitored across products and services.
- **The AI capability model assesses readiness to scale**: The ITIL AI Capability Model helps an organisation judge where its AI capability is strong or weak before extending AI use.
- **Governance plugs into the value system**: AI governance activities distribute across the value system.
- **Evidence keeps AI use trustworthy**: Trustworthy AI use produces evidence: inventories of use cases, risk tier decisions, accuracy samples, incident records for AI failures, and periodic capability reviews.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
