---
id: sfadmin-l-8.2b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-8.2]
lang: en
title: Monitoring agents, feedback, and continuous tuning
summary: "Monitor agent conversations, collect feedback, tune topics and grounding, and retire failing behaviour safely."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/agentforce-agents-quick-look/discover-agentforce-agents
    title: "Discover Agentforce (Trailhead)"
    checked: 2026-12-11
    expect: ["Discover Agentforce", "Guardrails"]
  - url: https://www.salesforce.com/agentforce
    title: "Agentforce (Salesforce)"
    checked: 2026-12-11
    expect: ["Agentforce", "autonomous"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Three months after launch the service agent resolves simple cases well but misclassifies billing questions, answers from a superseded refund article, and frustrates customers who repeat themselves to reach a human. The administrator reviews conversation evidence, tunes topic descriptions and grounding, adjusts escalation triggers, and retires the stale content with knowledge owners signing the change.

## What you need to know

### Observability turns conversations into evidence

Agent observability surfaces conversation traces, topic classification, actions taken, grounding sources, and outcomes for review. Tuning without traces is opinion trading. The billing misclassifications clustered in traces where customers described charges without the word billing, which a description rewrite fixed. Evidence first also separates model behaviour from broken actions and stale knowledge, three faults with three different owners.

Traces separate topic, knowledge, and action faults. Tune the layer the evidence names.

### Feedback loops need owners and cadence

Customer ratings, human agent takeover notes, and tester reviews feed weekly tuning sessions with topic and knowledge owners. Unowned feedback piles become launch anniversary excuses. The administrator instituted a standing review with service, knowledge, and platform owners, a ranked fix list, and release notes per tuning change. Agent quality is an operating habit, and the exam tests picking the cadence over the one off launch project mindset.

Weekly owned review beats launch enthusiasm. Rank fixes from traces and takeover notes.

### Escalation triggers protect customer patience

Repeated failed intents, negative sentiment signals, explicit human requests, and excluded topics should escalate with transcript preserved. Customers repeating themselves twice became the threshold after takeover notes showed patience exhausted by the second loop. Tuning escalation is tuning trust: early escalation annoys efficient users, late escalation enrages everyone. Thresholds belong in the review data, not in launch guesses.

Escalate on repetition and explicit requests with transcripts. Tune thresholds from takeover evidence.

### Retiring content is part of tuning

Superseded articles must leave grounding collections when policies change, with owners archiving rather than deleting history. The refund article fault ended when knowledge owners retired the old version and the collection review joined release checklists. Agent answers inherit editorial discipline, so stale content faults are knowledge governance faults wearing agent clothing during incident bridges.

Retire stale grounding content through knowledge governance. Agents amplify editorial drift.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the agent tuning cadence and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Review traces weekly, tune topics and grounding, fix escalation thresholds, and retire stale knowledge. The review sheet routes every fault class to a named owner, because tuning sessions without owners produce discussion instead of releases customers can actually feel improving week to week.

1. Pull recent traces grouped by topic outcome, grounding source, and action result.
2. Rewrite misclassifying topic descriptions from customer wording in traces.
3. Retire superseded knowledge from grounding with owner sign off.
4. Tune escalation triggers from repetition and takeover evidence.
5. Release tuning notes and remeasure resolution and escalation quality.

```text
Weekly review inputs: trace samples per topic, grounding source list, action success counts, takeover notes
Fix classes: topic description rewrite, knowledge retirement, action guard, escalation threshold
Release note per change: owner, trace evidence, expected metric movement, review date
```

The review sheet converts conversation evidence into owned fix classes. Each class routes to the right owner: topics to the agent builder, knowledge to article owners, actions to flow owners, thresholds to service leadership. Release notes tie every tuning change to trace evidence and a metric expectation. Agents improve measurably when reviews run on this sheet instead of launch nostalgia.

| Signal | Fault layer | Tuning owner |
|---|---|---|
| Wrong topic chosen | Topic descriptions | Agent builder |
| Stale answer given | Grounding collection | Knowledge owner |
| Action fails mid flow | Connected automation | Flow owner |
| Customer repeats self | Escalation threshold | Service leadership |

## Common pitfalls

- **Tuning from opinions without traces.** Evidence names the fault layer. Review traces weekly with owners.
- **Leaving superseded articles grounded.** Agents repeat retired policy confidently. Retire through knowledge governance.
- **Waiting through three repetitions.** Patience ends at the second loop. Escalate on repetition with transcript.
- **Fixing topics for knowledge faults.** Layers differ. Route each fix class to its owner.
- **Treating launch as the finish line.** Quality decays without cadence. Standing review with release notes.

## Exam focus

- Monitor agents through traces, outcomes, and grounding sources.
- Tune topics, knowledge, actions, and escalation by evidence class.
- Retire stale grounded content with knowledge owner governance.
- Run weekly owned reviews with release notes per tuning change.

## Summary

- **Observability turns conversations into evidence**: Agent observability surfaces conversation traces, topic classification, actions taken, grounding sources, and outcomes for review.
- **Feedback loops need owners and cadence**: Customer ratings, human agent takeover notes, and tester reviews feed weekly tuning sessions with topic and knowledge owners.
- **Escalation triggers protect customer patience**: Repeated failed intents, negative sentiment signals, explicit human requests, and excluded topics should escalate with transcript preserved.
- **Retiring content is part of tuning**: Superseded articles must leave grounding collections when policies change, with owners archiving rather than deleting history.
- Prove the end state as an affected user and record before and after values in the ticket.
