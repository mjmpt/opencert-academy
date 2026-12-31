---
id: pspo-l-02
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-products-1
lang: en
title: Connect business strategy to product bets
summary: Make the choices and assumptions behind a product direction visible to the Scrum Team and stakeholders.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - The Product Owner is accountable for maximizing the value of the product
  - The Product Backlog is an emergent, ordered list
- url: https://www.scrum.org/pathway/product-owner-learning-path/managing-products-with-agility/business-strategy
  title: Product Owner Learning Path, Business Strategy
  checked: '2026-12-31'
  expect:
  - Business Strategy
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Reduce food spoilage without losing rural customers
A regional food distributor is losing money when chilled goods arrive late or expire in small rural stores. Leaders have proposed buying sensors, optimizing routes, and building a new warehouse. The Product Owner for the distributor’s ordering and delivery product has limited team capacity. The product needs a direction that supports the business strategy while avoiding three simultaneous bets with unclear evidence.
:::

## Strategy is a set of choices

Business strategy explains how an organization intends to achieve its goals under real constraints. It involves choices about customers, problems, capabilities, investments, and risk. It is not the same as listing aspirations. “Grow revenue and improve service” names desirable results, but it does not explain where the organization will focus or how it expects to succeed.

A product’s vision translates a broader direction into a purpose for one product. The Product Owner can help connect product work to business strategy by making the relationship clear. This does not make the Product Owner the sole author of corporate strategy. It means the Product Owner understands the strategic context well enough to make product decisions and to surface conflicts.

In the distributor case, the board may choose to compete by giving small rural stores reliable deliveries that larger competitors do not provide. That is a strategic choice. The Product Owner can ask what product capability would support it. Better delivery windows might matter more than an advanced route optimizer if stores cannot forecast demand. Sensor data might be useful only where temperature excursions cause the largest loss.

The distinction matters because a list of initiatives can hide a lack of choice. If the organization funds sensors, route optimization, and a warehouse at once, it may spread learning and capacity across unrelated efforts. A strategy should help explain why one bet is preferred now and what evidence would justify another bet later.

## Turn a strategic statement into a product hypothesis

A Product Owner can make a strategic link visible through a short chain of reasoning:

```text
Business challenge: spoilage and unreliable rural service
Strategic choice: prioritize dependable delivery for smaller rural stores
Product outcome: fewer late or unusable deliveries for those stores
Product hypothesis: better demand and delivery signals will help staff act earlier
First learning step: compare current delivery records with store receiving reports
```

This chain is not a Scrum artifact or a required template. It is a way to test whether a backlog proposal has a plausible connection to the strategy. Each line can be challenged. Perhaps route disruptions, not demand signals, explain most losses. Perhaps rural stores cannot use a mobile tool in their receiving area. Learning may change the hypothesis while preserving the strategic intent.

A strategy must also acknowledge what the organization will not do now. If the distributor focuses on rural reliability, it might postpone custom reporting for large urban accounts. That choice can create real consequences. The Product Owner should not hide them behind a generic priority score. Stakeholders can inspect the tradeoff and decide whether the strategic choice still makes sense.

## Compare product bets with evidence and cost

Suppose leaders ask for a $300,000 sensor rollout. The estimate assumes 60 stores, replacement batteries every year, and a 20 percent reduction in spoiled stock. Recent loss reports show that only 18 stores account for 70 percent of write-offs, but the data mixes late arrivals with storage errors. Buying all sensors now would commit capital before the cause is understood.

The Product Owner and Developers might consider a smaller pilot in six stores. If each sensor costs $900 installed, the initial equipment cost would be $5,400, before support and data integration. The team could also compare low-cost receiving logs at six matched stores. Neither test guarantees a conclusion. The sample may not represent the full network. But a bounded test could reveal whether temperature excursions are frequent enough to justify broader investment.

| Product bet | What it could improve | Main uncertainty | Early evidence to inspect |
|---|---|---|---|
| Sensor pilot | Detect temperature excursions | Whether excursions explain spoilage | Excursion frequency and linked write-offs |
| Route adjustment | Reduce late arrivals | Whether routing is the dominant cause | Arrival variance by route and day |
| Receiving workflow | Catch damaged or warm stock | Whether store reporting is reliable | Time to report and confirm incidents |
| New warehouse | Increase regional capacity | Whether capacity is the binding constraint | Current utilization and rejected orders |

The table is not a scoring formula. It helps stakeholders compare different kinds of evidence. A large warehouse may solve a capacity problem but be an expensive answer to a reporting problem. A sensor pilot may generate data but create an ongoing maintenance burden. A useful decision considers expected benefit, cost, risk, learning, and the time needed to act.

## Keep strategy connected to the Product Backlog

The Product Backlog is an emergent, ordered list of what is needed to improve the product. The Product Owner is accountable for its effective management. A strategic choice should influence ordering, but it should not make the backlog static. New information can change the relative value of an item or reveal that an assumption was wrong.

Suppose the first pilot indicates that rural delivery delays are the main factor, while temperature excursions are rare. The Product Owner may order route visibility work ahead of sensor coverage. That adjustment should connect to the strategic goal of reliable service. It should not be described as abandoning strategy simply because the first proposed solution changed.

The Product Owner can explain an order with a brief rationale: which outcome an item supports, what uncertainty it reduces, what dependency it addresses, and why it precedes another option. This rationale supports transparency. It also gives stakeholders a way to correct outdated assumptions. If store managers report a seasonal change, the order may need inspection again.

Developers should help explore options during refinement. A Product Owner should not hand down detailed technical instructions under the label of strategy. Developers can estimate size, explain coupling, and identify quality risks. The Product Owner provides product context and makes product tradeoffs. The Scrum Team can then choose a useful slice toward a Product Goal.

## Forecast the strategy as a hypothesis, not a guarantee

A strategy can guide forecasts, but it does not remove uncertainty. Executives may ask for a date when all rural stores will receive reliable deliveries. The Product Owner should explain what is known, what depends on suppliers or operating practices, and which options could change the expected timeline.

A forecast might state that the team expects to inspect the pilot results in six weeks, assuming the six stores provide complete delivery and waste records. The forecast should not say that spoilage will fall by 20 percent unless evidence supports that outcome. Separate the time to learn from the time to realize the benefit. The product may require operational changes outside the Scrum Team’s control.

The Product Owner should revisit the strategic link when evidence shifts. If rural stores have low adoption because delivery schedules are already stable, the organization may need to investigate a different problem. If a new competitor changes customer expectations, the current positioning may no longer be useful. Product strategy is a living set of choices, not a slide that protects earlier investment from inspection.

:::predict The pilot finds only two temperature excursions, but repeated late arrivals in the same stores. Which bet should receive further inspection?
The evidence points toward delivery reliability as a stronger current explanation. The Product Owner should inspect route and arrival information before expanding sensor purchases. The finding does not prove that route changes will solve the problem, so the next step should test that hypothesis.
:::

:::warning Do not confuse strategic alignment with executive preference
A stakeholder’s seniority does not establish that an item supports the business strategy. Ask which customer or business outcome it serves, what evidence supports the assumption, and what tradeoff follows. Respect constraints and decision rights while keeping the reasoning visible.
:::

:::exam-lens Follow the chain from business choice to product outcome
A PSPO I scenario may ask how a Product Owner connects strategy and backlog work. Favor an answer that clarifies the strategic choice, states a product outcome, uses evidence to order options, and adapts when assumptions change. A fixed feature roadmap is not proof of strategic alignment.
:::
