---
id: sfadmin-l-8.1b
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-8.1]
lang: en
title: Agent types, actions, and reasoning in practice
summary: "Distinguish service, sales, employee, and commerce agents and the actions they chain through platform tools."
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

Marketing wants a campaign agent, sales wants lead qualification, and support wants case resolution, all described as the same chatbot in planning emails. The administrator separates agent types by job, maps each to topics and actions built from flows and data, and shows which existing platform assets become agent capabilities without rebuilding the org automation estate.

## What you need to know

### Agent types follow jobs, not channels

Prebuilt and customisable agents include service agents resolving cases, sales development agents qualifying inbound leads and booking meetings, sales coaches practising pitches, merchandisers, buyer agents, personal shoppers, campaign optimisers, and employee agents supporting staff tasks. The type names the job and its topic library. Planning that confuses a coach with a cold outreach agent misassigns data access and success measures from the first meeting.

Agent type is the job definition. Wrong type means wrong topics, data, and metrics.

### Actions reuse flows, prompts, and code

Agent actions execute through flows for multi step platform work, prompt templates grounded in data, Apex for custom logic, and APIs for external systems. Existing flows become actions when their inputs and outputs suit agent calls. The lead qualification design reused the enrichment and booking flows already trusted by reps, adding agent facing guards for consent and data minimisation. Reuse beats greenfield agent logic for behaviour teams already audited.

Inventory existing flows and prompts as candidate actions. Audited automation beats fresh agent logic.

### Reasoning chains classification into action

At runtime the engine receives the trigger, classifies topic, retrieves grounded knowledge, plans steps, calls actions in sequence, and responds within guardrails. Watching traces for one order status conversation showed classification, order lookup action, and reply composition as separate inspectable steps. Admins debug agents by tracing those steps, topic by topic, instead of shouting at the model quality in general terms during incident calls.

Debug agents step by step through traces. General quality complaints hide topic faults.

### Assistive tools differ from autonomous agents

Copilots assist employees inside their workflow with drafts and summaries under human control. Autonomous agents operate on channels with customers or prospects and hand off to humans when needed. Confusing the two in scoping sets wrong expectations about supervision and risk. The employee support agent for HR questions ran assisted internally, while the portal service agent ran autonomously with strict topics. One programme, two risk postures, labelled honestly.

Label assistive versus autonomous honestly. Supervision expectations differ by design.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the agent type map and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Map three requested agents to types, topics, actions, and supervision postures.

1. Name the job per request and match it to the correct agent type and topic library.
2. Inventory existing flows, prompts, and APIs as reusable actions with input output checks.
3. Trace one conversation per type through classification, grounding, action, and reply.
4. Label each agent assistive or autonomous with supervision and escalation rules.
5. Present the map with data access per agent for security review.

```text
Service Agent: topics case help and order status, actions case lookup flow and knowledge grounding, autonomous with human queue escalation
SDR Agent: topics prospect questions and meeting booking, actions enrichment flow and calendar action, autonomous with rep handoff
Employee Agent: topics HR policy and IT help, actions knowledge search and ticket creation, assistive with employee confirmation
```

The map assigns each request a type, topics, actions, and posture in one line per agent. Reused flows appear by name so reviewers see audited automation becoming agent capability. Supervision labels separate autonomous customer facing work from assistive internal help. Security review then checks data access per line instead of debating agents in the abstract.

| Agent type | Job | Supervision |
|---|---|---|
| Service Agent | Resolve customer cases | Autonomous, human escalation |
| SDR Agent | Qualify leads, book meetings | Autonomous, rep handoff |
| Sales Coach | Practise pitches internally | Assistive to reps |
| Employee Agent | Staff support tasks | Assistive with confirmation |

## Common pitfalls

- **Calling every agent a chatbot.** Types carry jobs and measures. Name the job first.
- **Building greenfield agent logic.** Audited flows already work. Inventory and reuse actions.
- **Debugging model quality in general.** Traces name faulty topics. Debug step by step.
- **Hiding autonomous customer contact as assistance.** Risk labels must be honest. Supervise accordingly.
- **Sharing one data scope across agents.** Each job needs minimal data. Review access per agent.

## Exam focus

- Match agent types to jobs with matching topics and measures.
- Reuse flows, prompts, Apex, and APIs as governed agent actions.
- Trace reasoning through classification, grounding, actions, and replies.
- Label assistive and autonomous agents with honest supervision.

## Summary

- **Agent types follow jobs, not channels**: Prebuilt and customisable agents include service agents resolving cases, sales development agents qualifying inbound leads and booking meetings, sales coaches practising pitches, merchandisers, buyer agents, personal shoppers, campaign optimisers, and employee agents supporting staff tasks.
- **Actions reuse flows, prompts, and code**: Agent actions execute through flows for multi step platform work, prompt templates grounded in data, Apex for custom logic, and APIs for external systems.
- **Reasoning chains classification into action**: At runtime the engine receives the trigger, classifies topic, retrieves grounded knowledge, plans steps, calls actions in sequence, and responds within guardrails.
- **Assistive tools differ from autonomous agents**: Copilots assist employees inside their workflow with drafts and summaries under human control.
- Prove the end state as an affected user and record before and after values in the ticket.
