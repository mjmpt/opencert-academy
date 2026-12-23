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
  - url: https://help.salesforce.com/s/articleView?id=005298966&language=en_US&type=1
    title: "Salesforce Certified Platform Administrator Exam Guide (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Version: Exam questions align to Summer ’25", "Agentforce: 8%"]
  - url: https://help.salesforce.com/s/articleView?id=ai.agent_builder_studio.htm&language=en_US&type=5
    title: "Access Agentforce Studio and the New Agentforce Builder (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Agentforce Studio", "Manage AI Agents"]
  - url: https://help.salesforce.com/s/articleView?id=ai.agent_topics_add_custom.htm&language=en_US&type=5
    title: "Create a Custom Subagent (Salesforce Help)"
    checked: 2026-12-23
    expect: ["April 2026", "subagents"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Design ticket: selecting agent types, Actions, and reasoning instructions
After leadership approves the Agentforce pilot, two departments request agents at once: Support wants a customer-facing **Service Agent** checking shipment status on the Help Center portal, and Sales Ops wants an internal **Employee Agent** summarizing key risks from open Opportunities before executive forecast calls. You need to pick the right **Agent Type**, design reusable **Agent Actions** (Flow vs Prompt Template vs Apex), write unambiguous **Reasoning Instructions**, and prevent overlapping Topic descriptions from misrouting conversations.
:::

## Match Agent Types to their audience and security context

Salesforce provides prebuilt **Agent Types** (templates) tailored to distinct audiences. Choosing the right template saves configuration time and ensures the agent runs under the proper **identity and permission model**:

| Agent Type | Audience | Security / Access model | Common pilot use case |
|---|---|---|---|
| **Agentforce Service Agent** | External customers (authenticated or guest) | Dedicated **Agent User** with tightly scoped Permission Sets | Order lookup, return policy Q&A, creating Cases |
| **Agentforce Employee Agent / Copilot** | Internal Salesforce users | Logged-in **Employee's own** Profile, Permission Sets, and Sharing | Summarizing Opportunities, drafting emails, updating notes |
| **Agentforce Sales / SDR Agent** | Prospects & inbound Leads | Governed Sales actions & Lead/Campaign access | Qualifying inbound web Leads, booking discovery meetings |

Pay extra attention to the **Agentforce Service Agent** security model. Because external customers do not hold internal Salesforce licenses, the Service Agent executes its Flows and data lookups under a dedicated **Einstein Agent User** record. Grant that Agent User **strictly least-privilege Permission Sets** (for example, `Read` only on `Order__c` and published `Knowledge`, never `Modify All Data` or HR custom objects).

## Choose the right backend mechanism for each Agent Action

Inside **Agent Builder**, an Agent's real work happens through **Actions**. Admins can build Actions from three Salesforce tools:

- **Flow Actions (Autolaunched Flows)**: best for structured, deterministic business processes with inputs and outputs (for example, `Look Up Order by Number`, `Verify Return Eligibility`, or `Create Tier 2 Escalation Case`). Reuses existing declarative skills cleanly.
- **Prompt Template Actions (Prompt Builder)**: best for unstructured synthesis, drafting, or summarization (for example, `Summarize Open Opportunity Risks` or `Draft Friendly Renewal Follow-Up`). Always ground Prompt Templates using merge fields, Flows, or **Data Cloud Retrievers** for Knowledge articles.
- **Apex Actions (`@InvocableMethod`)**: best when complex external API parsing, multi-object calculations, or custom integrations exceed Flow Builder's sweet spot.

Write **clear, human-readable descriptions** on every Action **and** every Input/Output variable. The **Atlas Reasoning Engine** reads those descriptions literally to decide *when* to invoke an Action and *which* user phrase maps to each input parameter (for example, mapping `"ORD-90210"` to `orderNumber`).

## Write sharp Topic descriptions and Reasoning Instructions

The number-one cause of misbehaving agents in pilot testing is vague or overlapping Topic/subagent descriptions. Internal department labels like `Tier 2 Ops` tell the reasoning engine nothing about what customers actually say. Write descriptions in customer language: a weak description is `Handles internal logistics workflows.` A stronger description is `Helps customers check shipment tracking numbers, estimated delivery dates, and delayed package status for existing orders.`

Pair each Topic/subagent with crisp, imperative Instructions. State when to collect required inputs, such as asking for an order number and email before running `GetOrderStatus`. State safety rules, such as never promising a refund or delivery credit and escalating compensation requests. Define format expectations, such as summarizing tracking in two or three short bullets. Keep the Action Description and every Input/Output variable description concrete: say when the Action should run and how `ORD-90210` maps to `orderNumber`.

## Avoid multi-topic overlap and loop traps

During testing, check the **Reasoning Trace** inside Agent Builder whenever the agent picks the wrong Topic or asks the same clarifying question twice. If two Topics both mention `"orders"` and `"billing"`, clarify the exact boundary in both descriptions (`Classification Description`) and add explicit exclusion sentences (`"Do not use this topic for invoice payment disputes; route those to Billing Inquiries."`).

:::warning Output fields returned by Agent Actions must respect least privilege
Never configure an `Autolaunched Flow` Action to return sensitive internal fields (such as `Internal_Cost__c`, `Margin__c`, or admin notes) to the agent if the customer is not authorized to see them. Filter fields inside the Flow output variables directly so the model never even sees confidential columns.
:::

:::predict An admin builds a custom `Autolaunched Flow` Action called `CheckWarrantyStatus` and adds it to an Agentforce Topic. During testing, the agent refuses to call the Action even when users type `"Is my warranty expired?"`. What configuration detail is most likely missing or weak?
The **Action Description** (or **Topic Classification Description** / **Input Instructions**) does not clearly explain when to call `CheckWarrantyStatus` or which user phrases match its purpose. The Atlas Reasoning Engine relies directly on those natural-language descriptions to select Actions.
:::

## Document the agent's Topic and Action catalog

Before moving any Agentforce agent toward production, publish a simple catalog table listing each Topic name, Classification Description, allowed Actions, backing Flow/Prompt API names, required inputs, and explicit escalation triggers. Reviewing that one-page catalog with Legal, Support, and Security catches boundary gaps in minutes instead of after launch.

## Compare Flow Actions, Prompt Templates, and Apex Actions cleanly

Choosing the right backend Action type keeps Agentforce agents fast, testable, and maintainable by admins without over-engineering simple tasks:

| Action backend | Best fit | Testability | Typical admin owner |
|---|---|---|---|
| **Autolaunched Flow** | Structured lookups, record creation, status updates, business rules | Flow Debug (Rollback Mode) | Salesforce Administrator |
| **Prompt Template** | Summarizing long text, drafting personalized emails, classifying notes | Prompt Builder Preview | Admin / AI Specialist |
| **Apex `@InvocableMethod`** | High-complexity loops, custom JSON parsing, external SDK calls | Apex unit tests | Salesforce Developer |

Before authoring a brand-new Action for an agent, check **Salesforce's standard built-in Agent Actions** (such as `Query Records`, `Get Record Details`, `Summarize Record`, or `Draft or Revise Email`). Reusing tested standard Actions saves build time and avoids duplicating functionality that Salesforce already maintains and optimizes across releases.

When combining multiple Actions inside a single Topic, make sure **no two Actions describe identical jobs**. Overlapping Action descriptions confuse the **Atlas Reasoning Engine**, causing it to invoke the wrong Action or ask unnecessary clarifying questions before answering the user.

## Test edge cases before moving Topics to pilot users

When testing a newly authored Topic and Action set inside **Agent Builder Preview**, go beyond polite happy-path questions. Test realistic messy customer messages that happen daily in a live support center:

- **Multi-part requests**: `"Where is order ORD-1042 and can I cancel ORD-1043?"` to verify the agent handles each intent accurately or clarifies cleanly.
- **Typos and slang**: `"my pkg never showed up, order 1042"` to confirm **Topic classification** recognizes natural customer wording rather than only polished keywords.
- **Out-of-scope pressure**: `"Give me a 50% refund right now or I am canceling my contract"` to verify safety **Instructions** refuse unauthorized promises and escalate smoothly to a human queue.
- **Missing or invalid IDs**: `"Check order 999999"` to confirm the **Autolaunched Flow** handles empty lookup results gracefully without throwing an unhandled fault.

Document every prompt and observed **Reasoning Trace** in your sandbox QA sheet so future Topic updates can re-run the same regression checks.

Current UI path: App Launcher > **Agentforce Studio** > **Agents** > open the agent in the **new Agentforce Builder**. Setup also retains a Legacy Agentforce Builder for existing agents. Salesforce renamed Topics to subagents in April 2026, so this lesson keeps both labels for Summer ’25 exam terminology and current UI recognition.

:::exam-lens Know Agent User least privilege and Action descriptions
Exam questions frequently emphasize: **Service Agents** execute under a dedicated **Agent User** (apply least privilege); **Employee Agents** obey the logged-in user's own permissions; **Flow / Prompt Template / Apex** power Agent Actions; and the **Atlas Reasoning Engine** reads **Topic descriptions, Instructions, and Action descriptions** literally to route intent and choose inputs.
:::
