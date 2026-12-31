---
id: focp-l-3.1
exam: focp
exam_version: "FinOps Framework 2026"
objective_ids: [focp-3.1]
lang: en
title: "Estimating a workload that does not exist yet"
summary: "How planning and estimating turns a proposed change into a documented scenario with pricing, shared cost and timing assumptions, and why the estimate has to survive the gate where it was made."
origin: ai-draft
sources:
  - url: https://www.finops.org/framework/capabilities/planning-estimating/
    title: "Planning & Estimating (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "estimation and exploration of potential cost and value"
      - "planning & estimating is exploratory ideation"
      - "estimates will be an input to forecasting"
      - "a common estimating method and a lightweight register"
  - url: https://www.finops.org/framework/capabilities/forecasting/
    title: "Forecasting (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "while estimating is investigative, forecasting represents establishing an expectation"
  - url: https://www.finops.org/framework/domains/
    title: "FinOps Domains (FinOps Foundation)"
    checked: 2026-12-31
    expect:
      - "connect the usage and cost data with the business value it creates"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief The estimate nobody can reopen
Northwind Retail plans to move its order-management service off a virtual machine estate onto a managed container platform. The engineering lead sends finance a single monthly figure, no range, no note on the shared observability stack, no mention of the sustainability target. Finance drops the number into the annual plan. Eight months later the first full production invoice lands well above it, and nobody can say which assumption was wrong, because the assumptions were never written down. The estimate existed as a number in a slide, not as a record anyone could test.
:::

## What estimating is for

The FinOps Foundation describes the capability as "estimation and exploration of potential cost and value", including opportunities for automation, sustainability and optimization, for workloads implemented in a particular model or models. Two words carry the weight there: exploration and scenarios. An estimate answers a question about a design that does not exist yet. It is not a funding commitment and it is not a number you defend at quarter end.

The work is led by engineering personas and supported by FinOps teams. Product, finance or leadership join when an estimate is important, impactful or complex, or when trial budget is required. That division matters on the exam: the practitioner sets the parameters, the method and the documentation standard, and the engineer produces the numbers for the scenario.

Estimating sits next to forecasting, and the two get confused. The framework states that "planning & estimating is exploratory ideation", and that "estimates will be an input to forecasting". An estimate compares options for a change. A forecast states what the organization now expects to spend and which owner will deliver which value. A budget then commits funding to that expectation. One change can generate three estimates and still produce only one forecast line, because the estimates are competing versions of the future rather than a promise about it.

Estimating is also triggered from outside the planning cycle. A rate optimization review, a usage optimization review, an onboarding decision or a reporting finding can all send work back to the estimator. Treat the capability as a service the rest of the practice calls, not a document produced once a year for the annual plan.

## Five techniques and where each one breaks

The framework lists several techniques rather than prescribing one, and it says plainly that "there is no one estimating method that fits all situations". Choosing between them is the practical skill.

| Technique | Best fit | Where it breaks |
|---|---|---|
| Cost calculator | A simple service substitution or a single service priced at list rates | Whole applications or environments that do not exist in your estate |
| Similar applications | An organization with consistent architectures and repeatable patterns | Only a starting point; it needs a genuinely comparable system |
| Extrapolation from past cost | Isolated service changes inside a large existing system | New systems with no history, and changes that alter the architecture |
| Expectations of future plans | Phased builds where development and test environments launch before production | Requires an implementation timeline; fails if every environment is assumed to start at once |
| Trial-run estimation | An environment that can be created with infrastructure as code and removed again | It spends real money, so it needs a funding source and a teardown plan |

Carbon calculators sit alongside these for environmental impact, and they are usually run on the same scenario so that cost and carbon are read together.

The last row deserves attention. A trial run means creating the environment in the cloud, letting it run for a short period, perhaps one to three days, and then removing it. The framework notes that the trial run creates a small amount of cost which must be accounted for from research and development or previously budgeted funds. It also gives you a test of the scripting that creates the environment, which is a second reason to do it. A trial run is not free, and an estimate that omits its cost is incomplete.

## The parameters that make a number usable

An estimate without parameters is an opinion. The framework asks for scenario details: the services and architecture under consideration, the technology deployment patterns the organization actually uses, and the parameters that will matter to whoever reads the result. It also asks for the desired level of accuracy and the time frame, because a two-week decision and a three-year migration need different treatment.

Four parameter groups cause most of the variance in practice:

- **Pricing model.** List or on-demand rates, discounted rates, and the commitment levels you expect to be in place. An estimate built on list price and a forecast built on amortized discounted cost will never reconcile.
- **Shared and support cost.** Shared platforms, networking, observability, support charges and other elements that the workload consumes without owning. These are the items Northwind's engineering lead left out.
- **Timing and phasing.** Consumption-based services let an organization delay environments until they are needed. A new system may launch development and test environments first and production months later. Estimate the sequence, not the finished estate.
- **Policy and non-financial impact.** Where resources may be created, which service patterns are approved, and the sustainability or operational effect of the change. The framework asks for these alongside the financial cost.

FinOps teams check that estimates follow policy, that the pricing assumptions match how the organization actually buys, and that the scenario includes shared costs and platform adjustments. If a proof of concept budget is needed to get better numbers, finance may be involved to fund it.

## The estimate as a record that travels

The most useful idea in this capability is that the same number should follow the decision. The framework calls this shifting left in planning and estimating: the same estimate travels forward with the decision, instead of a new number being invented at each gate. At crawl maturity an estimate is a single point produced in isolation by whichever team owns the decision, with no shared method and no register. At walk, a shared estimating method and a lightweight register carry one estimate across the prioritization, commercial and architecture gates, with an explicit range and confidence level. At run, every estimate carries a documented counterfactual forward to measurement and validation, where it is checked against what happened and used to recalibrate the next estimate.

That record does not need expensive tooling. A register with one row per estimate is enough to start.

```json
{
  "estimate_id": "nw-oms-2027-03",
  "change": "Order management service to managed containers",
  "technique": "trial-run estimation with similar-application cross-check",
  "pricing_basis": "amortized, one-year commitment assumed",
  "included_shared_cost": ["observability platform", "shared ingress"],
  "excluded": ["data egress to analytics warehouse"],
  "range_monthly_usd": [18400, 21600],
  "confidence": "medium",
  "trial_run_funding": "r&d pool, approved",
  "gate": "architecture review",
  "counterfactual": "remain on virtual machines at current run rate"
}
```

The framework ties this loop to a measure it calls the cost performance indicator, which compares the outcomes delivered against the cost spent. It is built from earned value divided by effective cost for the period, and it needs both a planned and an actual unit economic metric to work. A practitioner who only tracks actual against budget cannot tell whether a variance came from a worse design or from more value being delivered.

:::exam-lens Estimating, forecasting and budgeting are three capabilities
The exam tends to test the boundary. Estimating is exploratory, engineering-led, scenario-based, and produces inputs. Forecasting is an agreed expectation with named owners, built from those inputs. Budgeting is the funding commitment made to those owners. Expect distractors that describe a forecast when the stem asks about an estimate, or that claim a single technique is the standard method. Also expect a question on the trial run: it costs money, that cost needs a funding source, and it is not the same as a proof of concept with no accounting.
:::

:::predict A team needs a cost figure for a three-tier application with no comparable system in the estate and no time to run a proof of concept. Which technique fits, and what does it commit the organization to?
A trial run. Create the environment with infrastructure as code, let it run for one to three days, then remove it. The result is a realistic estimate and a test of the deployment scripting. The organization commits a small amount of real spend, which must be accounted for from research and development or previously budgeted funds, plus the effort of teardown.
:::

:::warning An estimate that never gets a counterfactual
When an estimate is approved and the project starts, the record usually stops. Six months later nobody can compare the original scenario with the outcome, and the next estimate repeats the same optimistic pricing assumption. The fix is procedural, not technical: capture the counterfactual at the gate where the estimate was accepted, and review estimate accuracy on a regular cadence with the teams that produced it. An estimate with no recorded baseline cannot be improved, only repeated.
:::

## Where Northwind's estimate went wrong

Northwind's missing assumption was not the container price. It was everything around it: the shared observability platform the service would consume, the commitment level the organization would actually sign, and the four-month gap before production traffic arrived. A trial run of two environments for three days, funded from the research and development pool, would have produced a range with a confidence level and a list of exclusions.

The revised estimate carries a low and a high figure, names what is included and what is excluded, and records the counterfactual of staying on virtual machines. Finance can now see the assumption that moves the number. The engineering lead owns a scenario instead of a slide, and the next gate reuses the same record rather than inventing a fresh figure. That is the whole point of the capability: the estimate is a durable artifact of a decision, not a number that disappears once the decision is made.
