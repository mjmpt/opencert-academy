---
id: pspo-l-01
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-products-1
lang: en
title: A Product Vision that guides choices
summary: Turn a desired customer and business outcome into a durable direction for product decisions.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - The Product Owner is accountable for maximizing the value of the product
  - The Product Goal describes a future state of the product
- url: https://www.scrum.org/pathway/product-owner-learning-path/managing-products-with-agility/product-vision
  title: Product Owner Learning Path, Product Vision
  checked: '2026-12-31'
  expect:
  - Product Vision
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Replace the fare card, or solve the queue?
A regional transit operator asks its product team to replace a paper fare card with a mobile application. Riders complain about queues at busy stations. Conductors say that mobile coverage drops in several tunnels. The finance director wants fewer cash handling costs. A Product Owner needs a direction that helps the team choose what to learn and build without treating the requested app as the only possible answer.
:::

## Start with the people and the problem

A Product Vision expresses the purpose and desired future of a product. It helps people understand why the product exists and whom it should serve. It is not a project charter, a quarterly feature list, or a prediction that a particular design will succeed. Scrum does not prescribe a vision template. The Product Owner is accountable for maximizing product value, and a clear vision can help the Scrum Team and stakeholders reason about that accountability.

The transit request names a solution: “replace the paper card with an app.” It also hints at several different needs. Riders may want to board faster. Conductors may need to validate a fare where connectivity is poor. Finance may want lower processing costs. Those needs can overlap, but the team should not assume that one interface change satisfies all of them.

A useful first step is to describe the customer situation without naming a feature. For example: “People who use the regional network can pay and prove eligibility quickly, including where mobile coverage is unreliable.” This is still a hypothesis about value. It makes the intended users and outcome more visible than “build the new ticketing app.” It also leaves room for more than one implementation path.

## Keep direction separate from solution detail

A vision should be stable enough to orient decisions and flexible enough to survive learning. The team may discover that a stored-value card with offline validation serves riders better than a phone-only flow. If the vision is tied to the outcome, the team can consider that evidence. If the vision is a named feature, changing direction can appear to be failure even when it improves the product.

A Product Goal is a nearer target for the Scrum Team. The vision can express a wider purpose, while the Product Goal describes a future state the team can work toward. The Scrum Guide defines the Product Goal as a commitment for the Product Backlog. The Product Backlog contains what is needed to improve the product. A vision should therefore inform goals and backlog choices without being confused with either artifact.

| Statement | Role in product work | Transit example |
|---|---|---|
| Vision | Long lived purpose and intended benefit | Make fare payment and eligibility simple across the regional network |
| Product Goal | A target future state for the product | Riders on two pilot routes can complete fare validation without a queue |
| Product Backlog item | A possible change or learning step | Test offline fare validation with conductors on a tunnel route |
| Sprint Goal | The objective for one Sprint | Learn whether stored credentials work in the low coverage stations |

These statements should connect, but they answer different questions. A backlog item is not a vision just because it is important. A Sprint Goal should not be a list of unrelated tickets. The Product Goal should help the team decide whether an item contributes to a coherent product result.

## Test whether the vision helps a real decision

A vision is useful when it helps people make tradeoffs. Suppose one proposed change improves cash handling costs but makes fare checks slower for riders. Another reduces queues but requires conductors to carry a second device. The vision should help the Product Owner ask which benefit is central, whose experience might worsen, and what evidence is required before choosing.

The Product Owner can make the direction concrete by asking four questions. Who should benefit? What important situation should improve? What product capability might support that improvement? What would count as evidence that the situation changed? The third question is deliberately tentative. Capabilities are candidates, not commitments.

Consider a pilot with 400 fare transactions over five weekdays. The team observes a median boarding time of 19 seconds at stations with paper cards and 12 seconds with the prototype. At two tunnel stations, 14 percent of prototype validations fail on the first attempt. These measures do not yet prove the prototype is better overall. The sample is small, tunnel conditions may vary, and the team has not heard from riders who need accessibility support. The vision can guide what to inspect next without forcing an early launch decision.

A sensible Product Owner might ask the team to compare the error rate by station and observe riders who use assistive technology. The team may also compare conductors’ time spent resolving a failed validation. The next Product Backlog item could be an experiment or a product change. It should be ordered according to expected learning and value, not because a stakeholder used the word “urgent.”

:::predict The finance director asks the team to make “mobile payment adoption” the vision. What is missing?
Adoption is a possible measure, not a complete purpose. The statement does not say which people benefit, what situation improves, or whether the mobile approach solves the network’s connectivity and accessibility needs.
:::

## Translate the vision into focused options

A vision does not dictate one roadmap. The Product Owner may explain the desired direction with a short narrative, a product strategy, or a diagram. The format is secondary to shared understanding. People should be able to describe the intended benefit and how current product choices relate to it.

One practice is to make the reasoning behind an item explicit. The Product Owner can write: “We believe offline validation at tunnel stations will reduce queue delays for riders who travel during peak periods. We will first test stored credentials with conductors on two routes. If first-attempt failures remain high, we will compare a different device flow before expanding the pilot.” This note links a user outcome, an assumption, and a learning step. It does not claim that the experiment will work.

The Product Owner should invite Developers into this conversation. Developers understand technical constraints and can identify options that are not obvious from a stakeholder request. The Product Owner does not decide the implementation alone. Developers do not own product direction. Together, they can inspect which choice is feasible and what uncertainty should be reduced first.

Stakeholders also need a way to challenge the direction. At a Sprint Review, they can inspect the Increment and discuss changes in the market, user needs, and operational environment. The event is not a gate where the Product Owner asks for approval of every backlog item. Its purpose includes inspecting the outcome and adapting what to do next. If a regulator changes fare rules or a pilot uncovers an access barrier, the product direction may need reconsideration.

## Watch for vision language that hides a decision

Phrases such as “be the best,” “digitize the experience,” or “transform mobility” sound ambitious but often do not support choices. They can mean different things to riders, operators, and finance. A direction should be understandable in the context of a real product and its customers.

Another risk is a vision that names many target groups without saying which need matters most. Serving every rider, every operator, and every finance goal equally may be impossible. The Product Owner should explain how choices will be made when outcomes conflict. This does not mean ignoring minority users. It means making tradeoffs visible and checking whether the product excludes people who depend on it.

A third risk is treating the vision as fixed because it appears in a presentation. If repeated evidence shows that the intended benefit is not achievable or no longer matters, the Product Owner should work with stakeholders to revisit the direction. A change should be explained with evidence and consequences. Random changes create confusion. Evidence-based changes protect learning.

:::exam-lens Distinguish purpose from implementation
The exam may describe a Product Owner facing a requested feature. Look for an answer that clarifies the desired product outcome, connects options to that outcome, and keeps the implementation open to evidence. A feature list alone is not a Product Vision.
:::
