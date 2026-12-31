---
id: focp-l-4.2b
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-4.2]
lang: en
title: "Negotiated discounts, private pricing, and interruptible capacity"
summary: "Work the rate levers that sit outside standard commitment instruments: enterprise agreements, private pricing, marketplace offers, and spot capacity with its architectural cost."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/rate-optimization/
    title: "Rate Optimization (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "discounts are often private, covered by non-disclosure rules, and not shared publicly"
      - "spot instances are essentially spare capacity offered at a discounted rate"
      - "information on contract commitments in a separate dataset"
  - url: https://www.finops.org/framework/capabilities/architecting-workload-placement/
    title: "Architecting & Workload Placement (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "balance scale, speed, cost, skills, and operational constraints"
      - "define success measures and validation approach"
review:
  expert: { by: "Codex technical AI", date: "2026-12-31" }
  second: { by: "Codex editorial AI", date: "2026-12-31" }
status: published
---

:::brief Alderbrook Health and the discount that stopped at the service line

Alderbrook Health signed a multi-year agreement with its main cloud provider that carries negotiated discounts on compute and object storage. The finance business partner rebuilt the run rate by applying the blended discount to every cloud invoice line, which is how the imaging archive was forecast. The actual bill came in higher, because the managed database service and the support plan sit outside the service schedule in the agreement. In the same month a data team moved a re-indexing job onto interruptible instances to chase a lower rate, and the job was reclaimed twice before it finished. Nobody had asked whether that job could tolerate a recall, and nobody had mapped which invoice lines the agreement actually covers.

:::

## Negotiated discounts live in a contract, not a console

Organizations manage rates by negotiating discounts with providers of consumption-based services, and the FinOps Foundation's framework treats that as a first-class lever alongside commitment purchases. It also sets expectations about visibility: negotiated or organization-specific discounts are often private, covered by non-disclosure rules, and not shared publicly. Two consequences follow.

A public price list cannot confirm the terms of a private agreement. Start with the signed rate schedule and verify it against detailed charges. The invoice may summarize multiple services. Procurement usually manages the contract, while the FinOps team supplies evidence of past consumption and planned changes. Those inputs help the buyer understand where a discount would actually benefit the business.

That division of labour is the part practitioners underestimate. A negotiation is only as good as the demand evidence behind it. The framework lists the supporting activities by name: tracking historical and projecting future technology category consumption, communicating key technology cost and business drivers, and fostering collaboration between procurement and other personas to support negotiations. If procurement walks into a renewal with a total spend figure and no view of growth, seasonality, or which services are about to be re-platformed, the provider has the better information.

The framework adds a compliance note worth repeating to any team that handles rate data: be sure to understand your contractual obligations with respect to any of your agreements and follow them. Negotiated terms can carry restrictions on who may see them, how they may be benchmarked, and what happens if usage falls below a committed minimum.

## Interruptible capacity is a rate lever with an architecture bill

Spot pricing lets a team use spare provider capacity at a lower rate. The provider can reclaim it, so a running job may lose its machine before it finishes. Check where the job saves progress, how long a restart takes and what the deadline allows before counting the lower rate as a saving.

The provider can reclaim Spot capacity while a job is running. Can the job restart from a checkpoint? Can a queue hold new work until capacity returns? If the system retries an operation, make it idempotent so the retry cannot apply the same change twice. Consider fallback capacity too. FinOps and engineering should compare the expected savings with the cost of those changes and the remaining interruption risk.

The framework also makes a second point about workload design: spot can also be considered usage optimization, because it involves changing the workload to support and use the offering. That dual identity is not a technicality. It explains why a spot proposal has to be reviewed by both lenses at once. The rate falls immediately. The engineering cost, the retry logic, the monitoring, and the fallback capacity all arrive in the same sprint.

| Workload property | Fits interruptible capacity | Why |
|---|---|---|
| Batch processing with checkpointed progress | Yes | The job can resume from the last checkpoint after a recall |
| Stateless request serving with other capacity behind it | Yes, with a fallback pool | The recall removes capacity but not correctness |
| A single node holding an in-memory build cache | No | A recall destroys work that cannot be replayed cheaply |
| A database primary with a fixed placement requirement | No | The architecture does not tolerate a recall |
| Rendering or simulation with independent units | Yes | Units are retried independently |

Treat this as a screen, not a rulebook. The decision depends on the constraints your service carries, and the framework's placement guidance asks teams to balance scale, speed, cost, skills, and operational constraints rather than optimising one axis.

## Comparing the levers that are not commitment purchases

Practitioners tend to reduce rate optimization to reserved instances and savings plans because those are the instruments with a purchase button. The framework lists more, and each has a different owner and a different failure mode.

| Lever | Who owns it | What it depends on | Main risk |
|---|---|---|---|
| Negotiated or organization-specific discount | Procurement, with FinOps data | Credible demand evidence and contract terms | Terms that do not cover the services you actually buy |
| Private pricing or a marketplace offer | Procurement and the vendor | A defined scope, term, and billing path | Scope drift between the offer and the invoice |
| Spot or interruptible capacity | Engineering, with FinOps analysis | Workload tolerance for recall | Work lost, or a fallback that costs more than the saving |
| Promotional or special programme discount | FinOps and procurement | Eligibility and an expiry date | Coverage that ends without anyone noticing |
| Alternative technology category or location | Architecting and FinOps together | Constraints, residency, latency, performance | A cheaper option that fails a non-functional requirement |

The framework encourages teams to use discounting mechanisms such as spot, marketplace offers, and promotional programs, and to consider using alternative technology categories and locations. The last row is the one that crosses into another capability. Moving a workload to a cheaper region is a placement decision with a rate benefit, not a rate decision, and the framework's placement page is the place to check the constraint question.

## Proving what the agreement actually delivered

Match the eligibility rules and rates in the contract to the relevant usage. Compare expected charges with the billing export and reconcile the billed total to the invoice. In this example there are no prepayments, taxes or separate credits, so billed and effective cost coincide. When they differ, use billed cost for invoice reconciliation and explain the amortization separately.

```csv
service,list_cost,negotiated_discount,effective_cost,covered_by_agreement
compute_vm_hours,41200,3296,37904,yes
object_storage,8600,688,7912,yes
managed_database,19400,0,19400,no
support_plan,5200,0,5200,no
```

The 8 percent discount saved 3,296 on compute and 688 on storage, a total of 3,984. Applying that rate to the excluded database and support lines would overstate the discount by another 8 percent of 24,600, or 1,968. Forecast each service using its own applicable terms.

The framework notes that the FOCUS specification now includes information on contract commitments in a separate dataset, which matters here because an enterprise agreement is a contract commitment with terms, a period, and a scope. Having those terms in a comparable dataset is what lets a team compare a negotiated agreement with a commitment purchase on the same footing, and track whether the agreement's benefit is being delivered across providers and categories.

For the spot decision, the same discipline applies in reverse. Measure the saving on the lines that ran on interruptible capacity, then subtract the cost of the retries, the fallback capacity that sat idle, and the engineering time spent on the retry logic. The framework asks teams to assess the return on investment of optimization activities by weighing expected savings against the effort, risk, and disruption required to implement them. A spot pilot that ignores the fallback pool will always look better than it is.

:::exam-lens Who owns the negotiation, and what spot really is

Consider two decisions. The first is ownership. Negotiated discounts are managed by the procurement persona, with the FinOps team supplying historical and projected consumption and cost drivers. An answer that says the FinOps team negotiates the contract, or that procurement should own the consumption data, is wrong. An answer that says negotiated rates are public and can be benchmarked from a price list is also wrong.

The second is the nature of spot. It is spare capacity that the provider may recall, offered at a discounted rate. It is not a commitment, it does not guarantee capacity, and the framework treats it as both a rate lever and a usage optimization because the workload has to change. Consider a scenario asking why a spot migration failed, where the correct answer is that the workload could not tolerate recall, not that the discount was unavailable.

:::

:::warning Do not spread a negotiated rate across the whole bill

A blended discount rate is a forecasting convenience that turns into a reporting error. Calculate effective cost by service from the detailed export, and keep a list of the services the agreement excludes. At Alderbrook the excluded managed database line was larger than the entire discount. The same mistake appears with commitments: a savings plan does not discount every service, and a coverage figure computed against total spend will mislead the purchase decision. Keep the excluded services in a named list and review that list at every renewal.

:::

:::predict A team proposes moving a nightly analytics job to interruptible instances to cut its rate by a large margin. What must be true before this counts as a rate optimization rather than a risk?
The job must tolerate a recall. That means it can be interrupted and resumed without losing work, through checkpoints or independent units that can be retried, and the team must accept that the capacity may not be there when the job starts. If neither holds, the correct answer is a different instrument or a different architecture, not spot. The framework's guidance is to weigh the value of the rate against the risk and the architectural work required, and to consult engineering before committing to it.

:::

## What Alderbrook put in the renewal pack

Alderbrook rebuilt the agreement analysis in three columns: service, list cost, effective cost. That produced a named list of two services the agreement does not cover, and a decision to negotiate the managed database into the next schedule. The demand evidence went in alongside it: eighteen months of consumption by service, the two re-platforming projects that would move a third of the compute, and the seasonality the finance partner had been smoothing out of the forecast.

The re-indexing job stayed on spot, but with a checkpoint every ten minutes and a small on-demand pool that picks up the work when capacity is recalled. The team measured both, and the saving survived the subtraction. Neither change was dramatic. Both were defensible at the renewal table, which is what the agreement negotiation actually rewards.
