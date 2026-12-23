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

:::brief Self-Service Escalation: Virtual Agent Ticket-Status Chat Loops Users Into Dead Ends
Password-reset chats deflect dozens of calls a week, yet users asking "Check the status of my IT ticket" get trapped in a validation loop and abandon chat without ever reaching a live agent. Fixing conversational self-service requires structured **Virtual Agent Topics**, **early input validation**, **context-preserving Live Agent handover**, **multi-channel identity testing**, and **honest deflection analytics**.
:::

## How Virtual Agent Topics work in ServiceNow

**Virtual Agent** provides an enterprise conversational bot built and customized in **Virtual Agent Designer / Assistant Designer** using modular **Topics** (guided conversations solving one specific user goal, such as *"Check the status of your IT ticket"* or *"Reset my password"*). ServiceNow ships prebuilt ITSM/HR/CSM **Topic templates** that administrators duplicate and tailor rather than coding from scratch:

| Topic Building Block | Purpose | Design Failure Symptom |
|---|---|---|
| **User Input Prompts** | Collects one clear piece of information at a time (Text, Static Choice, Reference Choice, Boolean) | Asking 5 questions up front before validating the first causes abandonment |
| **Early Validation & Lookup** | Verifies ticket number or record ownership immediately before branching | Late failures after user effort trigger phone calls |
| **Bot Responses** | Returns structured Cards, Links, Knowledge snippets, or plain status confirmations | Ambiguous replies leave users unsure whether their update saved |
| **Topic Blocks** | Reusable mini-conversation building blocks shared across multiple Topics (analogous to Subflows) | Copy-pasting identical authentication or lookup flows across 15 Topics |
| **Fallback & Live Agent Handover** | Escalates gracefully to a human queue (Agent Chat / Workspace) carrying the **full transcript and collected inputs** | Dropping context forces frustrated users to repeat their ticket number to the live agent |

## Multi-channel delivery and honest deflection measurement

- **Channels**: Virtual Agent runs across **Service Portal web chat**, **Now Mobile**, and enterprise messaging channels (Microsoft Teams, Slack) depending on licensing and integration configuration. Because user authentication and identity resolution differ across web vs Teams/Slack, **always test every Topic on every enabled channel** with ordinary user accounts.
- **Intent matching & Natural Language Understanding (NLU) / Now Assist**: maps natural user phrases ("where is my laptop ticket") to the right Topic; when confidence falls below threshold or a user asks for a human, the **Fallback Topic** routes smoothly to Live Agent Chat.
- **Honest Deflection Analytics**:
  - **Conversation Started != Deflection**: merely opening chat or abandoning halfway does **not** count as deflection.
  - **True Deflection**: a completed self-service Topic (such as resolving a password reset or answering a status query) where the user **did not subsequently open an Incident or call the desk** for the same issue. Publish exact completion and fallback definitions right beside executive chat dashboards, and review failed/abandoned Topics weekly just like Knowledge Feedback Tasks.

```text
Fixed Topic Contract: Check IT Ticket Status
  1. Prompt:   Ask for ticket number (or list user's own open Incidents via Reference Choice).
  2. Validate: Confirm record exists and user has read access (early check).
  3. Respond:  Display Card with State, Assignment group, and latest customer-visible comment.
  4. Act/Exit: Offer "Add a comment" OR "Transfer to Live Agent" (attaching transcript + ticket number).
  5. Test:     Verified in BOTH Service Portal web chat and Microsoft Teams as non-admin employee.
```

:::predict Evaluate this dashboard claim before signing off:
A Virtual Agent report shows `1,200` "Ticket Status" conversations started this week, `450` abandoned mid-flow, `350` transferred to Live Agent, and `400` completed with zero follow-up tickets. The slide claims "1,200 deflected calls." What is the honest deflection count?
At most **`400`** (completed self-service resolutions with no follow-up ticket). Abandoned chats (`450`) and Live Agent transfers (`350`) did **not** deflect support work; reporting total starts as deflection hides broken Topics while live desk queues keep rising.
:::

:::warning Common Virtual Agent pitfalls on ServiceNow CSA
- **Building a 10-question form inside a chat bubble**: keep prompts crisp, one question at a time, using Choice/Reference lists instead of error-prone free text wherever possible.
- **Designing a Topic without a Live Agent handover path (or dropping transcript context on transfer)**: creates dead ends that drive callers straight back to the phone queue.
- **Testing a Topic only in Service Portal web chat**: messaging channels like Teams and Slack handle user identity and card rendering differently; test every active channel.
- **Counting Conversation Starts as Deflection**: agree and publish clear completion vs fallback definitions with the service owner.
- **Ignoring prebuilt ITSM Topics and Topic Blocks**: duplicate and configure delivered prebuilt Topics rather than building common IT tasks from scratch.
:::

:::exam-lens ServiceNow CSA objective snc-4.4 Virtual Agent checklist
- Explain **Virtual Agent Topics**, prebuilt ITSM Topics, reusable **Topic Blocks**, and stepwise prompt + early validation design in **Virtual Agent Designer / Assistant Designer**.
- Configure graceful **Fallback** and **Live Agent handover** that preserves conversation context/variables into Agent Chat queues.
- Test Topics across every live **Channel** (Service Portal, Mobile, Teams/Slack) and distinguish **starts**, **completions**, **fallbacks**, and **honest deflection**.
:::
