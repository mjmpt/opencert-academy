---
id: pspo-l-08
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-products-4
lang: en
title: Refine items with Developers before a commitment
summary: Create shared understanding and smaller options without turning refinement into a promise.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - This is an ongoing activity
  - The Product Owner is accountable for maximizing the value of the product
- url: https://www.scrum.org/pathway/product-owner-learning-path/managing-products-with-agility/product-backlog-management
  title: Product Owner Learning Path, Product Backlog Management
  checked: '2026-12-31'
  expect:
  - Product Backlog Management
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief “Single sign-on for partners” has no provider list
A customer is renewing a contract in four months and requests single sign-on for all partners. The sales team calls it a small feature. Developers have not seen a list of identity providers, authentication requirements, or account recovery rules. The Product Owner needs to work with Developers to refine the need without promising a delivery date from an incomplete request.
:::

## Refinement builds shared understanding

This is an ongoing activity in which the Product Owner and Developers add detail, estimates, and order to items. The Scrum Guide does not define refinement as a formal Scrum event. It also does not require a fixed percentage of a Sprint for this work. The team chooses how to refine in a way that improves transparency and readiness for useful decisions.

The customer’s phrase “single sign-on for partners” is a starting point. It does not say how many partners exist, which identity systems they use, whether partner accounts need multiple roles, or what happens when authentication fails. A Product Owner should clarify the need and the business constraint. Developers should help explore implementation options, dependencies, and technical risk.

The intent is not to write every specification before work begins. Excessive detail can become stale, especially when a product is complex. Refinement should create enough understanding for the team to make a product decision, forecast, or plan a useful increment. When important uncertainty remains, the backlog item may be an investigation or a prototype rather than a full implementation.

## Ask questions that reveal the customer need

The Product Owner can ask the customer what partner users are trying to do, what problem occurs with current access, and what evidence would show that the problem improved. If partners repeatedly create duplicate accounts, account linking might matter. If they wait days for access approval, the issue might be provisioning. Single sign-on may solve one of these problems, but the team should not assume it solves both.

Clarify constraints without prescribing design. Contract language may require an authentication standard or a date. Security policies may require certain review steps. The Product Owner should make these obligations visible. Developers can examine how the product might meet them. If compliance or security expertise is needed, invite the responsible people to the conversation.

A rough list of questions could include:

- Which partner organizations need access in the first useful release?
- What identity systems and protocols are in use?
- Which user roles can each partner assign?
- How are access changes and account recovery handled today?
- What does the contract require, and what is merely preferred?

The questions do not mean every answer must be known before work starts. They help the team decide whether it has a small, testable next step. The Product Owner may order a discovery item to validate provider demand or clarify contract wording. Developers may identify a technical spike if a critical integration risk is not yet understood.

## Slice the work around useful learning

A broad backlog item can hide many kinds of work. The team may discover that a pilot with one partner and one provider tests the largest uncertainty. It may instead find that authorization rules must be understood first. A slice should produce a useful outcome or learning that can be inspected. It should not just move technical work into a smaller ticket while leaving the customer question unanswered.

For example, the team could begin with an account-linking prototype for one partner. Before building it, they may test whether the partner’s identity system can provide the required claims in a safe environment. If the integration is feasible, the team could implement one user path and inspect whether access setup becomes faster. If the assumption fails, the product may need a different approach.

Estimation is one input to planning, not a promise. Developers can estimate the relative size of an item after they understand enough to discuss it. An estimate may change as the team learns. The Product Owner should not use an estimate as a contract or ask one Developer to provide a guaranteed date for an uncertain integration.

| Refinement outcome | Useful when | Warning sign |
|---|---|---|
| Clarified user need | The request is solution-shaped or ambiguous | Team writes a feature without knowing the problem |
| Smaller backlog option | A broad item contains distinct outcomes | The item is split only by technical layer |
| Dependency surfaced | External systems or decisions affect progress | The dependency is hidden in an estimate |
| Investigation proposed | A key assumption could change investment | The team cannot state which decision the study informs |
| Size discussed | Developers understand the work enough to compare | The estimate is treated as a delivery commitment |

## Keep Product Owner and Developer responsibilities clear

The Product Owner is accountable for effective Product Backlog management and for maximizing product value. The Product Owner can clarify intended outcomes, constraints, and ordering. Developers decide how to perform the work and create a usable Increment. During refinement, Developers may propose alternatives the Product Owner had not considered. The Product Owner makes product decisions with that information.

A Product Owner who assigns implementation tasks to specific Developers is not refining the backlog. A Product Owner who writes acceptance details and refuses to discuss alternatives may prevent the Scrum Team from discovering a better option. Conversely, Developers should not make product ordering decisions in isolation when customer and business context is required. Collaboration supports the accountabilities; it does not erase them.

The Scrum Master can help people understand Scrum and improve how refinement works. If meetings are dominated by one department, the Scrum Master may help create more balanced participation. The Scrum Master does not own the backlog or approve each item. The team should adapt its practice while preserving the purpose of making upcoming work understandable.

## Manage deadline pressure honestly

The renewal date creates urgency, but it does not make the feature small. Ask what must be true by the renewal and what can be delivered later. Perhaps the contract requires one partner to use a supported identity provider. Perhaps the customer simply prefers all partners to be covered. These are different scopes with different consequences.

The Product Owner can communicate a forecast with assumptions. “The team is investigating one provider integration and cannot yet forecast all partner systems. We expect to review feasibility after the next Sprint. The contract requirement is still being clarified.” This answer is not evasive. It protects stakeholders from treating an uncertain estimate as certainty and gives them a useful point for another decision.

If the contract truly requires a capability by a fixed date, the team can inspect options and risks. A reduced scope, a manual fallback, or a staged rollout may be possible. The Product Owner should not promise that Developers can meet the date by working overtime. Quality and operational support still matter. The Increment must meet the Definition of Done to be considered usable.

:::predict Sales calls the feature “small,” but the team has no identity-provider list. What should happen during refinement?
Clarify the partner need and contractual constraints, involve Developers to identify dependencies, and create a bounded next step that reduces the most important uncertainty. Do not treat the sales description as an estimate or a delivery commitment.
:::

:::exam-lens Refinement is ongoing collaboration
The Scrum Guide describes Product Backlog refinement as ongoing activity, not a required meeting with a prescribed duration. The Product Owner clarifies value and ordering. Developers contribute implementation understanding. Refinement should improve shared understanding without promising every item for a specific Sprint.
:::
