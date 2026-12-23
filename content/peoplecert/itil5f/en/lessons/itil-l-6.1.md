---
id: itil-l-6.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-6.1]
lang: en
title: "AI and the product and service lifecycle"
summary: "Define AI, AI maturity, GenAI, and agentic AI, and explain how AI assists lifecycle work and automation."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI-enabled environments", "manage digital products and services"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["automate work, enhance decision-making", "designing, delivering, managing, and improving"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Retail Support Copilot Post-Pilot Review
A retail service desk pilots an AI copilot that summarizes incoming incidents, drafts knowledge articles, and suggests likely root causes from historical tickets. Average ticket-reading time drops noticeably, yet when historical records are sparse, the copilot writes confident, fabricated resolutions directly into live tickets. Turning AI from a risky demo into reliable lifecycle capability requires crisp vocabulary (**AI**, **GenAI**, **Agentic AI**, **AI Maturity**) and explicit operational guardrails.
:::

## Separating the four core AI concepts in ITIL (Version 5)

ITIL Foundation (Version 5) distinguishes four AI terms so organizations do not confuse a text-drafting assistant with an autonomous multi-step agent or mistake buying a new model for organizational maturity:

| Term | Operational definition | Concrete service-management example | Boundary to watch |
|---|---|---|---|
| **Artificial Intelligence (AI)** | Systems that perform context-sensitive tasks such as classification, prediction, anomaly detection, or summarization | Routing incoming incidents to the right queue or predicting disk saturation | Umbrella category; does not imply autonomous authority |
| **Generative AI (GenAI)** | AI that creates new content (text, code, summaries, knowledge drafts) from learned patterns | Drafting an incident resolution summary or customer status update | Produces plausible drafts; can hallucinate when underlying records are thin |
| **Agentic AI** | AI systems that plan multi-step workflows, invoke external tools/APIs, and pursue goals with bounded human direction per step | An agent that reads an alert, queries telemetry, checks CMDB dependencies, and drafts a change ticket | Requires strict tool permissions, audit trails, and clear action limits |
| **AI Maturity** | How reliably, consistently, and safely an organization integrates AI into governed routine value streams | Standard approved tools, trained staff, sampled accuracy metrics, named owners, and kill switches | **An organizational property, not a model version number** |

## Where AI assists across the product and service lifecycle

AI adds measurable value across every lifecycle stage **only when paired with explicit human accountability** for consumer-affecting commitments and official records:

| Lifecycle stage | Practical AI assist | Human decision that stays accountable |
|---|---|---|
| **Discover** | Cluster thousands of tickets, chats, and surveys to spot emerging demand and failure themes | Deciding which patterns merit strategic funding and scope |
| **Design** | Summarize design trade-offs, draft requirement checklists, model capacity scenarios | Signing off legal, accessibility, and risk trade-offs |
| **Acquire & Build** | Draft test cases, configuration scripts, and release notes | Peer reviewing, testing, and approving production code |
| **Operate, Deliver & Support** | Correlate monitoring events, summarize long incident histories, suggest known-error workarounds | Owning customer commitments, priority calls, and official record updates |

## Guardrails: Assist, Threshold, Evidence

Automating unmeasured AI outputs into official production records scales quiet data corruption at machine speed. Safe lifecycle adoption applies four concrete guardrails:

1. **Start on low-risk, reversible tasks**: begin with internal ticket summarization or draft knowledge suggestions before touching customer-facing actions.
2. **Require source links and confidence thresholds**: auto-accept only reversible, high-confidence outputs; route low-confidence or consumer-affecting drafts to a human review queue.
3. **Sample accuracy and fix root data quality**: review sampled outputs weekly and trace hallucinations back to thin CMDB or knowledge data.
4. **Assign an owner, audit log, and kill switch**: treat every AI copilot as a managed service component with prompt/action audit trails, an incident path, and a named owner authorized to pause it immediately if quality degrades.

```text
Retail copilot operating guardrail card:
- Scope:       Internal ticket summary & KB draft (source links mandatory)
- Auto-run:    Read-only draft preview only; zero direct writes to closed ticket fields
- Review gate: Human agent verifies every customer-visible reply and official record update
- Quality KPI: Weekly sampled accuracy rate + minutes saved + data-gap root causes
- Control:     Named Service Owner, full prompt/action log, documented kill switch
```

:::predict Predict before checking: an IT director buys enterprise licenses for the latest frontier AI model and claims the company has achieved "high AI maturity." Why does that claim fail the ITIL definition of AI maturity?
**AI maturity is an organizational capability, not a software purchase.** High maturity requires governed routine use inside value streams: approved data standards, trained staff, sampled quality metrics, clear human accountability, and incident handling when AI assists fail.
:::

:::warning Common AI adoption mistakes in service management
- **Letting drafts write official records unchecked**: generative models propose; accountable humans verify and commit.
- **Confusing GenAI with Agentic AI**: drafting text is generative; chaining tool calls toward a goal is agentic and demands stricter permission boundaries.
- **Omitting source links**: unverified drafts slow support agents down and erode trust.
- **Treating a successful pilot as mature operation**: demos lack ongoing accuracy sampling, ownership, and failure recovery paths.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-6.1 checkpoints
- Distinguish **AI**, **Generative AI (GenAI)**, **Agentic AI**, and **AI Maturity** cleanly in scenario questions.
- Match each lifecycle stage (Discover, Design, Build, Operate/Deliver/Support) to realistic **AI assists** while keeping **human ownership** of commitments and records.
- Require **guardrails** (confidence thresholds, human review queues, source links, audit logs, accuracy sampling, and a named owner/kill switch) before widening AI automation.
:::
