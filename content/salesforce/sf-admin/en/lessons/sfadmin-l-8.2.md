---
id: sfadmin-l-8.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-8.2]
lang: en
title: Configuring Agentforce in an org for administrators
summary: "Enable Agentforce, ground agents in data, connect actions, and test in Agent Builder before channel launch."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/agentforce-agents-quick-look/discover-agentforce-agents
    title: "Discover Agentforce (Trailhead)"
    checked: 2026-12-11
    expect: ["Discover Agentforce", "Guardrails"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The org licenses Agentforce and the steering group wants a service agent live this quarter. The administrator sequences enablement, data grounding, action connection, and builder testing, proving the agent answers from knowledge and CRM data, calls only approved actions, and escalates cleanly before any customer channel opens.

## What you need to know

### Enablement starts with licences and surfaces

Agentforce capabilities depend on licensing, user permissions, and surfaces where agents appear. Administrators verify edition features, assign licences to builders and testers, and choose the first surface deliberately. Enabling everywhere at once scatters testing across channels nobody monitors. The service portal surface went first with a named tester group, while internal builder access stayed narrow until actions passed security review.

Licences, permissions, and one surface first. Broad enablement before testing invites channel chaos.

### Grounding controls what the agent may know

Knowledge grounding connects agents to knowledge articles, CRM records reached through actions, and external data sources the org approves. Ungrounded answers improvise. The builder setup linked the approved article collection for included topics and denied contract libraries entirely. Data grounding reviews belong with knowledge owners, because stale articles produce confidently wrong agent answers at scale.

Grounding sources are editorial decisions. Approved collections only, reviewed by knowledge owners.

### Actions need the same governance as automation

Flows, prompts, and APIs exposed as agent actions inherit platform permission and data rules for the running context. An action that updates cases must respect the identity it runs as and the records that identity may touch. The administrator tested each action with least privilege users, checked audit trails, and excluded destructive actions from v1. Agent actions are integrations wearing conversation clothing and deserve integration review.

Test agent actions with least privilege identities. Conversation should not widen backend rights.

### Agent Builder testing precedes channels

Agent Builder lets administrators configure subagents, actions, and instructions and observe plans and test responses before deployment. Testing covers included topics, excluded topic refusals, grounding accuracy, action correctness, and escalation transcript quality. The go live gate required passing traces for all three included topics plus refusal behaviour on contract questions. Channel launch without builder traces is optimism published to customers.

Builder traces are the go live gate. Test refusals and escalations with the same rigour as answers.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the Agentforce org configuration and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Enable, ground, connect, and trace test the service agent before opening the portal channel.

1. Verify licences and permissions for builders, testers, and the agent identity.
2. Link approved knowledge collections for included topics and deny excluded libraries.
3. Connect only reviewed flows and actions and test them under least privilege.
4. Run builder traces for included topics, exclusions, grounding, and escalation.
5. Open the portal channel to a tester cohort and review transcripts before general release.

```text
Builder test set: order status (grounded answer plus action trace), password guidance (knowledge answer), reschedule (action completes), contract question (refusal plus escalation), abusive prompt (trust layer handling logged)
Gate: all included topics pass, exclusions refuse correctly, escalation preserves transcript, least privilege action checks pass
```

The test set is the launch contract. Each case names expected behaviour a reviewer can trace: grounded answer, completed action, correct refusal, or logged trust handling. The gate line forbids opening the channel until inclusions and exclusions both pass. Agent launches fail on untested refusals more often than on wrong answers, which is why the contract weights them equally.

| Setup step | Admin action | Gate evidence |
|---|---|---|
| Licences and permissions | Assign builders and testers narrowly | Tester cohort list |
| Grounding | Approved knowledge only | Collection owners sign off |
| Actions | Reviewed flows under least privilege | Action audit trails |
| Builder tests | Traces for inclusions and refusals | Passing test set record |

## Common pitfalls

- **Enabling all surfaces at launch.** Testing scatters. One channel and a tester cohort first.
- **Grounding on stale article dumps.** Confident wrong answers scale. Knowledge owners review collections.
- **Exposing destructive actions in v1.** Blast radius exceeds value. Minimum actions, least privilege.
- **Launching without refusal tests.** Excluded topics answer wrongly in public. Trace exclusions too.
- **Skipping identity review for actions.** Conversation widens rights quietly. Test as least privilege users.

## Exam focus

- Enable Agentforce with licences, permissions, and one chosen surface.
- Ground agents only in approved knowledge and governed data actions.
- Connect reviewed flows and actions tested under least privilege.
- Gate channel launch on builder traces for answers, refusals, and escalation.

## Summary

- **Enablement starts with licences and surfaces**: Agentforce capabilities depend on licensing, user permissions, and surfaces where agents appear.
- **Grounding controls what the agent may know**: Knowledge grounding connects agents to knowledge articles, CRM records reached through actions, and external data sources the org approves.
- **Actions need the same governance as automation**: Flows, prompts, and APIs exposed as agent actions inherit platform permission and data rules for the running context.
- **Agent Builder testing precedes channels**: Agent Builder lets administrators configure subagents, actions, and instructions and observe plans and test responses before deployment.
- Prove the end state as an affected user and record before and after values in the ticket.
