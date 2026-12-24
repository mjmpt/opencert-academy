---
id: pmp-l-prc-6
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-6]
lang: en
title: "Plan and manage finance: needs, reserves, and tracking"
summary: "Analyse financial needs, quantify reserves, and plan spend tracking and reporting for the life cycle."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["Business Environment 26%", "180 questions", "4 hours"]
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
A university builds a research laboratory extension with a fixed grant envelope. The grant covers construction and equipment, excludes operating costs after opening, and expires if unspent within thirty months. The finance lead warns that the estimate carries no visible contingency, equipment prices fluctuate with exchange rates, and three funding streams report spend on three different cycles. The project manager must analyse financial needs across the life cycle, quantify contingency and management reserves transparently, and plan spend tracking and reporting that the grant body, the university, and the project team can all rely on.
:::

## Funding needs, reserves and cost baselines

### Financial needs analysis covers the whole life cycle

**Financial needs analysis covers the whole life cycle**: Planning finance starts by identifying every funding need from initiation to closure and beyond: construction, equipment, staffing during delivery, transition, and the operating costs the grant pointedly excludes. The laboratory case hides a trap here. The grant funds the building and kit, while the university must fund technicians and consumables from month thirty one, a need the financial plan must surface at approval rather than discover at opening. Needs analysis also maps funding sources, conditions, expiry rules, and reporting obligations per source. A project that knows its total cost but not its funding conditions still fails, usually at the moment an unspent tranche expires or a condition is breached.

Judge analysis by whether life cycle needs, funding conditions, and excluded operating costs are all listed.

### Reserves quantify uncertainty instead of hiding it

**Reserves quantify uncertainty instead of hiding it**: Contingency reserve covers identified risks and estimating uncertainty inside the project scope, quantified from the risk register and estimate ranges. Management reserve covers unknown unknowns outside the project manager authority, held by higher governance. For the laboratory, risk priced items such as ground conditions and equipment exchange movement justify a quantified contingency held visibly in the budget, while management reserve sits with the university finance committee for release by decision. Quantification method matters: expected monetary value sums probability times impact for priced risks, and estimate ranges add a confidence allowance. Hidden contingency smeared into every line prevents governance from seeing what protection exists and what it has already been spent on.

Judge reserves by whether contingency is quantified from risks, management reserve is separately held, and release authority is stated.

### Spend tracking is planned before money moves

**Spend tracking is planned before money moves**: Tracking spend throughout the life cycle means deciding in advance what gets recorded, when, by whom, and against which baseline. The laboratory sets weekly commitment tracking for construction orders, monthly earned value reporting once baselined, and quarterly grant condition checks per funding stream. Tracking design includes the chart of accounts mapping between project work packages and finance system codes, so project reports and ledgers reconcile without manual translation each month. Anticipating future finance challenges belongs in the plan too: equipment orders placed late in the grant window risk expiry, a timing constraint visible only when spend plan and grant calendar are reviewed together.

Judge tracking by whether cadence, baseline, reconciliation mapping, and expiry risks are designed before first spend.

### Financial reporting serves decisions at each governance level

**Financial reporting serves decisions at each governance level**: Planned financial reporting produces different products for different decisions. The project team needs weekly commitment and forecast data to manage orders. The university finance committee needs monthly variance against baseline with reserve status. The grant body needs quarterly condition compliance and spend by eligible category. One report cannot serve all three, and forcing it to do so guarantees detail missing where decisions bite. The reporting plan names each product, its audience, template, date, and reconciliation to the ledger. When reporting is planned this way, finance stops being the department that announces surprises and becomes the early warning system the project manages with.

Judge reporting by whether each governance level receives a named product on a fixed date reconciled to the ledger.


## Separating contingency from management reserve

Build the laboratory extension financial plan: needs, reserves, tracking cadence, and reporting products.

1. List life cycle funding needs including transition and post opening operating costs excluded from the grant.
2. Map each funding source with conditions, eligible categories, reporting obligations, and expiry dates.
3. Quantify contingency from priced risks and estimate ranges, and place management reserve with its release authority.
4. Design spend tracking: work package to ledger mapping, weekly commitments, monthly earned value, quarterly condition checks.
5. Overlay the spend plan on the grant expiry calendar and flag late ordering risks with owners.
6. Define three reporting products for team, finance committee, and grant body with templates and dates.

```text
financial plan (extract)
construction baseline: 6.2m across 3 funding streams, conditions mapped per stream
contingency: 420k quantified from risk register, held inside baseline, release by project board
management reserve: 250k held by finance committee, release by decision only
operating costs from month 31: excluded from grant, university budget paper due month 18
tracking: weekly commitments, monthly earned value, quarterly grant checks
```

The plan makes protection visible. Contingency quantified from priced risks can be defended line by line, while management reserve held outside project authority stops quiet raiding. The operating cost line prevents the classic opening day trap where a funded building lacks funded technicians. Overlaying spend timing on grant expiry converts a finance calendar into a delivery constraint the team can manage.

| Reserve | Holds for | Released by |
|---|---|---|
| Contingency 420k | Priced risks in scope | Project board |
| Management 250k | Unknown unknowns | Finance committee |
| Operating budget | Post opening costs | University cycle |

## Watch for these delivery traps

- **Funding construction only.** Excluded operating costs become an opening day crisis.
- **Hidden contingency.** Smeared allowances cannot be defended, tracked, or released rationally.
- **Reserves without authority.** Unowned reserves get spent by whoever shouts first.
- **Tracking designed later.** Unreconciled project and ledger codes waste every month end.
- **Ignoring grant expiry.** Late orders against expiring tranches strand money while needs remain.

:::predict A project manager needs to cover costs for an **unknown-unknown** regulatory surprise that was never identified in the risk register. Which reserve covers it?
**Management reserve**. Remember: **contingency reserve** sits *inside* the cost baseline for identified risks (`known-unknowns`); **management reserve** sits *outside* the cost baseline (part of the total project budget) and requires sponsor or formal governance approval to use.
:::

:::warning Separate funding limits from total earned value
Even if a project stays under its total annual budget, exceeding a quarterly **funding limit** can halt vendor payments. Reconcile time-phased spending plans with finance cash-flow calendars early.
:::

### Reviewing cost baselines with finance early

Validate accounting treatments (CapEx versus OpEx), currency assumptions, inflation escalators, and vendor payment schedules with finance before locking the cost baseline. Catching tax, licensing, or cloud-consumption variability during planning keeps reserve draws focused on genuine delivery risks rather than basic budgeting oversights.

### Reconcile the 30-month grant to the month-18 operating decision

The finance lead should keep three amounts distinct in the approval pack: the $6.2 million construction and equipment baseline, the $420,000 contingency within that baseline, and the separately held $250,000 management reserve. The contingency is not extra authority on top of the $6.2 million. Its line-level basis should link to the risk register, including ground conditions and equipment exchange movement, with probability, impact, response owner, and remaining exposure. If a risk occurs, record the actual draw and update the estimate and remaining reserve. Do not relabel an unapproved scope increase as contingency. The management reserve remains under finance committee control and is released only through its stated decision process.

A funding map should reconcile the baseline to the three streams without implying they share one set of rules. For each stream, show committed and forecast spend, eligible categories, reporting cycle, expiry condition, and the person who certifies the claim. Weekly commitments let the construction team see purchase orders before invoices arrive. Monthly earned value and ledger reconciliation show whether recorded progress supports the cost forecast. Quarterly grant checks confirm eligible spend and evidence while there is still time to correct a coding or documentation issue. A variance report should distinguish a real cost forecast change from a timing shift between funding periods.

The grant expires if eligible funds remain unspent after month 30, but avoiding expiry is not a reason to place premature or unnecessary orders. The project manager should overlay the procurement lead times, delivery dates, acceptance gates, and invoice cycles on the grant calendar. An equipment order that arrives after the eligible period may be a material risk even if its purchase order is issued earlier. Assign each at-risk package an owner and an action date, then escalate when the forecast shows insufficient time for delivery and acceptance. The board can then choose a compliant resequencing or seek a formal funding decision rather than incur an unsupported commitment.

The separate operating-cost paper is due in month 18, twelve months before the grant period ends. It should identify the post-opening technicians, consumables, service support, and university funding route, with an accountable budget owner and approval date. That paper is not a reserve request and should not be hidden in the construction contingency. The decision gate must occur early enough for the university cycle to approve recurring costs before the facility opens. A useful monthly report therefore shows current construction forecast, contingency used and remaining, management-reserve requests awaiting committee action, grant conditions, expiry-sensitive commitments, and status of the month-18 paper. The finance committee can act on a named issue instead of discovering at opening that equipment is funded but operations are not.



:::exam-lens What the July 2026 ECO tests
- Analyse life cycle needs with funding conditions and excluded costs stated.
- Quantify contingency from risks and hold management reserve separately with named release authority.
- Plan tracking cadence, baseline, and ledger reconciliation before first spend.
- Anticipate expiry and future finance challenges in the spend plan overlay.
:::
