---
id: pspo-l-18
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-products-3
lang: en
title: Use Evidence-Based Management to guide investment
summary: Inspect customer outcomes and organizational capability instead of optimizing one isolated metric.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - Scrum is founded on empiricism
  - The Product Owner is accountable for maximizing the value of the product
- url: https://www.scrum.org/pathway/product-owner-learning-path/evolving-the-agile-organization/evidence-based-management
  title: Product Owner Learning Path, Evidence-Based Management
  checked: '2026-12-31'
  expect:
  - Evidence-Based Management
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Conversion improves while retention falls
A subscription service simplifies account creation. Sign-up conversion rises from 42 percent to 51 percent. After six weeks, fewer new customers renew and support contacts increase. The Product Owner is asked to scale the change because the conversion chart looks positive. The team needs to inspect what improved, what got worse, and whether the change created durable customer value.
:::

## Use measures to answer a product question

Evidence-Based Management (EBM) is an empirical approach that helps organizations improve outcomes under uncertainty. It uses goals, measures, and experiments to help people make decisions. Metrics are useful when they answer a question. They can mislead when teams optimize a number without understanding the behavior or outcome behind it.

The conversion rate rose by nine percentage points. That is a real observation if the measurement is consistent. It does not show whether customers understood the service, chose a suitable plan, or remained satisfied. The retention decrease and support increase are also signals. The Product Owner should examine cohort definitions, customer mix, and other changes during the same period.

An important first question is whether the simplified flow attracted customers who were less likely to need the service. Perhaps the new flow made low-intent signups easier. Perhaps the service had a billing defect. Perhaps support contacts rose because users activated faster and encountered an onboarding gap. The Product Owner should not choose one explanation before inspecting the evidence.

## Use complementary value lenses

EBM commonly examines four Key Value Areas: Current Value, Unrealized Value, Time-to-Market, and Ability to Innovate. These areas help an organization consider different aspects of value and capability. They are lenses, not a checklist where every product must maximize every measure at once.

Current Value asks how much value the product currently delivers to customers and the organization. Renewal rates, satisfaction, or task success may contribute, depending on the product. Unrealized Value concerns possible future value if unmet needs were addressed. Time-to-Market examines how quickly the organization can deliver value or learn. Ability to Innovate considers whether the organization can continue to create value, including the constraints that slow it down.

| Key Value Area | Subscription service question | Example evidence |
|---|---|---|
| Current Value | Do current customers receive a useful service? | Renewal, task completion, support themes |
| Unrealized Value | Which unmet need may be worth addressing? | Interviews with churned customers, feature gaps |
| Time-to-Market | How long to deliver or validate an option? | Cycle time for a small onboarding change |
| Ability to Innovate | What limits future product learning? | Shared data dependencies, release bottlenecks |

One measure cannot represent an entire Key Value Area. A high renewal rate can hide a shrinking customer segment. A short cycle time can coexist with poor product outcomes. A product team should select measures that fit the decision and explain their limitations.

## Check the measurement before acting

The product team should compare retention cohorts before and after the flow change. Are new customers observed for the same number of weeks? Does the renewal measure include paused accounts? Did pricing or marketing change? Are support contacts normalized by active customers? Without these definitions, the team may react to a measurement artifact.

Suppose 1,000 people saw the old signup flow, and 420 completed it. Under the new flow, 1,000 saw it and 510 completed. That is an increase of 90 completions. If 120 of the 420 old-flow signups renewed but only 110 of the 510 new-flow signups renewed, the renewal proportions are about 28.6 percent and 21.6 percent. These figures suggest a tradeoff, but they do not prove that the flow caused the renewal difference. Customer acquisition sources and observation windows may differ.

Use a suitable denominator and time window. A raw count of support contacts will rise if the customer base grows. Contacts per active customer may be more informative, but it can still hide severity. A single severe billing incident matters differently from a password reset question. Pair the metric with categorized support evidence and customer conversations.

## Connect measures to a decision

The Product Owner might order a focused investigation into why recently acquired customers do not renew. The team could interview a small sample, inspect account activation behavior, and compare support contacts by onboarding step. A product experiment could offer clearer plan guidance to one group and inspect both completion and early retention.

An experiment should have an explicit decision. If the change increases signups but worsens customer fit, the team may revise the flow rather than scale it. If the lower retention is unrelated to onboarding, the team may address another product issue. If there is no reliable way to distinguish the causes, the next step may be better instrumentation.

EBM does not tell the Product Owner which metric to optimize or which product feature to build. It provides a way to make goals, measures, and experiments visible. The Product Owner still needs judgment about customer benefit, business strategy, risk, and the Product Goal.

## Avoid local optimization and metric gaming

A conversion target can encourage teams to remove information customers need before purchase. A support target can encourage agents to close cases quickly rather than resolve them. A deployment-frequency target can result in tiny releases with no customer impact. Measures shape behavior, so teams should inspect whether incentives conflict with value.

Use more than one indicator when a single metric creates a blind spot. Do not combine unrelated measures into a score unless the relationship is defensible. Report uncertainty. If a number moves in the desired direction while important customer outcomes worsen, investigate instead of celebrating the headline.

The team may discover that a metric is no longer useful. Stop using it or redefine it transparently. Do not preserve a dashboard merely because leadership is accustomed to it. Product measurement should help the organization learn, not create a permanent reporting burden.

:::predict Sign-ups rise, renewals fall, and support contacts increase. Should the Product Owner scale the flow because conversion improved?
Not yet. Inspect cohort definitions, customer mix, retention, support themes, and possible causes. The team should understand the tradeoff and run a useful experiment before expanding an uncertain change.
:::

:::exam-lens Combine value, learning, and capability
EBM helps teams inspect current outcomes, potential value, delivery speed, and ability to innovate. Avoid optimizing a single metric without context. Use evidence to guide a decision, then adapt based on what the team learns.
:::

## Choose a useful goal before choosing a chart

Start with a goal such as helping new customers complete a first valuable task and continue using the service. Then choose measures that show whether the outcome is moving. A chart should include its population, time window, and definition. If customers are acquired through different channels, compare like cohorts or explain the difference. Share what the evidence cannot establish. This lets stakeholders challenge the interpretation and helps the team avoid making a product decision from a visually persuasive but incomplete dashboard.
