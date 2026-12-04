---
id: ccna-l-5.1
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.1]
lang: en
title: "Agentic AI in network operations"
summary: "What AI agents do differently from chatbots, where they help network operations teams, how to evaluate an agent's recommendation, and the controls that keep agents safe in production networks."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://learn.microsoft.com/en-us/azure/architecture/ai-ml/guide/ai-agent-design-patterns
    title: "AI agent orchestration patterns (Microsoft Learn)"
    checked: 2026-11-25
    expect: ["agent"]
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "AI Risk Management Framework (NIST)"
    checked: 2026-11-25
    expect: ["AI RMF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A managed service provider pilots an AI agent in its network operations center. At 09:40 an alert fires for packet loss on a branch WAN link. Within two minutes the agent has pulled interface counters from the branch router, compared them with yesterday's baseline, checked the change calendar and the carrier's status page, and posted a summary in the ticket: "CRC errors rising on Gi0/0/0 since 08:55. No changes scheduled. Carrier reports no incident. Likely physical layer fault. Proposed action: shut and re-enable the interface, then open a carrier ticket." The NOC lead asks the CCNA engineer on shift to evaluate the recommendation before anyone acts.

## What you need to know

### From chatbot to agent

| | Generative AI assistant | Agentic AI system |
|---|---|---|
| Starts from | A question you type | A goal or a trigger, such as an alert |
| Works with | What you paste into the conversation | Tools it can call: device APIs, monitoring, ticketing, documentation |
| Steps | Answers once | Plans steps, acts, observes results, decides the next step |
| Output | Text for a person to use | Findings, recommendations, and sometimes actions |

An **agent** combines a language model with **tools** and a loop: plan, call a tool, read the result, repeat until the goal is met or it needs a person. Some agents only recommend. Others are allowed to act. Several agents can also work together, for example one that collects data and one that checks compliance, which is called orchestration.

The CCNA v2.0 exam expects you to understand this role and to evaluate output and recommendations from agentic AI and network assistants.

### Where agents help network operations

- **Triage**: correlate alerts, logs and recent changes into one incident summary, so the engineer starts with context.
- **Troubleshooting**: run read-only commands across many devices quickly and compare them with baselines.
- **Documentation**: summarize topology, neighbors and configuration differences.
- **Change preparation**: draft configuration changes with pre-checks, post-checks and rollback for human review.
- **Compliance**: check configurations against standards and report drift.
- **Reporting**: write shift handovers and incident timelines from tickets and logs.

### Why human review stays essential

Language models can produce confident answers that are wrong. In networking this shows up as **hallucinated** commands or features that do not exist on a platform, wrong assumptions about topology, or a correct diagnosis with a risky fix. Agents also act on the data they can reach. If a tool returns stale or partial data, the conclusion can be wrong even if the reasoning is sound.

### How to evaluate an agent's recommendation

| Check | Question to ask |
|---|---|
| **Evidence** | Does it cite the outputs it used, and do they really show what it claims? |
| **Completeness** | Did it look at both ends of the link, and at logs as well as counters? |
| **Scope** | Does the action affect only the problem, or more, such as a global command? |
| **Risk and rollback** | What could go wrong, and how do we undo it? Is it inside a change window? |
| **Accuracy** | Is every command valid on this platform and release? |
| **Policy** | Does the action need approval under the change process? |

### Controls for safe agents

- **Least privilege**: give agents read-only accounts by default. Write access requires a human approval step.
- **Guardrails**: allowed command lists, no changes on critical devices without a ticket, rate limits on actions.
- **Logging and audit**: record every tool call, input and result, so actions can be reviewed.
- **Data handling**: do not send secrets such as keys, passwords or SNMP communities to external AI services without approval.
- **Risk management**: frameworks such as the NIST AI Risk Management Framework help an organization decide where AI is acceptable and how to monitor it.

### Levels of autonomy

It helps to describe an agent by how much it may do on its own. At the lowest level it only observes and summarizes. Next it recommends actions that a person carries out. Then it can carry out actions after a person approves each one. At the highest level it acts on its own within narrow, pre-approved limits, such as opening a ticket or collecting extra logs. Most network teams keep agents at the first two levels for production devices and move up one level at a time, only for low-risk actions with a tested rollback.

## How it works in practice

The engineer reviews the agent's summary against the evidence.

```text
Agent claim                          Engineer check                         Result
CRC errors rising since 08:55        show interfaces Gi0/0/0 on the branch   Confirmed: CRC 4,812, input errors rising
No changes scheduled                 Change calendar                         Confirmed
Carrier reports no incident          Carrier portal                          Confirmed
Likely physical layer fault          Far-end counters (carrier CPE)          Not checked by the agent
Shut and re-enable the interface     Risk review                             Drops all branch traffic; no evidence it helps
```

### The engineer's decision

```text
Branch# show interfaces GigabitEthernet0/0/0 | include CRC|errors|duplex
  Full-duplex, 1000Mb/s, media type is SFP
     4812 input errors, 4812 CRC, 0 frame, 0 overrun, 0 ignored
Branch# show logging | include Gi0/0/0
```

The counters support a physical problem. The proposed shut and re-enable would cause a short outage and does not fix a dirty optic or a damaged cable. The engineer rejects that step, accepts the carrier ticket, and adds a better action: ask the branch contact to reseat and clean the fiber connector in an agreed window, then clear the counters and watch them.

### Feeding back

The engineer records the review in the ticket and flags to the platform team that the agent should also query the far-end device before concluding a physical fault. Over time, these reviews tune the agent's playbooks. The agent keeps its read-only role until the team has reviewed enough of its recommendations to trust a narrow set of automatic actions.

## Common pitfalls

- **Treating an agent's summary as proof.** Check the evidence it cites.
- **Giving agents write access on day one.** Start read-only with human approval for changes.
- **Accepting commands without checking the platform.** Hallucinated or wrong-release syntax is a real risk.
- **Sending full configurations with secrets to an external AI service.**
- **Skipping logging.** Without a record of tool calls, nobody can audit what the agent did.

## Exam focus

- Describe what makes an AI system agentic: goals, tools, planning and actions.
- Identify network operations tasks where agents help.
- Evaluate an agent's recommendation for evidence, scope, risk and accuracy.
- Recommend controls: least privilege, human approval, guardrails, logging and data handling.
- Recognize hallucination as a reason to verify AI output.

## Summary

- An agent plans, calls tools, observes results and works toward a goal; a chatbot only answers.
- Agents speed up triage, troubleshooting, documentation, change preparation and compliance checks.
- Every recommendation needs checking against device output, scope, risk and platform syntax.
- Read-only access, human approval and full logging keep agents safe.
- Sensitive data stays out of AI services unless policy allows it.
