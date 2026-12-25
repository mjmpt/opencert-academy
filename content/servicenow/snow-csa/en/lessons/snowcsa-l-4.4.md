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

**Virtual Agent** provides an enterprise conversational interface built and maintained in **Virtual Agent Designer / Assistant Designer** using modular **Topics** (guided conversations built to complete one clear user goal, such as *"Check the status of your IT ticket"* or *"Reset my password"*). ServiceNow delivers prebuilt ITSM, HRSD, and CSM **Topic templates** maintained cleanly across upgrades. Instead of editing protected out-of-box topics directly or writing complex dialogs from scratch, administrators duplicate a prebuilt Topic, keep the original inactive or untouched as a reference, and tailor prompts, lookup conditions, and handover rules on the copy.

Delegated administration keeps governance focused: `virtual_agent_admin` (and scoped topic authoring roles) manages Topics, Topic Categories, Setup Topics, and conversational configuration without requiring full platform `admin`. Every Topic shares a common set of canvas nodes:

| Topic Building Block | Purpose | Design Failure Symptom |
|---|---|---|
| **User Input Prompts** | Collects one clear piece of information at a time (Text, Static Choice, Reference Choice, Boolean, Date/Time) | Asking 5 questions up front before validating the first causes abandonment |
| **Early Validation & Lookup** | Verifies ticket number or record ownership immediately before branching | Late failures after user effort trigger phone calls |
| **Bot Responses** | Returns structured Cards, Links, Knowledge snippets, or plain status confirmations | Ambiguous replies leave users unsure whether their update saved |
| **Topic Blocks** | Reusable mini-conversation building blocks shared across multiple Topics (analogous to Subflows) | Copy-pasting identical authentication or lookup flows across 15 Topics |
| **Fallback & Live Agent Handover** | Escalates gracefully to a human queue (Agent Chat / Workspace) carrying the **full transcript and collected inputs** | Dropping context forces frustrated users to repeat their ticket number to the live agent |

### Structuring conversations with Setup Topics, Topic Blocks, and early checks

A conversational interface is not a shrunken web form. If a Topic prompts an employee for six consecutive inputs before executing a single lookup, users quit midway when one earlier detail turns out wrong. Design Topics around **one question per turn**, **guided choices** (Static Choice or Dynamic Reference lists showing the user's actual open tickets instead of forcing them to remember `INC0048219`), and **early validation**.

When a user enters or picks a record, validate both **record existence** and **user authorization** immediately. Check that the active user is the `caller_id`, `opened_by`, or authorized watchlist member (respecting standard ACL boundaries) before exposing comments or assignment group details. Repetitive sub-conversations, such as checking business hours, verifying user location, or capturing a structured confirmation, belong inside **Topic Blocks**. Just like Subflows in Workflow Studio, a Topic Block exposes Inputs and Outputs so you update common authentication or feedback logic once and every calling Topic inherits the fix.

### System Topics, NLU intent matching, and graceful Fallback

Behind every individual Topic sits a framework of **System Topics** (configured in Setup Topics) that control Greetings, Topic Discovery, Error Handling, and **Fallback**. When **Natural Language Understanding (NLU)** or **Now Assist** conversational search is enabled, user utterances such as *"where is my laptop ticket"* are matched against Topic intents and entities to launch the right Topic automatically and even pre-fill slots like the ticket category.

When NLU confidence falls below threshold, a user enters an unexpected message twice, or the user explicitly types *"talk to a human"*, the **Fallback Topic** should never reply with an unrecoverable *"I didn't understand"* loop. Instead, offer one concise clarification choice (*"Did you want IT Ticket Status, Software Request, or Live Agent?"*) followed immediately by a clean **Transfer to Live Agent** action. Because ServiceNow routes Live Agent chats through **Advanced Work Assignment (AWA)** and **Agent Chat** queues into **Service Operations Workspace**, passing the bot transcript and collected variables saves the live analyst from asking the user to repeat their problem.

## Multi-channel delivery and honest deflection measurement

- **Channels**: Virtual Agent reaches employees through **Service Portal / Employee Center Web Chat**, **Now Mobile**, and enterprise messaging channels (**Microsoft Teams** and **Slack**) depending on organizational licensing and Conversational Integration setup. Do not assume a Topic tested in Web Chat behaves identically everywhere. Rich HTML links, multi-line cards, and embedded forms render cleanly in Web Chat, whereas Teams and Slack enforce stricter card layouts and character limits. Furthermore, external channels depend on **user identity mapping** linking the Teams or Slack user account to the matching `sys_user` record; unlinked or duplicate email accounts silently break ticket lookups unless tested with ordinary employee accounts across every channel.
- **Intent tuning and Knowledge integration**: Pairing Topics with **AI Search / Knowledge Management** fallback prevents unnecessary dead ends when a user asks a how-to question that already has a clean published Knowledge Article. Present the top concise KB card with a *Did this resolve your issue?* feedback step before offering to open an Incident or transfer to chat.
- **Honest Deflection Analytics**:
  - **Conversation Started is not Deflection**: simply clicking the chat icon, reading the greeting, or abandoning after two prompts represents attempted contact, **not** saved support work.
  - **True Deflection**: a completed self-service Topic (such as resolving a password reset, clearing a locked account, or answering a ticket status inquiry) where the user confirms resolution or exits cleanly and **does not subsequently open an Incident or call the service desk** for the same issue within the tracking window. Publish explicit definitions for *Started*, *Completed*, *Abandoned*, *Transferred to Live Agent*, and *Confirmed Deflected* right alongside executive Conversational Analytics dashboards, and audit top abandoned nodes every week just like Knowledge Feedback Tasks.

```text
Fixed Topic Contract: Check IT Ticket Status
  1. Prompt:   Ask for ticket number (or list user's own open Incidents via Reference Choice).
  2. Validate: Confirm record exists and user has read access (early check).
  3. Respond:  Display Card with State, Assignment group, and latest customer-visible comment.
  4. Act/Exit: Offer "Add a comment" OR "Transfer to Live Agent" (attaching transcript + ticket number).
  5. Test:     Verified in BOTH Service Portal web chat and Microsoft Teams as non-admin employee.
```

Before promoting a new or updated Topic through an Update Set, execute that illustrative validation checklist in a sub-production `TEST` environment by impersonating a non-admin employee. Test both happy-path lookups (for a user with three open Incidents and a user with zero open Incidents) and failure paths (invalid ticket ID, denied record access, or immediate request for a live agent) on both Web Chat and Teams/Slack if active. Confirm that Agent Chat receives the full chat transcript and ticket variable upon escalation.

:::predict Evaluate this dashboard claim before signing off:
A Virtual Agent report shows `1,200` "Ticket Status" conversations started this week, `450` abandoned mid-flow, `350` transferred to Live Agent, and `400` completed with zero follow-up tickets. The slide claims "1,200 deflected calls." What is the honest deflection count?
At most **`400`** (completed self-service resolutions with no follow-up ticket). Abandoned chats (`450`) and Live Agent transfers (`350`) did **not** deflect support work; reporting total starts as deflection hides broken Topics while live desk queues keep rising.
:::

:::warning Common Virtual Agent pitfalls on ServiceNow CSA
- **Building a 10-question form inside a chat bubble**: keep prompts crisp, one question at a time, using Choice/Reference lists instead of error-prone free text wherever possible.
- **Designing a Topic without a Live Agent handover path (or dropping transcript context on transfer)**: creates dead ends that drive callers straight back to the phone queue.
- **Testing a Topic only in Service Portal web chat**: messaging channels like Teams and Slack handle user identity mapping and card rendering differently; test every active channel with non-admin accounts.
- **Counting Conversation Starts as Deflection**: agree and publish clear completion vs fallback definitions with the service owner before presenting deflection ROI.
- **Ignoring prebuilt ITSM Topics and Topic Blocks**: duplicate and configure delivered prebuilt Topics rather than building common IT tasks from scratch.
- **Skipping ownership checks before displaying ticket details**: verify the authenticated chat user is authorized to read the queried record so conversational lookup never leaks restricted Incidents.
:::

:::exam-lens ServiceNow CSA objective snc-4.4 Virtual Agent checklist
- Explain **Virtual Agent Topics**, prebuilt ITSM Topics, **System / Fallback Topics**, reusable **Topic Blocks**, and stepwise prompt + early validation design in **Virtual Agent Designer / Assistant Designer**.
- Configure graceful **Fallback** and **Live Agent handover** that preserves conversation transcript and variables into Agent Chat / Workspace queues.
- Test Topics across every live **Channel** (Service Portal Web Chat, Now Mobile, Microsoft Teams, Slack) including identity mapping, and distinguish **starts**, **completions**, **transfers**, and **honest deflection**.
:::
