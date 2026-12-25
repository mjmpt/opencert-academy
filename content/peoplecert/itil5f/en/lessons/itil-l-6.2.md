---
id: itil-l-6.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-6.2]
lang: en
title: "AI governance and capability"
summary: "Explain AI governance and use capability assessment to grow AI use responsibly inside the value system."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI governance does not operate in isolation", "Complexity-Ready ITIL (Version 5)", "automate work, enhance decision-making", "designing, delivering, managing, and improving"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Retail Bank AI Risk Review
Three divisions inside a regional bank adopted AI assistants rapidly without shared oversight. Within ninety days, customer operations sent unreviewed AI-drafted loan letters, procurement pasted confidential supplier contracts into an unapproved public tool, and marketing claimed huge time savings with zero audit trail. The Chief Risk Officer rejects both a blanket AI ban and a free-for-all, instead embedding **AI Governance** and **ITIL AI Capability Assessment** directly into the existing ITIL Value System.
:::

## AI Governance operates inside the Value System, never in isolation

**AI Governance** is the system of accountabilities, policies, risk tiers, data rules, and verification evidence directing how AI is selected, deployed, monitored, and retired across products and services. Crucially, **AI governance does not operate in isolation**:

| Value System home | Role in AI Governance | Bank operational example |
|---|---|---|
| **Guiding Principles** | Keeps AI aligned with value, visibility, simplicity, and risk appetite | Focus on verified customer outcomes rather than hype |
| **Governance** | Sets risk tiers, data-privacy boundaries, approval thresholds, and accountability | Low-risk internal summaries move fast; customer-facing or regulated outputs require mandatory sign-off |
| **Value Chain & Practices** | Applies controls inside live workflows, supplier contracts, security reviews, and incident logs | Supplier Management vets model-provider terms; Information Security enforces approved data flows; Incident Management logs AI errors |
| **Continual Improvement** | Samples live output quality, funds capability gaps, and retires underperforming uses | Quarterly use-case register review widens proven uses and halts inaccurate ones |

Distributing controls across existing governance and practices stops AI governance from turning into one overloaded central committee that staff route around with shadow tools. Notice how three existing ITIL practices absorb the bank's ninety-day risks immediately without inventing a parallel bureaucracy:
- **Information Security Management** defines approved enterprise endpoints and redaction rules so procurement never pastes confidential supplier contracts into public consumer chatbots.
- **Supplier Management** vets third-party model providers for data retention, training opt-out, encryption, and exit clauses before teams sign up on departmental credit cards.
- **Incident and Problem Management** log fabricated customer letters or biased scoring outputs as real service defects with root-cause owners rather than brushing them off as model quirks.

When AI controls live inside normal service practices, teams follow one familiar governance path from proposal to retirement.

## Interactive decision lab: scaling AI safely with capability evidence

Make two consecutive risk-governance decisions for the bank's Chief Risk Officer to replace uncontrolled AI experiments with trustworthy, tiered capability.

```oca-lab
{
  "id": "itil-l-6-2-aigov-branch",
  "type": "branch",
  "title": "Establishing tiered AI governance and capability readiness",
  "prompt": "Make two consecutive governance decisions to control AI risk without halting legitimate business value.",
  "trademark": "Illustrative governance exercise. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "start": "g1",
  "nodes": {
    "g1": {
      "prompt": "Step 1: After learning that one team pasted supplier contracts into an unapproved public tool and another sent unreviewed AI customer letters, what governance model should the Chief Risk Officer introduce?",
      "choices": [
        {
          "label": "Create a central AI use-case register with explicit risk tiers (low-risk internal drafts vs high-risk customer/regulated outputs), approved data rules, named owners, and sampled quality reviews inside existing Value System practices",
          "outcome": "Balanced, enabling AI governance",
          "verdict": "best",
          "explain": "Tiered governance protects regulated data and customers while letting low-risk internal assists move quickly, avoiding both reckless exposure and shadow-AI workarounds.",
          "next": "g2"
        },
        {
          "label": "Impose an indefinite company-wide ban on all AI tools until a brand-new standalone AI department can manually approve every individual prompt",
          "outcome": "Creates shadow AI and stalls value",
          "verdict": "avoid",
          "explain": "Blanket bans and central micro-approval bottlenecks push teams toward unapproved personal tools while cutting off safe, verifiable productivity gains."
        }
      ]
    },
    "g2": {
      "prompt": "Step 2: A business unit asks to scale its AI assistant into regulated mortgage advice next month. An ITIL AI Capability assessment shows strong tooling and enthusiastic leadership, but weak data quality and zero accuracy sampling. What should govern the scaling decision?",
      "choices": [
        {
          "label": "Approve immediate scaling because the software vendor's benchmarks show 96% accuracy and leadership supports the project",
          "outcome": "Scales past the weakest capability link",
          "verdict": "avoid",
          "explain": "Vendor benchmarks never substitute for your own data quality and accuracy sampling. Scaling over weak data multiplies regulated compliance failures."
        },
        {
          "label": "Hold scaling into regulated advice, fund fixing the weakest assessed capability elements (data quality and output sampling) first, and widen scope only when live evidence confirms safe performance",
          "outcome": "Evidence-led capability progression",
          "verdict": "best",
          "explain": "The ITIL AI Capability Model paces adoption by strengthening the weakest assessed link (accountability, data, tooling, skills, or measurement) before expanding into higher-risk use cases."
        }
      ]
    }
  }
}
```

## Using the ITIL AI Capability Model to pace investment

The **ITIL AI Capability Model** evaluates whether a unit can actually run AI safely inside live value streams across five practical pillars:
1. **Leadership and accountability**: Does each AI use case have a named business owner, risk tier, and clear decision authority to pause or retire it?
2. **Data quality and access rules**: Are training and retrieval sources clean, current, access-controlled, and free of sensitive data leakage?
3. **Controlled tooling**: Are approved models vetted by Supplier Management and Information Security with prompt/output logging active?
4. **Skilled people**: Do frontline staff know how to verify AI drafts, spot hallucinations, and escalate unexpected behaviour?
5. **Outcome and risk measurement**: Does the team sample real output accuracy, error costs, and customer impact rather than relying on vendor marketing benchmarks?

Remember the pacing rule: **your weakest capability pillar sets the safe speed of scaling**, never your strongest tool demo. Keep an auditable **AI Use-Case Register** reviewed quarterly so leaders widen scope where sampled evidence holds and retire AI assists that fail to sustain quality.

### Maintaining the bank's AI Use-Case Register quarterly

```text
Regional bank AI Use-Case Register (Q2 Governance Review):
- UC-01 Internal ops summarizer:   Tier Low  | Owner Ops Lead   | Accuracy 96% -> Widen access
- UC-02 Procurement clause check:  Tier Med  | Owner Legal Lead | Approved endpoint enforced -> Monitor
- UC-03 Customer loan letters:     Tier High | Owner Credit Dir | Mandatory human sign-off gate active
- UC-04 Mortgage advice assistant: Hold      | Weak data + zero sampling -> Fix data before scaling
```

Every quarterly review checks each entry's sampled accuracy, incident count, and data compliance status. High-performing low-risk tools expand smoothly, while premature high-risk proposals like UC-04 remain gated until data quality and sampling controls pass verification.

### Matching risk tiers to concrete approval and monitoring duties

Tiered AI governance keeps low-risk productivity gains moving without exposing regulated bank operations:
- **Tier Low (internal drafts, search, summarization)**: Pre-approved inside vetted enterprise endpoints with prompt logging and monthly accuracy sampling. Staff may adopt these tools after completing a brief 20-minute data-handling check.
- **Tier Medium (internal decision support, supplier contract review)**: Requires Information Security data-boundary verification, Supplier Management contract review, and mandatory human verification before any action enters official records.
- **Tier High (customer-facing letters, credit eligibility, regulated mortgage advice)**: Requires formal Service Owner sign-off, documented bias and hallucination testing, human-in-the-loop approval before every customer communication, and an instant fallback procedure if model quality degrades.

Notice why risk tiering outperforms both extremes: blanket bans push eager teams toward unvetted personal browser tools, whereas uniform self-service invites unreviewed AI loan letters into regulated customer inboxes.

### Turning capability assessment gaps into funded improvement work

When the ITIL AI Capability Assessment finds strong leadership enthusiasm alongside weak data quality and absent accuracy sampling (as in UC-04), the bank translates those gaps into funded work packages inside Continual Improvement rather than approving premature deployment. Data stewards clean and tag mortgage policy repositories, Risk defines a 50-case ground-truth test benchmark, and Support logs AI-assisted errors under Incident Management. Only when live internal accuracy and compliance hold across two test cycles does the governance board move UC-04 into limited pilot use.

### Retiring underperforming AI use cases cleanly

AI governance also covers **orderly retirement** when an assistant stops delivering net value. If weekly quality sampling reveals that an assistant generates frequent hallucinations or costs more human review minutes than it saves, the named use-case owner logs a retirement decision in the **AI Use-Case Register**, revokes model endpoint access through Information Security, notifies frontline staff, and archives prompt logs for audit retention. Treating retirement as normal lifecycle hygiene stops abandoned experiments from accumulating silent security and compliance exposure.

### Differentiating similar exam options on itil-6.2

Exam questions on AI Governance and Capability test integration into the Value System and disciplined pacing:
- Reject options establishing **isolated AI governance silos** or indefinite blanket bans that drive shadow AI usage.
- Prefer options placing **AI Governance inside existing ITIL Value System practices** (Governance, Supplier Management, Information Security, Incident/Problem, Continual Improvement) with **risk tiers** and an **AI Use-Case Register**.
- When scaling an AI capability, always pace investment by strengthening the **weakest assessed capability pillar** using internal live evidence rather than vendor accuracy claims.

:::predict Predict before checking: why must third-party AI model providers be governed through existing **Supplier Management** and **Information Security** practices instead of informal team credit-card sign-ups?
Because model providers handle organizational data, carry uptime/pricing terms, and introduce data-retention and compliance obligations identical to any strategic technology supplier. Governing them inside existing ITIL practices ensures contracts, data boundaries, and incident paths are enforceable before sensitive records enter the tool.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-6.2 checkpoints
- Remember that **AI governance integrates into the existing ITIL Value System** (policies in Governance, execution in Value Chain and Practices, quality reviews in Continual Improvement); it never operates in isolation.
- Use **risk tiers** and an **AI Use-Case Register** (owner, data, risk tier, sampled accuracy, retirement criteria) rather than blanket bans or unchecked permissions.
- Apply the **ITIL AI Capability Model** before scaling: identify and strengthen the **weakest capability element** using real internal evidence, never vendor demos alone.
:::
