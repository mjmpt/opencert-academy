---
id: pmp-l-prc-5
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-5]
lang: en
title: "Plan and manage procurement: strategy and contracts"
summary: "Plan procurement, choose contract types, and build a delivery solution that matches risk and value."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Project scenario
A regional health board buys a patient transport service covering nine hospitals for five years. Vehicles are easy to specify. Response times, infection control cleaning, and weekend cover depend on supplier behaviour that a contract must shape rather than merely describe. Two bids arrive: a cheap fixed price offer from a new entrant and a higher priced offer from an established operator with audited cleaning records. The procurement lead must plan the procurement strategy, select contract types per element, and develop a delivery solution the board can defend under audit.
:::

## Procurement strategy and contract types

### Procurement planning starts from need and market reality

**Procurement planning starts from need and market reality**: Planning procurement begins by defining what must be obtained, in what quantities and qualities, and against what market capacity. The transport service needs vehicles, crews, cleaning regimes, and control room coordination across nine sites with different peak patterns. Market analysis asks whether capable suppliers exist, what they charge, and where dependency risk concentrates. Requirements written without market reality invite bids that promise the impossible and price the fantasy. The plan also separates elements: vehicles suit purchase or lease, crews suit service contracting, and cleaning suits measurable service levels. Trade offs between buy, build, and partner are recorded per element before tender documents harden assumptions.

Judge planning by whether need, market capacity, and buy build partner choices are recorded per element.

### Contract type allocates risk deliberately

**Contract type allocates risk deliberately**: Preferred contract types follow where risk should sit. Fixed price suits well defined outputs with stable scope, such as vehicle supply to a specification. Cost reimbursable suits uncertain scope where the buyer must see actual costs, such as the transition period of unknown demand. Time and materials suits variable demand increments. For the transport service, the core running service fits a fixed price per completed trip with service credits, while demand surge cover fits reimbursable rates against audited costs. Choosing the cheapest familiar contract type for everything either transfers risks the supplier prices punitively or retains risks the buyer cannot manage. Allocation is strategy, not boilerplate.

Judge contract selection by whether each element states which risks move, which stay, and why.

### Supplier selection weighs value, not price alone

**Supplier selection weighs value, not price alone**: Evaluating bids on price alone buys the cheapest interpretation of the specification. The new entrant low bid assumes lean crews and light cleaning, exactly the behaviours the service cannot tolerate. Evaluation criteria published in advance score price, response time evidence, cleaning audit history, staffing resilience, and transition credibility. Reference checks with existing clients carry weight proportionate to the risk. The board record shows the established operator winning on total value despite higher price, with the scoring preserved for audit. Publishing criteria before bids arrive also disciplines evaluators: shifting priorities mid evaluation to favour a preferred supplier becomes visible and therefore rare.

Judge selection by whether criteria were published before bids and scoring is preserved for audit.

### The delivery solution joins procurement to operations

**The delivery solution joins procurement to operations**: Developing a delivery solution means designing how the procured service will actually run: mobilisation timeline, contract management roles, performance measurement, reporting products, and exit provisions from day one. The transport solution names a contract manager in the health board, weekly operational reviews for the first quarter, monthly service reports against response and cleaning measures, and a step in regime if response times breach thresholds twice. Procurement objectives are verified later against these measures, not against the signing ceremony. Planning the operating relationship during procurement prevents the common pattern where a well tendered contract lands in an organisation with no capacity to manage it.

Judge the solution by whether mobilisation, management roles, measures, and exit are designed before award.


## Allocating delivery risk between buyer and seller

Plan the patient transport procurement strategy, contract mix, and supplier evaluation for the health board.

1. Define requirements per element: vehicles, crews, cleaning, surge cover, control coordination, across nine sites.
2. Analyse market capacity and record buy or build or partner choices with dependency risks per element.
3. Assign contract types per element with stated risk allocation: fixed price, reimbursable, and service credits.
4. Publish evaluation criteria and weights before tender: price, response evidence, cleaning audits, resilience, transition.
5. Score both bids against the criteria, run references, and preserve the scoring record for audit.
6. Design the delivery solution: mobilisation timeline, contract manager role, service measures, reporting, step in and exit.

```text
procurement strategy (extract)
vehicles: fixed price supply to specification, risk on supplier defects
core trips: fixed price per completed trip, service credits for response breaches
surge cover: reimbursable against audited costs, rate card agreed
cleaning: measurable standard, monthly audit, credit regime
award basis: total value score, established operator, scoring record retained
```

The strategy refuses a single contract shape for unlike risks. Vehicle supply can be fixed because the specification is stable, while surge demand stays reimbursable because nobody can forecast winter peaks honestly. Pricing trips with service credits converts response promises into behaved incentives. Preserved scoring protects the board decision that the cheaper bid lost on resilience and audit evidence, which is the kind of decision audits exist to test.

| Element | Contract shape | Risk moved |
|---|---|---|
| Vehicles | Fixed price supply | Defects to supplier |
| Core trips | Fixed per trip plus credits | Response performance |
| Surge cover | Reimbursable audited costs | Demand volume shared |

## Practical pitfalls in delivery

- **Specifying without market reality.** Impossible requirements harvest fantasy bids priced to fail.
- **One contract type for everything.** Familiar shapes misallocate risk in both directions at once.
- **Price alone evaluation.** The cheapest interpretation of cleaning and crews is the service you will receive.
- **Criteria invented after bids.** Post hoc weighting to favour a bidder destroys audit defensibility.
- **Award without operating design.** Unmanaged contracts drift until breach is the first conversation.

```oca-lab
{
  "id": "pmp-l-prc-5-contract-choice",
  "type": "branch",
  "title": "Choose the right procurement contract type",
  "prompt": "Allocate scope uncertainty and financial risk appropriately between buyer and seller.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "start": "p1",
  "nodes": {
    "p1": {
      "prompt": "Requirements are completely defined and stable, and your organization wants maximum cost predictability. Which contract type fits?",
      "choices": [
        {
          "label": "Firm Fixed Price (FFP)",
          "next": "p2",
          "verdict": "best",
          "outcome": "Buyer cost risk minimized",
          "explain": "FFP shifts most cost-overrun risk to the seller when scope is clearly specified."
        },
        {
          "label": "Cost Plus Fixed Fee (CPFF)",
          "verdict": "avoid",
          "outcome": "Exposes buyer to open-ended cost",
          "explain": "Cost-reimbursable contracts leave the buyer carrying cost-overrun risk when scope is already clear."
        }
      ]
    },
    "p2": {
      "prompt": "An R&D team needs two specialist AI engineers quickly for exploratory work whose exact scope will evolve weekly. Which contract type fits best?",
      "choices": [
        {
          "label": "Time and Materials (T&M) with a not-to-exceed cap",
          "verdict": "best",
          "outcome": "Flexible with budget guardrails",
          "explain": "T&M supports evolving scope while a cap protects the buyer from runaway spend."
        },
        {
          "label": "Firm Fixed Price with no discovery phase",
          "verdict": "avoid",
          "outcome": "Triggers constant change orders",
          "explain": "Fixed-price contracts on undefined exploratory work cause disputes and heavy padding."
        }
      ]
    }
  }
}
```

:::predict Before sending out a Request for Proposal (RFP), a team realizes half the team wants to build the analytics module internally while the other half wants to buy a SaaS tool. What analysis belongs first?
A structured **make-or-buy analysis** comparing total lifecycle cost, strategic differentiation, security/data-residency compliance, sustainability footprint, vendor lock-in, and internal maintenance capacity.
:::

:::warning Match contract incentives to desired outcomes
A poorly written fixed-price contract invites defensive change orders whenever requirements evolve, while an uncapped time-and-materials contract shifts all inefficiency risk onto the buyer. Align payment milestones with verified deliverable acceptance.
:::

### Evaluating supplier sustainability and AI risk

Modern procurement evaluations weigh more than lowest bid price. Score candidate vendors on technical capability, delivery references, security certifications, data-protection terms, AI transparency practices, and environmental sustainability commitments so contract awards protect long-term organizational reputation alongside unit cost.

### Award evidence and service controls for the nine-hospital contract

The procurement lead should turn the strategy into a decision record that connects each scored promise to an operating check. Before release, the board confirms that the trip definition specifies the dispatch timestamp, the response clock, the approved pause conditions, and the source system used to measure a breach. A phrase such as “prompt response” cannot support a credit decision. The same applies to cleaning: define the required process, the evidence to retain, who samples the work, and how a failed audit is repeated. These details let both bidders price the same requirement and let the contract manager apply the clause consistently after award.

The bid comparison should preserve the published weights, each evaluator’s score, the evidence behind the score, and the resolution of material differences. The established operator’s higher price is defensible only if the evaluation record shows how its verified cleaning history and weekend staffing plan offset the price difference against the board’s stated priorities. A reference call should test comparable service volume, weekend coverage, incident handling, and the reliability of records. It should not become an informal extra criterion introduced after bids close. If evidence is missing, record that gap and score it under the published method rather than filling it with assumptions.

For transition, the contract manager should set a readiness gate before the first live trip: named dispatch contacts at all nine hospitals, approved rosters, vehicle and cleaning records, an escalation path, and a dry run of the reporting feed. The weekly review for the first quarter can then compare actual response and cleaning results with the defined measures. A repeated breach follows the contract’s agreed improvement and credit steps. Step-in rights are reserved for the documented threshold and authority, not used as a substitute for routine management. At the end of each review, the board receives the decision, owner, due date, and evidence needed to close it. This makes the delivery solution testable from mobilisation through exit.



:::exam-lens What the July 2026 ECO tests
- Plan procurement from need and market capacity, element by element.
- Choose contract types by deliberate risk allocation, stated per element.
- Publish evaluation criteria before tender and preserve scoring for audit.
- Design mobilisation, contract management, measures, and exit before award.
:::
