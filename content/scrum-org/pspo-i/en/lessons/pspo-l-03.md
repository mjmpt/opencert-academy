---
id: pspo-l-03
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-products-2
lang: en
title: A Product Goal that narrows the next decision
summary: Describe a future product state that gives the Scrum Team a useful target for ordering work.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - The Product Goal describes a future state of the product
  - The Product Owner is accountable for maximizing the value of the product
- url: https://www.scrum.org/pathway/product-owner-learning-path/understanding-and-applying-the-scrum-framework/scrum-artifacts
  title: Product Owner Learning Path, Scrum Artifacts
  checked: '2026-12-31'
  expect:
  - Scrum Artifacts
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief A shared login request has three meanings
A public library consortium asks for one account system for 14 branches. The central office wants a single sign-on service. Librarians need a reliable way to register patrons during evening outages. Patrons want to reserve books without visiting the library. The Product Owner must help the Scrum Team form a target that guides tradeoffs without assuming the central office’s preferred design solves every need.
:::

## Use the Product Goal as a product target

The Product Goal is a commitment associated with the Product Backlog. The Scrum Guide describes it as a future state of the product that can serve as a target for the Scrum Team to plan against. It is not a bucket of features or a delivery date. The Product Owner is accountable for maximizing product value, and an understandable goal helps the team focus its work toward a coherent result.

The library request could become a technically clear goal: “Deploy the new identity provider to all branches by September.” That sentence names a technology and a date. It does not say whether patrons can reserve books more easily, whether staff can serve people during outages, or how the product should behave for a patron who does not have a smartphone. A product target should let the team inspect whether it has reached a better state.

One possible goal is: “Patrons can reserve and collect books through any branch using one account, while librarians can complete essential registration when the network is unavailable.” This gives the team a direction and makes an operational condition visible. It still needs refinement. What does “essential registration” mean? Which patron groups cannot use online reservations today? What outages are common enough to plan for? Those questions belong in product discovery and backlog refinement, not as hidden assumptions inside a polished sentence.

## Let one goal organize options, not enumerate them

A Product Goal should reduce the number of unrelated choices competing for attention. It does not eliminate all uncertainty. It gives the team a basis for asking whether an item contributes to the target, whether it is necessary now, and what the team should learn before investing further.

Suppose the backlog contains these requests: central identity integration, a reservation flow, branch kiosk support, offline registration, staff training, and a new reporting dashboard. The goal can help expose relationships. The reservation flow may be the most visible patron outcome. Offline registration may be a constraint for access and service continuity. The dashboard may support managers but not directly help patrons reserve a book. Training could be essential to make the new process work, even though it is not software.

| Candidate item | Connection to the goal | Question to inspect |
|---|---|---|
| Reservation flow | Directly supports patron access | Can a patron complete a reservation without staff help? |
| Offline registration | Supports service during outages | Which records must be created or queued offline? |
| Identity integration | May simplify access | Does it reduce friction for current patrons? |
| Manager dashboard | Indirectly supports oversight | Which decision changes because of this report? |
| Staff training | Supports operational adoption | Can staff complete the new process in a realistic shift? |

The table is a discussion aid. It does not replace ordering. The Product Owner considers value, risk, learning, dependencies, and timing. Developers can clarify technical effort and implementation alternatives. Stakeholders can explain service constraints. The Product Owner remains accountable for Product Backlog management and should make the order understandable.

## Define a goal that can be inspected

A useful Product Goal has enough detail to guide decisions, but not so much detail that it prescribes every implementation step. It should make the future state understandable. A team should be able to ask what evidence would indicate progress and whether a proposed item contributes.

For the library, the team might inspect the share of sampled patrons who complete a reservation, the time librarians spend entering a new registration, and the number of requests lost during a network outage. These measures represent different dimensions. A faster online flow may be a poor result if staff cannot handle offline requests. The Product Owner should not collapse these into one number without understanding the tradeoff.

The measurement approach matters. Suppose 70 percent of online reservations complete in the first week. Is that improvement? The team needs a baseline and a clear definition of completion. It should know how many patrons were offered the flow, whether accessibility needs were represented, and whether staff manually corrected failed requests. Without that context, a percentage can give a false sense of progress.

The goal should not be a metric alone. “Reach 95 percent reservation completion” may encourage the team to change the denominator, remove difficult cases, or stop offering the flow to patrons who need help. Connect measures to a real product state. The goal should help stakeholders understand what improved, for whom, and under which conditions.

## Treat the Product Goal as a focus, not a feature contract

A Product Goal can remain in place while the team changes its route. If a single sign-on service proves difficult for patrons who do not have a mobile device, the team might explore library cards, kiosk access, or staff-assisted recovery. The team should not interpret every change in the backlog as a change of goal. The goal represents the intended future state. Backlog options can evolve.

The Product Owner may also find that the current goal is no longer useful. Perhaps branch interviews reveal that reservation access is already adequate, while patrons struggle to collect holds during limited opening hours. Perhaps the consortium loses funding for the identity integration. In those cases, keeping the old goal can direct work toward a benefit that no longer matters or cannot be achieved.

A decision to change a goal should be visible. Explain what evidence shifted, which assumptions are still valid, and what new target should guide the Product Backlog. Do not silently replace the goal because one stakeholder requested a feature. Do not preserve a goal solely because a team has already invested effort. Product work should respond to learning while preserving transparency.

## Connect the Product Goal to Sprint Goals

Sprint Goals describe the objective for a Sprint and create coherence among selected work. They should support progress toward the Product Goal. For example, a Sprint Goal might be “learn whether patrons at two branches can complete reservations using a shared account.” Its selected work can include a prototype, staff observation, and instrumentation. The work does not need to be one feature. It should create a meaningful outcome that helps the team inspect progress.

The Product Owner should avoid turning the Sprint Goal into a list of tickets. A list shows activities but can hide why they belong together. If one item becomes infeasible, Developers and the Product Owner can discuss scope while protecting the Sprint Goal. The team should not sacrifice the quality of the Increment just to mark more items done.

If a stakeholder brings new information during the Sprint, ask whether it changes the Sprint Goal or the Product Goal. A minor request may be considered for future ordering. A serious safety or legal issue might require immediate conversation. Scrum’s events and artifacts support inspection, but no phrase in a Product Goal automatically resolves a risk. The Scrum Team needs to discuss the evidence and decide the appropriate response.

:::predict A leader adds “use the central identity platform” to the Product Goal. What should the Product Owner check?
Check whether the platform is a necessary product constraint or merely one proposed solution. The goal should describe a useful future state and leave room for the team to learn which option best achieves it.
:::

:::exam-lens Separate a Product Goal from a delivery list
A Product Goal is the Scrum Team’s target future state for the product. A Product Backlog is the ordered set of possible work toward improvement. Prefer answers that keep the goal understandable, use it to inspect backlog choices, and adapt based on evidence.
:::
