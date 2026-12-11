---
id: itil-l-6.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-6.1]
lang: en
title: "AI and the product and service lifecycle"
summary: "Define AI, AI maturity, GenAI, and agentic AI, and explain how AI assists lifecycle work and automation."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI-enabled environments", "manage digital products and services"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["automate work, enhance decision-making", "designing, delivering, managing, and improving"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A retailer pilots a support copilot that summarises incidents, drafts knowledge articles, and suggests probable causes from past records. Early results lift first response quality, but the same tool also writes confident wrong answers into tickets when the underlying records are thin. The service owner creates rules for where AI may draft, where it may act, and where a person must decide. The lesson is practical: AI assists lifecycle activities in specific places, and the value depends on data quality, oversight design, and maturity of use, not on the model alone.

## What you need to know

### Core AI terms used in ITIL (Version 5)

Artificial intelligence covers systems that perform tasks which shift with context, such as classifying a ticket, predicting a failure, or summarising a record. Generative AI produces new content such as draft text, code, or summaries from patterns in training data. Agentic AI goes further: agents plan multi-step actions, call tools, and pursue a goal with limited human direction per step. AI maturity describes how reliably an organisation uses these capabilities, from experimentation through governed routine use. Keeping the four terms separate stops scenarios from crediting a draft generator with autonomous action.

Match the term to the capability in the scenario. Drafting text is generative. Chaining tool calls toward a goal is agentic. Reliability of routine use is maturity.

### Where AI assists lifecycle activities

AI can assist discovery by clustering demand and spotting emerging patterns in tickets and feedback. In design it can summarise options and model impacts. During build and transition it can draft content, tests, and release notes for human review. In operation it can triage, correlate events, and predict degradation before consumers notice. Delivery and support gain from copilots that assemble context for agents. Each assist keeps a named human accountable for the decision that affects consumers, contracts, or records.

For each lifecycle activity, name the AI assist and the human decision that remains. Assists prepare evidence and drafts. People own commitments and exceptions.

### Automation with guardrails, not abdication

AI leveraged across the value chain works best inside designed guardrails: approved data sources, confidence thresholds, review queues for low confidence output, and audit trails of prompts, sources, and actions. Automation should start where errors are cheap and reversible, such as summarisation, then extend as evidence grows. The retailer case wrote wrong summaries into records because drafts entered official tickets without review thresholds. Guardrails converted the same tool from a liability into a measured assist with sampled quality checks.

Prefer options that pair automation with thresholds, review, and audit. Reject options that remove human oversight from consumer affecting decisions.

### AI maturity grows through governed routine use

Immature AI use experiments tool by tool with no shared data rules, no quality measures, and no owner. Maturing use standardises approved tools, trains staff, measures accuracy and time saved, and feeds errors back into data and prompt quality. At higher maturity, AI assists are part of normal value streams with owners, metrics, and incident routes when the assist itself fails. Maturity is therefore an organisational property, not a model version. Buying a stronger model does not skip the governance and data work.

Judge maturity claims by evidence of standards, measures, and ownership. A pilot success alone does not prove mature routine use.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the retail support copilot and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Set guardrails for a support copilot across lifecycle activities in a retail service operation.

1. Inventory where the copilot drafts, summarises, classifies, or acts, activity by activity.
2. Set confidence thresholds: auto-accept only reversible low risk output, queue the rest for review.
3. Require source links in every draft so agents can verify or discard the suggestion quickly.
4. Sample reviewed output weekly for accuracy, and log errors against data quality causes.
5. Extend automation step by step as sampled accuracy and time savings hold up.
6. Give the copilot an owner, an incident route, and a kill switch owned by a named person.

```text
assist: ticket summary draft (source linked)
auto-accept: low risk, high confidence, reversible
review queue: low confidence or consumer affecting
measure: accuracy sample, minutes saved, error causes
guardrail: owner, audit log, kill switch
```

The pattern to remember is assist, threshold, evidence. AI earns wider scope by measured performance inside guardrails, activity by activity. That pattern also protects the value chain: operate and support gain speed from summarisation and triage, while accountability stays with named people for decisions that change records, commitments, or consumer outcomes.

| Lifecycle activity | Example AI assist | Human control that remains |
|---|---|---|
| Discover | Cluster demand and spot emerging failure patterns | Choose which patterns become funded work |
| Design and build | Draft specifications, tests, and release notes | Approve content before it becomes official |
| Operate and support | Triage, correlate events, summarise records | Own consumer decisions and exceptions |

## Common pitfalls

- **Crediting drafts with decisions.** Generative output proposes. Accountable people dispose.
- **Automating before measuring.** Unmeasured automation scales errors as efficiently as wins.
- **Skipping source links.** Unverifiable drafts slow agents down and poison records.
- **Calling a pilot mature use.** Maturity needs standards, measures, and owners, not demos.
- **Letting agents write official records unchecked.** Audit trails and thresholds prevent quiet corruption.

## Exam focus

- Define AI, GenAI, agentic AI, and AI maturity without mixing their scopes.
- Place an AI assist in the right lifecycle activity and name the remaining human decision.
- Select guardrails: thresholds, review queues, source links, and audit trails.
- Judge maturity by governed routine use and measured results, not tool purchases.

## Summary

- the retail support copilot Start from the stated outcome, name the owner, and check the record that proves the result.
- **Core AI terms used in ITIL (Version 5)**: Artificial intelligence covers systems that perform tasks which shift with context, such as classifying a ticket, predicting a failure, or summarising a record.
- **Where AI assists lifecycle activities**: AI can assist discovery by clustering demand and spotting emerging patterns in tickets and feedback.
- **Automation with guardrails, not abdication**: AI leveraged across the value chain works best inside designed guardrails: approved data sources, confidence thresholds, review queues for low confidence output, and audit trails of prompts, sources, and actions.
- **AI maturity grows through governed routine use**: Immature AI use experiments tool by tool with no shared data rules, no quality measures, and no owner.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
