---
id: ctfl-l-4.5
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.5]
lang: en
title: "Collaboration-based test approaches: user stories, acceptance criteria, and ATDD"
summary: "Shift from defect detection to defect avoidance using collaborative user story writing (3Cs and INVEST), classify scenario-oriented and rule-oriented acceptance criteria, and derive positive, negative, and non-functional ATDD test cases before coding."
origin: ai-draft
sources:
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect:
      - working software
      - customer collaboration
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect:
      - Product Backlog
      - Definition of Done
      - Scrum Team
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Traceability glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - traceability
      - requirements
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Three roles discovering two different meanings of "instant refund"
A product owner asks for *"instant refunds for canceled orders."* Developers interpret that as issuing an asynchronous refund webhook within five minutes; testers assume funds must appear synchronously before the button spinner stops; customer support expects partial refunds to be supported too. Writing tests only *after* coding guarantees rework. Bringing business, development, and testing together *before* implementation clarifies every rule upfront and turns shared examples directly into executable tests.
:::

## Defect avoidance through collaboration

Black-box, white-box, and experience-based techniques focus primarily on **defect detection** once a specification or build exists. **Collaboration-based test approaches** add an even stronger lever: **defect avoidance**. By uniting business representatives, developers, and testers early to clarify requirements and write concrete examples together, teams eliminate ambiguity before a single line of faulty code is written.

This shift builds directly on Agile principles of **customer collaboration** and shared ownership across the **Scrum Team** and **Product Backlog**.

## Collaborative user story writing (FL-4.5.1)

A **user story** describes a discrete piece of functionality valuable to a user or purchaser of a system. The widely adopted template captures **who**, **what**, and **why**:

> *"As a [role], I want [goal/feature], so that [resulting business value for the role]."*

For example: *"As a returning shopper, I want to cancel an unshipped order myself, so that I can fix ordering mistakes without waiting for support."*

### The 3Cs of every user story

Ron Jeffries' **3Cs** remind teams that the written ticket is never the entire requirement:

| C | Meaning | Practical artifact or activity |
|---|---|---|
| **Card** | The concise medium describing the story | Index card, sticky note, or Product Backlog item in a tracker |
| **Conversation** | Ongoing dialogue explaining how the software will actually be used | Backlog refinement, example mapping, brainstorming, mind mapping (verbal or documented) |
| **Confirmation** | Concrete conditions proving the story is complete | **Acceptance criteria** used for validation and acceptance testing |

Collaborative story writing frequently uses techniques such as **brainstorming** and **mind mapping**. Combining the **three perspectives** (the "Three Amigos": **business**, **development**, and **testing**) builds a shared mental model where business explains value, developers assess feasibility and edge constraints, and testers expose missing negative paths and testability gaps.

### INVEST quality criteria

Good user stories satisfy the **INVEST** acronym (Bill Wake):

| Letter | Property | Practical check during refinement |
|---|---|---|
| **I** | **Independent** | Can this story be built and released without waiting on another unstarted story? |
| **N** | **Negotiable** | Does it describe the outcome without prematurely locking down UI or code details? |
| **V** | **Valuable** | Does it deliver clear benefit to an end user or purchaser? |
| **E** | **Estimable** | Does the team understand scope well enough to size the effort? |
| **S** | **Small** | Is it compact enough to complete inside a single iteration? |
| **T** | **Testable** | Can stakeholders explain clearly how to verify pass versus fail? |

Notice the warning signal built into **Testable**: if stakeholders cannot describe how to test a story, the story is usually **unclear**, **lacks real user value**, or indicates the stakeholder needs testing guidance to frame concrete checks.

:::predict A Product Backlog item reads: "Upgrade database caching layer for better scalability." Which INVEST properties are weakest?
It fails **Valuable** (no stated user or business benefit tied to a role) and **Testable** ("better scalability" has no measurable pass/fail threshold). It may also fail **Small** and **Estimable** unless narrowed to a specific latency or throughput target.
:::

## Acceptance criteria formats (FL-4.5.2)

**Acceptance criteria** define the exact conditions an implementation of a user story must satisfy to be accepted by stakeholders. In testing terms, they represent the **test conditions** derived from the story's **Conversation** phase.

Acceptance criteria serve five concrete purposes:

1. **Define scope**: Clarify what sits inside the story and what belongs in a later ticket.
2. **Build stakeholder consensus**: Align business, developers, and testers on one unambiguous target.
3. **Cover positive and negative scenarios**: Capture expected happy paths alongside error handling and rejection rules.
4. **Drive acceptance testing**: Provide the direct basis for user-story acceptance tests and ATDD.
5. **Enable accurate planning and estimation**: Reveal hidden complexity before sprint commitment.

### Scenario-oriented versus rule-oriented formats

Teams typically document acceptance criteria in one of two standard styles (though any clear, unambiguous custom format is acceptable):

| Format | Structure | Best fit | Example (self-service order cancellation) |
|---|---|---|---|
| **Scenario-oriented** *(e.g., Given/When/Then from BDD)* | `Given` [precondition/context], `When` [action/event], `Then` [expected outcome] | User workflows, state-dependent behavior, executable BDD automation | **Given** an order is in status `Paid` and not shipped, **When** the customer clicks `Cancel order`, **Then** status becomes `Cancelled` and a full refund is queued |
| **Rule-oriented** *(bullet list or input-output table)* | Bulleted verification rules or compact condition/output matrix | Validation rules, business formulas, parameter tables, multi-field rules | Only orders in `Draft` or `Paid` status may be canceled; `Shipped` or `Delivered` orders return a message directing the user to Returns |

Teams often mix both formats on a single story: a concise rule-oriented bullet list for policy boundaries plus two or three Given/When/Then scenarios for key end-to-end flows.

## Acceptance Test-Driven Development (ATDD) (FL-4.5.3)

**ATDD** is a **test-first** collaboration practice in which team members from different perspectives (customers/business, developers, and testers) create acceptance test cases **before implementing the user story**.

### The ATDD workflow step by step

1. **Specification workshop**: Business, developers, and testers analyze the user story and write or refine its acceptance criteria together. Missing rules, contradictions, and vague wording are resolved immediately during this conversation.
2. **Create test cases (examples)**: The whole team (or the tester individually) turns the acceptance criteria into concrete **test cases**, often called **examples** because in ATDD the example and the test are the same artifact. Classic techniques (EP, BVA, decision tables, state transitions, and error guessing) help select sharp values without bloat.
3. **Order test cases strategically**:
   - Start with **positive** test cases confirming normal happy-path behavior without errors.
   - Add **negative** test cases verifying rejections, invalid states, permissions, and boundary failures.
   - Add **non-functional** quality checks where relevant (for example, response time limits, accessibility, or usability rules).
4. **Keep scope tight and non-redundant**: Express tests in natural language understandable to all stakeholders (preconditions, inputs, postconditions). Every characteristic of the user story must be covered, **no test should go beyond the story's scope**, and **no two tests should verify the exact same characteristic redundantly**.
5. **Implement and automate**: When captured in a test automation framework format (such as Gherkin/Cucumber or tabular specs), developers write the production code and automation glue together. The acceptance tests become **executable requirements** maintaining living traceability between business rules and working software.

### Worked ATDD example: e-commerce coupon redemption

**User story**: *"As a logged-in shopper, I want to apply a percentage promo code at checkout, so that I receive an eligible discount on my order subtotal."*

**Rule-oriented acceptance criteria**:
- Valid active codes reduce item subtotal (excluding shipping) for carts of at least `$50.00`.
- Expired codes or carts below `$50.00` are rejected with a clear reason and leave totals unchanged.
- Only one promo code applies per order.
- Validation responds within 500 ms at normal load.

**Derived ATDD test cases (ordered positive -> negative -> non-functional)**:

| ID | Type | Technique applied | Given (precondition) | When (input/action) | Then (postcondition/expected) |
|---|---|---|---|---|---|
| **AT-1** | Positive | EP (valid) | Logged-in user, subtotal `$100.00`, active 10% code `SAVE10` | Applies `SAVE10` | Discount `$10.00` shown; subtotal becomes `$90.00`; shipping unchanged |
| **AT-2** | Positive (edge) | 2-value BVA | Logged-in user, subtotal exactly `$50.00`, active `SAVE10` | Applies `SAVE10` | Discount `$5.00` shown; subtotal becomes `$45.00` |
| **AT-3** | Negative | 2-value BVA | Logged-in user, subtotal `$49.99`, active `SAVE10` | Applies `SAVE10` | Rejected with minimum-spend message; total stays `$49.99` |
| **AT-4** | Negative | EP (invalid) | Logged-in user, subtotal `$100.00`, expired code `OLD20` | Applies `OLD20` | Rejected with expired-code message; discount remains `$0.00` |
| **AT-5** | Negative | Rule / error guessing | Logged-in user, `$100.00` cart with `SAVE10` already applied | Attempts to apply second code `BONUS5` | Rejected or prompts replacement rule; never stacks both discounts |
| **AT-6** | Non-functional | Performance check | Logged-in user, `$100.00` cart, active `SAVE10` | Submits promo code | Discount response renders within `500 ms` |

Notice how cleanly this example satisfies every ATDD rule: stakeholders can read every row effortlessly, black-box precision (`$50.00` vs `$49.99`) prevents off-by-one bugs before coding, no test duplicates another rule, and nothing drifts outside the coupon story (for instance, gift card refunds are left out for a separate story).

:::warning Avoid turning ATDD workshops into bloated UI click scripts
Write acceptance tests around **business behavior** (preconditions, inputs, expected postconditions), not brittle CSS selectors or pixel coordinates. Coupling executable requirements to low-level UI layouts causes massive maintenance churn every time a button shifts.
:::

:::exam-lens CTFL v4.0 exam traps for Chapter 4.5
- **Defect avoidance vs defect detection**: Collaboration-based approaches focus on **avoiding defects** through shared understanding, unlike purely detection-oriented techniques.
- **3Cs**: **Card**, **Conversation**, **Confirmation**. Acceptance criteria are the **Confirmation**.
- **INVEST**: **Independent, Negotiable, Valuable, Estimable, Small, Testable**.
- **Acceptance criteria formats**: **Scenario-oriented** (`Given/When/Then`) vs **Rule-oriented** (bullet points or tabulated input-output mapping).
- **ATDD ordering and hygiene**: Specification workshop first -> **positive**, then **negative**, then **non-functional** tests. No duplicates, no scope beyond the user story.
:::
