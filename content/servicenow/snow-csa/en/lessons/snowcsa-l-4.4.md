---
id: snowcsa-l-4.4
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-4.4]
lang: en
title: "Use Virtual Agent topics and channels"
summary: "Design Virtual Agent topics that complete real tasks, route failures to humans gracefully, and measure deflection honestly."
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/conversational-interfaces/virtual-agent/create-virtual-agent-topic.html
    title: "Creating a Virtual Agent topic (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create and modify Virtual Agent topics"]
  - url: https://www.servicenow.com/docs/r/it-service-management/now-assist-for-it-service-management-itsm/itsm-va-prebuilt-topics.html
    title: "ITSM Virtual Agent prebuilt topics (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Check the status of your IT ticket"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The chat channel deflects password resets well, but ticket status questions loop users back to the start, and frustrated users abandon chats mid flow. The administrator reviews topic design: the status topic must collect the ticket number once, validate it, and offer a human handover with context attached. After the fix, failed topics carry conversation summaries into live agent queues instead of forcing users to repeat themselves.

## What you need to know

### Topics are guided conversations with an objective

Use the Assistant Designer asset library to create and modify Virtual Agent topics, which are conversations built to meet a specific objective or goal. A prebuilt status topic lets users check the status of a ticket by collecting the ticket identifier and progress through questions one at a time. Good topics ask one thing at a time, validate inputs, and confirm completion in plain words. A topic that collects five answers up front and then fails validation on the fifth has designed frustration into the happy path.

One question at a time, validated early, confirmed at the end.

### Channels decide where users meet the agent

Virtual Agent conversations run in web chat and messaging integrations such as common team chat platforms, depending on licence and configuration. Channel choice affects identity, authentication, and what user context the topic receives. A topic tested only in web chat can fail in a messaging channel where the sender identity resolves differently. Administrators test topics per channel with test user accounts, following the same audience proof discipline as dashboards.

Test topics in every live channel with the identities users actually arrive with.

### Handover is a designed outcome, not a failure

When a topic cannot complete the task, the conversation should offer a human path that carries collected answers and context into the agent queue. Users repeat themselves when handover drops context, and repeat questions are the churn that chat programmes promise to remove. Fallback behaviour, apology wording, and escalation thresholds are configuration decisions owned by the service team. A topic with no graceful exit is a wall, and walls in self service channels generate phone calls.

Design the exit before the happy path. Handover must carry context.

### Analytics show deflection only with honest definitions

Topic analytics count starts, completions, and fallbacks, but deflection claims need a definition: a completed password reset topic that prevented a ticket counts, while an abandoned status check that becomes a ticket counts against. Teams that report starts as deflection inflate success while queues grow. Administrators agree the measurement with the service owner, publish the definitions beside the dashboard, and review failed topics weekly like knowledge feedback, because topics decay when processes change underneath them.

Starts are not deflection. Define completion and handover honestly beside the numbers.

Verification means proving the instance state, not remembering the clicks you made. Re-open the record, list, dashboard, or rule you changed for the ticket status topic fix and compare each field with the ticket requirement: the exact table, field name, state value, role, or filter condition. Then check the second view that proves the same fact from a different side, for example the list beside the form, the email log beside the notification definition, or an impersonated user beside an administrator account. Check neighbours too. A new filter must not hide records for another team, a role added to a group reaches every member of that group, and a business rule that updates the same record can loop until the transaction fails. Record before and after values with the date and the user who made the change, because an auditor will ask who changed the configuration and why long after the ticket closes. When two views disagree, trust the stored record and the access rules evaluated on the server over what one browser happened to show, then fix the layer that feeds the mistaken view. Finish by asking what a fresh login, a new browser session, or the next import run will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a sound configuration from a lucky session.

## How it works in practice

Fix the ticket status topic with validation and human handover, then measure one week of runs honestly.

1. Run the status topic in test with a valid ticket number and with an invalid one.
2. Add early validation and a single confirmation step at the end of the topic.
3. Configure handover so collected answers attach to the live agent conversation.
4. Test the topic in the second live channel with a test user identity.
5. Record completion and fallback definitions beside the analytics view.

```text
Topic: Check IT ticket status (fixed)
Flow: ask number -> validate -> show status -> offer update or agent
Handover: context and answers attached to live chat
Measure: completions and fallbacks per week, definitions published
```

The topic contract names validation point, handover behaviour, and measurement definitions. Those three decisions are what separate a deflecting topic from a chat shaped dead end.

| Topic part | Purpose | Failure symptom |
|---|---|---|
| Prompt sequence | Collects inputs one at a time | Early abandonment |
| Validation | Catches bad input before actions | Late errors after user effort |
| Fallback and handover | Routes uncompleted work to humans | Repeated questions in queues |
| Analytics definitions | Honest deflection reporting | Inflated success, growing queues |

## Common pitfalls

- **Collecting long forms up front in chat.** Users abandon. Ask stepwise and validate early.
- **Dropping context at handover.** Agents restart the conversation. Attach answers to the queue item.
- **Testing one channel only.** Identities differ per channel. Prove each live surface.
- **Reporting starts as deflection.** Publish completion definitions or the metric lies.
- **Leaving topics untouched while processes change.** Topics decay like articles. Review failures weekly.

## Exam focus

- Design topics as objective driven stepwise conversations.
- Validate inputs early and confirm outcomes plainly.
- Build handover with context as a first class outcome.
- Measure deflection with published honest definitions.

## Summary

- The ticket status topic fix comes first: read the current state before changing anything.
- **Topics are guided conversations with an objective**: Use the Assistant Designer asset library to create and modify Virtual Agent topics, which are conversations built to meet a specific objective or goal.
- **Channels decide where users meet the agent**: Virtual Agent conversations run in web chat and messaging integrations such as common team chat platforms, depending on licence and configuration.
- **Handover is a designed outcome, not a failure**: When a topic cannot complete the task, the conversation should offer a human path that carries collected answers and context into the agent queue.
- **Analytics show deflection only with honest definitions**: Topic analytics count starts, completions, and fallbacks, but deflection claims need a definition: a completed password reset topic that prevented a ticket counts, while an abandoned status check that becomes a ticket counts against.
- Prove the end state with a fresh check as the affected user where access is involved.
