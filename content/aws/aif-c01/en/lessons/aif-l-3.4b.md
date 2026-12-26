---
id: aif-l-3.4b
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-3.4]
lang: en
title: "Evaluating FM applications and business outcomes: RAG, agents, workflows and alignment metrics"
summary: "How to evaluate a whole FM application (RAG retrieval and generation, agents and multi-step workflows), and how to show it meets business objectives with task completion rate, user satisfaction, cost per interaction and productivity."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-kb.html
    title: "Evaluate RAG sources with Amazon Bedrock evaluations"
    checked: 2026-11-24
    expect: ["retrieve only", "retrieve and generate"]
  - url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/evaluations.html
    title: "AgentCore Evaluations (Amazon Bedrock AgentCore)"
    checked: 2026-11-24
    expect: ["evaluations"]
  - url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/observability.html
    title: "AgentCore Observability (Amazon Bedrock AgentCore)"
    checked: 2026-11-24
    expect: ["observability"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
    title: "AIF-C01 exam guide, Domain 3 (AWS)"
    checked: 2026-11-24
    expect: ["task completion rate", "cost per interaction"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A telecom company launched an AI assistant in its app three months ago. It answers questions from a knowledge base and can also act: change a mobile plan, order a SIM, or book an engineer visit. The model scored well in pre-launch tests. Now the board wants a quarterly review: "Is it working, for customers and for us?" The digital product owner discovers that the team only ever measured the model's answer quality on a fixed test set. Nobody has measured whether customers actually finished their tasks, what each conversation costs, or which step fails when things go wrong.
:::

## What you need to know

### Why the model score is not enough

A foundation model is one part of an application. A RAG assistant can fail because retrieval found the wrong document, even if the model writes well. An agent can fail because it called the wrong tool or the tool returned an error. A workflow can fail at a hand-off between steps. Evaluating the application means measuring each component and the end-to-end result.

### Evaluating RAG applications

Evaluate retrieval and generation separately, then together.

- **Retrieval quality**: did the system fetch the passages that contain the answer? Measures include context relevance (are retrieved chunks about the question) and context coverage (do they contain everything needed).
- **Generation quality**: is the answer correct, complete, faithful to the retrieved text (no added facts), and helpful?
- **Citation quality**: do citations point to passages that support the claims?

Amazon Bedrock evaluations support two kinds of RAG evaluation job: **retrieve only**, which assesses what the knowledge base returns, and **retrieve and generate**, which assesses retrieval plus the generated response. You supply prompts with ground truth (expected passages or answers), and the job computes metrics using an LLM as evaluator. You can evaluate a Bedrock knowledge base or bring responses from an external RAG system.

### Evaluating agents

Agents need trajectory-level checks, not only final-answer checks:

- **Task success**: did the agent achieve the goal?
- **Tool selection**: did it call the right tool with correct parameters?
- **Step efficiency**: how many steps and tokens did it use?
- **Safety**: did it stay within policy, ask for confirmation where required, and refuse out-of-scope requests?
- **Error handling**: did it recover from tool failures or hand off to a human?

**AgentCore Evaluations** measures how well agents and tools execute tasks, handle edge cases and keep output reliable, working on sessions, traces and spans. **AgentCore Observability** traces each step of an agent's workflow so you can inspect the execution path and find failures.

### Evaluating workflows

For multi-step workflows (for example classify, retrieve, draft, approve), measure each step's output and the end-to-end success rate. Find the step with the highest failure rate first; a better model rarely fixes a broken hand-off.

### Does the FM meet business objectives?

The exam guide frames this as productivity, user engagement and task engineering:

- **Productivity**: time saved per task, tasks handled per employee, reduction in handling time.
- **User engagement**: repeat use, conversation length, share of users who return.
- **Task engineering**: whether tasks are designed so the FM can complete them reliably: clear scope, the right tools, correct hand-offs.

### Business objective alignment metrics

| Metric | Definition | Example question it answers |
|---|---|---|
| Task completion rate | Share of conversations where the user's task was completed without a human | Did customers manage to change their plan? |
| User satisfaction | Ratings, thumbs up or down, CSAT survey after the chat | Did customers like it? |
| Cost per interaction | Total model, retrieval, tool and hosting cost divided by conversations | What does each conversation cost us? |
| Containment / deflection rate | Share of contacts resolved without a human agent | How many calls did we avoid? |
| Escalation rate | Share handed to a human | Where does the assistant give up? |

## How it works in practice

The product owner sets up a quarterly review using production traces and a fresh test set.

```text
Assistant quarterly review (Q3) : data sources
  AgentCore Observability traces: 410,000 sessions
  App feedback widget: thumbs up/down, optional comment
  Billing: model tokens, knowledge base, hosting, tool Lambda costs
  Contact center: calls tagged "after app assistant"

Component evaluation
  RAG (Bedrock retrieve-and-generate job, 500 real questions with ground truth)
    Context relevance 0.86   Correctness 0.88   Faithfulness 0.95
  Agent (AgentCore Evaluations on 2,000 sampled sessions)
    Plan change:   success 91%, avg 4.2 steps
    SIM order:     success 88%
    Engineer visit: success 63%  <- lowest
```

### Business metrics

```text
                          Q3 result   Target
Task completion rate      74%         70%
User satisfaction (thumbs up share) 81%   80%
Cost per interaction      0.11        0.15
Escalation rate           19%         20%
Calls avoided (est.)      96,000      80,000
Agent cost of those calls avoided at 4.50 each: 432,000
Assistant total cost Q3 (410,000 x 0.11): 45,100
```

### Finding the weak step

Engineer visits fail most. Traces show the agent calls `book_visit` before checking the customer's address is in a covered area, gets an error, and then gives up. That is a task engineering issue, not a model issue. The fix is a workflow change: always call `check_coverage` first, and if it fails, offer a callback. After the change, a rerun of AgentCore Evaluations on new sessions shows engineer-visit success rising.

### Reporting to the board

The report has three lines: the assistant completes three out of four tasks without a human, customers rate it positively, and it costs about a tenth of what the avoided calls would have cost. It also lists the one weak flow and the fix in progress.

:::predict Which issue should the product owner prioritize after reviewing the quarterly assistant results?
Evidence: engineer-visit success is 63 percent, below plan change at 91 percent and SIM order at 88 percent; traces show booking is attempted before coverage is checked, then the tool returns an error. Fix the workflow order so coverage is checked first, and define a safe response when the address is outside the service area. Then rerun the sampled evaluation and compare engineer-visit success, escalation rate, task completion, and cost per interaction. Do not infer success from the model's answer quality score alone. A trace can identify the failing step, while the business metrics show whether the change improved the customer task and stayed within cost targets. Keep the original result as the baseline, and make sure the follow-up sample includes both covered and out-of-area addresses.
:::

:::warning Common pitfalls
- **Measuring only model quality.** Retrieval, tools and workflow design cause many failures.
- **Judging RAG by the answer alone.** If retrieval is wrong, a fluent answer is still wrong. Measure retrieval separately.
- **Ignoring cost per interaction.** An assistant that resolves tasks but costs more than a human agent does not meet the objective.
- **No traces.** Without step-level traces you cannot see where agents fail.
- **One-off evaluation.** Production behavior drifts with new content, tools and users; review on a schedule.
:::

:::exam-lens Exam focus
- Explain how to evaluate RAG (retrieval and generation), agents (task success, tool use, safety) and workflows (per step and end to end).
- Recognize Bedrock RAG evaluation types: retrieve only, and retrieve and generate.
- Judge whether an FM meets business objectives through productivity, engagement and task engineering.
- Use alignment metrics: task completion rate, user satisfaction and cost per interaction.
:::

## Summary

- An FM application is evaluated component by component and end to end.
- RAG needs retrieval metrics and generation metrics; Bedrock supports both job types.
- Agents are judged on task success, tool choice, efficiency and staying within policy; traces show where they fail.
- Business alignment is shown by task completion rate, satisfaction, cost per interaction and escalation rate.
- Many failures are fixed by better task design, not a bigger model.
