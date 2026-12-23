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
  - url: https://help.salesforce.com/s/articleView?id=005298966&language=en_US&type=1
    title: "Salesforce Certified Platform Administrator Exam Guide (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Version: Exam questions align to Summer ’25", "Agentforce: 8%"]
  - url: https://help.salesforce.com/s/articleView?id=ai.copilot_reports_dashboards.htm&language=en_US&type=5
    title: "Agent Analytics (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Agent Analytics dashboards", "Sessions & Intents"]
  - url: https://help.salesforce.com/s/articleView?id=ai.generative_ai_session_trace.htm&language=en_US&type=5
    title: "Agentforce Session Tracing (Salesforce Help)"
    checked: 2026-12-23
    expect: ["Data 360", "detailed agent interaction data"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operations ticket: monitoring live Agentforce performance and tuning safely
Two weeks after launching the Order Status pilot, support managers ask for concrete evidence: how many conversations did the agent resolve without a human, where did it escalate unnecessarily, and why did three customers receive slightly outdated return-window answers? You need to establish a disciplined **monitoring, feedback, and tuning loop** using **Agentforce Analytics / Event Logs**, **Reasoning Traces**, and **versioned Topic/Instruction updates**.
:::

## What to monitor after launch (beyond uptime)

Traditional software monitoring checks whether a service returns HTTP 200. An autonomous AI agent can return polite, grammatical answers **every single second** while still misrouting intents, over-escalating, or citing stale policy articles. Track five operational metrics every week:

| Metric | What it reveals | Healthy signal / action trigger |
|---|---|---|
| **Resolution / Deflection Rate** | % of conversations completed without human transfer | Rising trend on scoped Topics; review sudden drops |
| **Escalation Rate & Reason** | % routed to Omni-Channel human queues (and why) | High rate on an *in-scope* Topic signals unclear Instructions or missing Action |
| **Action Failure / Error Rate** | Flows/Apex throwing exceptions or returning empty data | Spike signals broken permissions, validation rules, or API timeouts |
| **Customer Feedback / CSAT** | Thumbs-up/down or post-chat survey scores | Cluster low scores by Topic to spot policy or tone gaps |
| **Guardrail / Trust Events** | Toxicity, PII, or off-topic blocks logged | Verify guardrails caught real edge cases without blocking valid queries |

## Build a weekly transcript and Reasoning Trace review loop

Schedule a 30-minute weekly review pairing the Salesforce Administrator with a Support Team Lead. Sample **20 conversations**: ten escalated sessions, five low-CSAT sessions, and five random resolved sessions.

For every problem conversation, classify the **exact layer** that caused the miss before editing anything:

1. **Knowledge / Grounding layer**: the agent gave an outdated answer (for example, `30-day return window` instead of `14-day return window`) because an old Knowledge article remained published. **Fix**: update or archive the stale Knowledge article and verify Data Library re-indexing. **Do not** hack a prompt instruction to contradict a broken Knowledge article.
2. **Topic Classification layer**: the message routed to the wrong Topic (or fell to `Off-Topic`). **Fix**: sharpen the Topic's `Classification Description` with real customer phrasing from the transcript and add explicit boundary notes.
3. **Instruction layer**: the right Topic fired, but the agent asked redundant questions or used the wrong tone. **Fix**: tighten the Topic's imperative **Instructions** with clear sequence and examples.
4. **Action / Flow layer**: the agent called the right Action, but the underlying Flow failed, hit a governor limit, or returned blank data. **Fix**: debug the Flow in Rollback Mode and verify the Agent User's Permission Set and FLS.

## Practice disciplined change control when tuning agents

Treat Agentforce edits with the exact same **sandbox-first versioning** discipline you apply to Flows and Validation Rules:

- **Fix one layer at a time**: changing three Topic descriptions, two Instructions, and a Knowledge article simultaneously makes it impossible to prove which edit fixed (or broke) accuracy.
- **Keep a regression test suite**: maintain a short list of 15 golden prompts (covering happy paths, ambiguous inputs, and adversarial out-of-scope requests). Re-run every prompt in **Agent Builder Preview** after any edit before activating a new version.
- **Document version notes**: record the exact change, transcript IDs that motivated it, test results, and rollback version inside your change ticket.

:::warning Never suppress human escalations just to inflate deflection metrics
Adding overly aggressive instructions telling an agent "avoid escalating unless demanded three times" frustrates customers stuck on broken orders and drives down CSAT. Optimize **actual resolution quality** (better Actions, cleaner Knowledge articles, and sharper Instructions), not artificial escalation barriers.
:::

:::predict During the weekly review, you discover the agent told three customers the free shipping threshold is `$50`, when marketing actually raised it to `$75` last month. Where should you apply the permanent fix?
Update the **published Knowledge article / Data Library grounding source** from `$50` to `$75` (and retire any duplicate stale policy PDFs). Fixing the authoritative grounding source keeps both the AI agent and human support agents aligned on one single source of truth.
:::

## Know when to pause or roll back an agent

Establish a clear **kill-switch runbook** before scaling past a pilot: know which admin deactivates the agent channel routing back to Omni-Channel human queues if an Action starts failing, an external API goes down, or an unapproved policy answer appears. Testing that fallback path once in a sandbox ensures customers keep receiving uninterrupted support during unexpected incidents.

## Scale thoughtfully from pilot to multiple Topics and Channels

Once the initial `Order Status` pilot hits its target resolution rate, CSAT floor, and error thresholds for several consecutive weeks, expand **incrementally** rather than enabling ten new Topics in one risky release:

1. **Add one new Topic per sprint** (for example, `Return Eligibility Check` next, leaving `Billing Disputes` human-led until integrations mature).
2. **Audit Topic overlap every time you add a Topic**: re-run your golden regression prompt suite to verify new keywords do not steal conversations from existing working Topics.
3. **Track cost and consumption metrics** (for example, Agentforce conversation/credit usage against org allocations) so leadership budgets accurately before adding high-volume channels like SMS or Voice.
4. **Close the Knowledge feedback loop**: turn recurring `Escalated: Knowledge Missing` tags directly into weekly Knowledge authoring tickets so both human agents and AI agents improve together.

Treating Agentforce as a continuously governed Salesforce application (with sandboxes, versioned releases, regression prompts, and weekly metric reviews) delivers reliable automation that earns lasting trust across both support teams and customers.

## Communicate wins and risks transparently to stakeholders

Executive sponsors fund continued **Agentforce** expansion when admins report honest, balanced operational data instead of cherry-picked chat screenshots. Include a concise five-line weekly summary in your service ops review:

- **Total pilot conversations** handled by the agent and **resolution rate** (compared directly against the pre-pilot baseline).
- **Top three escalation reasons** separated cleanly into `Out-of-Scope (Working as Designed)` versus `Knowledge/Instruction Gap (Fix Planned)`.
- **Action error count** (confirming Flows and Agent User permissions remained healthy).
- **Customer satisfaction (CSAT)** on agent-resolved chats compared with human-handled chats.
- **One targeted improvement** scheduled for the next sprint with its expected verification prompts.

Transparent metrics build lasting confidence across leadership, support agents, and customers alike while keeping your Salesforce org cleanly governed.

Keep a living changelog of every **Topic**, **Instruction**, **Action**, and **Data Library** update alongside the exact transcript IDs that triggered the revision. Whenever Salesforce releases new **Agentforce** reasoning or analytics features across Spring, Summer, or Winter updates, re-run your 15 golden regression prompts inside a preview sandbox first so improvements in platform intelligence never introduce unexpected changes in tone, policy compliance, or human escalation behavior.

Finally, celebrate resolved-without-escalation wins right alongside honest error reviews so both technical teams and frontline support agents treat the agent as a trusted operational teammate.

:::exam-lens Fix the right layer: Grounding vs Topic vs Instruction vs Action
Exam scenarios on ongoing Agentforce operations emphasize root-cause isolation: **wrong/outdated facts** -> update **Knowledge / Data Library grounding**; **wrong Topic chosen** -> refine **Topic classification description**; **wrong steps/tone** -> tighten **Instructions**; **missing/errored data** -> debug the **Action/Flow and Agent User permissions**. Always re-test in **Preview** and maintain clear escalation paths.
:::
