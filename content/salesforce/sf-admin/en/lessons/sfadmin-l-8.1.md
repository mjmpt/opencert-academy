---
id: sfadmin-l-8.1
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-8.1]
lang: en
title: Agentforce concepts administrators must explain
summary: "Explain autonomous agents, reasoning, guardrails, and channels so business teams set sane expectations."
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
  - url: https://help.salesforce.com/s/articleView?id=005298966&language=en_US&type=1
    title: "Salesforce Certified Platform Administrator Exam Guide (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Version: Exam questions align to Summer ’25", "Agentforce: 8%"]
  - url: https://help.salesforce.com/s/articleView?id=ai.agent_setup_enable.htm&language=en_US&type=5
    title: "Set Up Your Agent (Salesforce Help)"
    checked: 2026-12-23
    expect: ["November 2026", "Agentforce Studio"]
  - url: https://help.salesforce.com/s/articleView?id=ai.agent_topics_add_custom.htm&language=en_US&type=5
    title: "Create a Custom Subagent (Salesforce Help)"
    checked: 2026-12-23
    expect: ["April 2026", "subagents"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Stakeholder scoping ticket: setting realistic expectations for an Agentforce launch
An executive expects an **Agentforce** agent to replace the entire customer service desk on day one, while the support manager worries the AI will invent refund promises or answer legal contract questions inaccurately. As the Salesforce Administrator, you need to explain **autonomous agents**, **Topics**, **Actions**, **Guardrails**, **grounding**, and the **Einstein Trust Layer** in plain operational terms, and scope a narrow, measurable pilot before enabling customer-facing channels.
:::

## How Agentforce differs from legacy menu chatbots

Traditional rule-based chatbots force customers down rigid decision trees (`Press 1 for Billing, Press 2 for Orders`). The moment a customer asks two questions in one sentence or phrases something slightly differently, the bot fails and transfers immediately.

An **Agentforce agent** is an **autonomous AI application** powered by the **Atlas Reasoning Engine**. Instead of matching exact keywords, it receives a user message or event trigger, interprets intent, classifies the request into an approved **Topic**, grounds its reasoning in trusted CRM and Knowledge data, plans multi-step **Actions** (Flows, Prompt Templates, Apex, or APIs), checks **Guardrails**, and either answers/completes the request or **escalates cleanly to a human agent**.

```oca-walkthrough
{
  "id": "sfadmin-l-8-1-agentforce-grounding",
  "mode": "flow",
  "platform": "Salesforce Agentforce",
  "title": "Agentforce reasoning, grounding, and Einstein Trust Layer flow",
  "caption": "How an autonomous Agentforce agent processes a request safely inside topics, trusted data grounding, and guardrails.",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce, Agentforce, and Einstein Trust Layer are trademarks of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "nodes": [
    {"id": "input", "label": "Customer Message", "sub": "Web, Chat, or Voice"},
    {"id": "trust", "label": "Einstein Trust Layer", "sub": "Mask PII & Guardrails"},
    {"id": "reason", "label": "Atlas Reasoning", "sub": "Select Topic & Plan"},
    {"id": "action", "label": "Grounded Action", "sub": "Flow / Knowledge / Audit"}
  ],
  "steps": [
    {"label": "1. Receive Request", "note": "A customer asks about order status inside the Help Center messaging channel.", "activeNodes": ["input"]},
    {"label": "2. Trust & PII Protection", "note": "The Einstein Trust Layer applies PII masking, prompt-injection defense, and zero-data-retention policies before calling the LLM.", "activeNodes": ["trust"]},
    {"label": "3. Classify Topic & Plan", "note": "Atlas matches the request to the Order Lookup Topic using clear scope and natural-language instructions, never straying into excluded contract topics.", "activeNodes": ["reason"]},
    {"label": "4. Execute & Ground", "note": "The agent runs authorized Flows/Prompt Templates grounded in live CRM and Knowledge data, validates output for toxicity/accuracy, and logs an audit trail.", "activeNodes": ["action"]}
  ]
}
```

## Five core concepts every admin must explain clearly

| Concept | Plain-language explanation for stakeholders | Why admins care |
|---|---|---|
| **Topics** | Focused categories of jobs the agent is allowed to handle (e.g., `Order Status`) | Clear Topic descriptions steer accurate intent classification |
| **Instructions** | Natural-language guardrails inside a Topic telling the agent what to do and avoid | Prevents off-policy promises (e.g., "Never approve refunds over $100") |
| **Actions** | Approved Salesforce capabilities the agent can invoke (Flows, Prompt Templates, Apex) | Reuses existing automation and strictly obeys Salesforce permissions |
| **Grounding** | Supplying trusted CRM records, Knowledge articles, or Data Cloud context into prompts | Reduces hallucination / invention by anchoring answers in real company data |
| **Einstein Trust Layer** | Built-in security boundary (data masking, toxicity checks, zero data retention, audit) | Protects customer PII and ensures enterprise compliance |

Notice how this immediately answers the executive's concern and the support manager's fear: **autonomous means planned action inside explicit boundaries, not unlimited discretion**. Simply **excluding** Legal/Contract questions as an unsupported Topic (and adding an escalation instruction whenever a customer mentions lawyers, contracts, or outages) is a legitimate, enforceable guardrail.

## Channels shape identity, data access, and escalation

Agents meet users across multiple **channels**: public **Service Portal / Web Messaging**, **SMS / WhatsApp**, **Slack / internal CRM Copilot surfaces**, and **Voice**. Always pick **one narrow channel** for your initial pilot:

- A **public customer-facing Service Agent** must strictly verify identity before exposing order details and must only use approved Knowledge articles and tightly scoped Flows.
- An **internal Employee Agent** runs inside the authenticated employee's own Salesforce user context, obeying their Profile, Permission Sets, FLS, and record sharing automatically.

The current creation path is App Launcher > **Agentforce Studio** > **Agents**, then open the **new Agentforce Builder** for the selected agent. Distinguish it from the Legacy Agentforce Builder that remains in Setup for existing agents. Since April 2026, Salesforce calls the former **Topics** **subagents**; this lesson keeps both terms because the Summer ’25 exam guide uses Topics. Since November 2026, Agentforce is enabled by default for standard orgs with Agentforce access, and the enablement switch was removed from the Agentforce Agents Setup page. Government Cloud is an exception to that change.

:::warning Never launch an Agentforce pilot without a clean human escalation path
Every autonomous agent encounters requests outside its configured Topics (angry VIP escalations, billing disputes, novel bugs). Always define clear escalation instructions routing out-of-scope conversations directly to an **Omni-Channel** human support queue with the full transcript attached so customers never repeat themselves.
:::

:::predict A support manager worries that sending a customer's `Case.Description` (containing an email address and credit-card-like numbers) to an LLM through Agentforce will store customer data on an external AI vendor's training servers. What Agentforce security layer prevents that?
The **Einstein Trust Layer**. It masks sensitive PII before requests leave Salesforce, applies zero-data-retention agreements with external model providers (so prompts are not stored or used to train external models), checks responses for toxicity, and records an audit log inside Salesforce.
:::

## Scope a measurable first pilot

Guide leadership to pick **one** high-volume, low-risk use case first (for example, `Order Status Lookup` or `Password Reset Guidance`), document three explicit Topics to include and three Topics to exclude, verify grounding sources (published Knowledge articles), and define success metrics: **deflection/resolution rate**, **CSAT**, **escalation accuracy**, and **zero off-policy promises**.

## Prepare your org data before enabling autonomous agents

One honest operational truth every Salesforce Administrator should share with executives early is simple: **AI agents amplify the quality of your existing CRM and Knowledge data.**

If your Knowledge base contains three conflicting return-policy articles, an Agentforce agent grounded in those articles can give inconsistent answers. If Account addresses, Contact emails, and Order statuses sit half-empty or duplicated across three Accounts, Flow Actions returning lookup results will look unreliable even when the reasoning engine works perfectly.

Use this concise pre-pilot readiness checklist with stakeholders before touching Agent Builder:

- **Clean Knowledge articles**: archive outdated drafts, eliminate duplicate policies, and standardize titles and summaries in clear customer language.
- **Audit core CRM fields**: verify the key fields an Agent Action reads (Order Status, Tracking Number, Warranty End Date) are reliably populated and up to date.
- **Confirm permissions and sharing**: plan the exact minimal **Permission Set** the Agent User (or Employee Agent) requires before wiring any Flows.
- **Agree on measurable success criteria**: define baseline human resolution time, target deflection rate, CSAT floor, and escalation accuracy before launch day.

Setting clear expectations early protects both customer trust and your team's credibility while delivering a focused pilot executives can measure confidently.

## Align Security, Legal, and Support leadership before build

Successful **Agentforce** rollouts start with clear cross-functional alignment rather than jumping straight into Agent Builder. Schedule a single 45-minute kickoff with four stakeholders and capture written sign-off on each boundary:

- **Support Operations**: approves the first scoped **Topics**, target deflection rate, CSAT floor, and **Omni-Channel** human escalation queues.
- **Legal & Compliance**: confirms excluded high-risk topics (contracts, regulatory advice, billing disputes), approves grounding Knowledge articles, and reviews **Einstein Trust Layer** zero-data-retention safeguards.
- **Security & IT**: defines least-privilege **Agent User** Permission Sets, confirms PII masking policies, and approves channel authentication rules.
- **Salesforce Administrator**: owns Topic/Action design, sandbox QA, Reasoning Trace reviews, and ongoing versioned tuning.

Clear ownership up front prevents scope creep, accelerates security approval, and ensures everyone evaluates the pilot against the exact same operational metrics.

As teams move from pilot planning into sandbox configuration, keep expectations anchored in concrete operational milestones: start with narrow **read-only lookup Topics**, expand to **guided Case creation** only after grounding accuracy and escalation routing pass QA, and gate every customer-facing channel behind explicit security, legal, and support sign-off. Treat every autonomous agent as a governed enterprise application rather than a set-and-forget chatbot. Document every included Topic, excluded Topic, grounding Knowledge category, and Omni-Channel escalation queue inside a shared governance brief so stakeholders stay aligned through every future sprint.

Keep the pilot kickoff brief concise and revisit it during every sprint review as business teams discover new questions customers actually ask. Expanding strictly after proving accuracy, grounded answers, clean escalations, and measurable CSAT keeps stakeholder trust high and reduces support surprises when broader channels launch later in the year.

Re-check this configuration inside a sandbox after every major seasonal Salesforce release before promoting changes to production.

:::exam-lens Know Topics, Actions, Grounding, and the Einstein Trust Layer
Exam questions on Agentforce concepts test: **autonomous reasoning** vs rigid keyword bots; **Topics** (classification + scope); **Instructions** (natural-language guardrails); **Actions** (Flows, Prompt Templates, Apex); **Grounding** in trusted CRM/Knowledge/Data Cloud records; and the **Einstein Trust Layer** (PII masking, toxicity detection, zero data retention, audit logging).
:::
