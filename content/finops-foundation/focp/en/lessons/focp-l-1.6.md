---
id: focp-l-1.6
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-1.6]
lang: en
title: "Scopes: segmenting spend by decision, not by diagram"
summary: "Explains what a FinOps scope is, how a scope changes personas, capabilities, and metrics, and how to decide whether a question needs a new scope at all."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/scopes/
    title: "FinOps Scopes (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "finops scopes establish the decision context and a shared reference"
      - "scopes reflect decision context, not infrastructure boundaries"
      - "only create a new scope when it enables better decisions"
      - "maintaining many scopes introduces overhead, so scopes should remain few, simple, and purposeful"
  - url: https://www.finops.org/framework/
    title: "FinOps Framework (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "a finops scope is a defined segment of spending across technology categories"
      - "a finops scope is a segment of technology spending aligned to business constructs"
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief One question, then seven scopes

Larkspur Software sells a scheduling product to clinics. In February the chief executive asks a simple question: what are we spending on AI? The FinOps practitioner answers with a query against cloud tags and a slide showing three services. The chief product officer says the number is wrong, because two AI features are billed inside a SaaS contract. In April the head of compliance asks what the SOC 2 programme costs, and in June the board asks about a product portfolio that spans two clouds and a data platform. By December the practice has seven scopes, four of them overlapping, and the monthly review cannot finish in an hour.

:::

## A scope is a decision context

Start a scope discussion with the decision that needs funding or oversight. Which spending belongs to the product, environment or cost center in question? Include the relevant technology categories even if they arrive on different invoices. That shared boundary lets the team build a practice profile. It identifies who needs to participate, which capabilities they will use and which domain outcomes will tell them whether the work helped.

Read the definition twice, because the emphasis falls on the business construct rather than on the technology. A scope is not a cloud account, a business unit on an org chart, or a folder in a billing tool. It is the unit of spending that a particular decision needs to see. When the chief executive asked what the company spends on AI, the decision behind the question was about investment, not about which services carry an AI label.

A FinOps practice will typically define multiple FinOps scopes as part of its overall profile. The choice to include or exclude any element of the framework from a particular scope should be intentional. That word is the whole discipline of scoping: intentional inclusion, and intentional exclusion, recorded so that the next practitioner understands why the scope looks the way it does.

## What changes inside a scope and what stays shared

Two scopes can both use forecasting. The finance lead may need a stable monthly view of the entire estate, while a team running an experiment needs a weekly view of remaining funds. Each owner selects suitable data, measures and collaborators. Invest in greater precision where a better forecast would change a decision.

Ask four questions when setting up a scope. How often do we review it? Which controls apply? What would count as a good KPI result? How much of the estate should we optimize? A team experimenting with AI may forecast monthly and accept a wide range. The same people could use the same pipeline to review the core cloud forecast every week against a much tighter limit.

## Scopes follow strategy, not infrastructure

A network diagram alone cannot settle the boundary. A single decision about a product launch may touch several environments and cost centers. Conversely, one shared cluster can support two products with very different reliability commitments. Trace the decision and the outcome before choosing which charges to include.

Larkspur's AI question is the standard example. AI investment spans a public cloud account, a SaaS contract with embedded AI features, and a data cloud platform. A scope drawn along the cloud account misses two of the three. A scope drawn around the investment catches all three, and that is why the first answer in February was wrong even though the query was correct.

Overlap can be deliberate. In the Foundation's example, a cloud forecast needs tight control while an AI experiment to improve developer productivity needs room to vary. If the forecast includes the experiment, show how much of the variance came from it. Alternatively, exclude those charges and reconcile the separate forecast to the total. Either way, someone adding reports together must be able to identify the shared rows and count each charge once.

## Only create a scope when it changes a decision

Before adding another scope, ask what the owner would do differently. A new constraint or outcome may justify separate measures and a separate review. If the same people would use the same evidence to take the same action, a filter on the existing report may be enough. Every extra scope costs time to maintain.

Larkspur created four of its seven scopes to explore interesting topics or satisfy requests for separate reports. Ask each sponsor to name a decision, the person accountable for it and the business expectation that would change the response. A request to see another slice of the data can go to the reporting team.

Use the five whys to explore a request before building a report. When a leader asks how much the organization spends on AI, the first answer might be a number. The next few questions should uncover the business outcome at stake and the decision that number would inform.

```text
question: what are we spending on AI
why:      we want to understand how team a and team b are using ai
why:      we need to invest in the right ai infrastructure in the right places
why:      our products should differentiate through ai
why:      we want to grow market share ahead of competitors
why:      we need more clinic subscriptions to fund the next release
scope:    ai investment across cloud, saas and data cloud platforms, monthly cadence, wide forecast tolerance
excluded: general cloud cost, which stays in the default scope
```

The dialogue changes the answer. A scope built from the last line is about investment, so it spans every place AI is bought and measures cost per AI feature release rather than cost per tagged service. A scope built from the first line would have been a tag query. Only once the outcome and decision context are clear should a scope be defined.

| Scope | Business question that created it | What changes inside the scope | What stays shared |
|---|---|---|---|
| Default cloud | What does our cloud consumption cost by team | Weekly forecasting, strict variance threshold, full allocation | Data ingestion, tagging standards, practitioner team |
| AI investment | Are we investing in the right AI infrastructure | Monthly cadence, wide tolerance, cost per feature release | Same billing data and allocation rules |
| Product portfolio | Does this product line earn its infrastructure | Quarterly review, product personas engaged, unit economics first | Same capabilities, different KPIs |
| Compliance programme | What does SOC 2 cost to maintain | Annual review, narrow set of controls in scope | Same reports, filtered to a set of resources |

### Scopes live and die

Scopes are situational. They flex in duration and intensity to match the business objective being served. When an outcome is achieved, or is no longer relevant, the practice should adapt: a small adjustment to how FinOps is applied, or letting the activities that support the scope fade away once it no longer adds value. As the practice evolves, the profile of framework elements engaged within each scope may change.

Larkspur's compliance scope is the clean case. It was created for an audit in April, served its purpose in September, and should have been retired rather than carried into December. Scopes exist to support specific outcomes, not to be preserved for their own sake.

:::exam-lens Decision context, not technology boundaries

Check that you understand a scope as a business construct that shapes personas, capabilities, and measures of success. The common errors are describing a scope as a subscription, a cloud account, or a cost center in the accounting sense, and answering that a new scope is the right response to every new question. The framework says the opposite: create one only when it enables better decisions, and keep the set few, simple, and purposeful. Consider a question about two scopes that overlap on the same spend, where the correct answer is that scopes need not be mutually exclusive and the overlap must be managed explicitly. Consider a scenario that names a leader's question as the trigger, where the answer is to establish the decision behind it first.

:::

:::predict A product manager asks for a separate dashboard showing Kubernetes spending in the Frankfurt region. Should that become a new FinOps scope?

Probably not. The request describes a filter, not a decision context. Ask what decision the dashboard supports. If the answer is capacity planning for one region inside an existing product scope, the existing scope with a filter serves it. A new scope is justified when a distinct business outcome, constraint, or decision context requires different personas, cadence, or success measures. A region is an infrastructure boundary, and the framework is explicit that scopes are not drawn along those.

:::

:::warning Scope sprawl

Each new scope carries a cost: another set of KPIs to define, another review to attend, another place where the same spend is counted twice. A practice that adds a scope for every executive question ends with a portfolio nobody can reconcile, and the first overlap that nobody manages turns into two forecasts that disagree. Keep a written list of scopes with the decision each one serves and the date it was created. Retire a scope when the outcome is met. If a scope has no decision on its record, it is a report, and it belongs inside an existing scope as a view.

:::

## Back to Larkspur

By the next quarter the practice runs three scopes: a default cloud scope, an AI investment scope that spans cloud, SaaS and data cloud platforms, and a product portfolio scope. The compliance scope was retired after the audit. The AI question is answered from one place, and the monthly review finishes in forty minutes because each scope has one decision, one cadence, and one set of measures.

The lesson is not that scopes are complicated. It is that a scope is a promise about which decisions the practice will support. Make that promise deliberately, write it down, and retire it when the decision moves on.
