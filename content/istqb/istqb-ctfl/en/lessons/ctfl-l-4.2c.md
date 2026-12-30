---
id: ctfl-l-4.2c
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: en
title: "State transition testing: diagrams, state tables, and coverage criteria"
summary: "Model system lifecycles with states, events, guards, and actions, translate state diagrams into state tables that expose invalid transitions, and compare all states, valid transitions (0-switch), all transitions, and multi-switch coverage."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief A duplicate refund triggered by an illegal state transition
An online store models orders as moving from `Draft` to `Paid`, `Shipped`, and `Delivered`, with a `Cancel` action available before shipment. During a mobile timeout, a customer taps **Cancel** twice after a warehouse worker marks the parcel `Shipped`. Because the API never blocked `Cancel` from the `Shipped` state, the system issues a full refund while the package is already on the delivery truck. State transition testing maps both valid paths and forbidden jumps so lifecycle bugs surface before release.
:::

## Building blocks of state transition models (FL-4.2.4)

Many software components behave differently depending on **history** rather than just current input. An identical `cancel()` call succeeds on a `Paid` order and must fail on a `Delivered` order. **State transition testing** models these history-dependent behaviors using four core concepts:

- **State**: A condition or mode in which the system rests while waiting for events (e.g., `Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`).
- **Event**: An external or internal trigger that may initiate a transition (e.g., `pay`, `ship`, `deliver`, `cancel`).
- **Guard condition**: A Boolean condition in square brackets (`[guard]`) that must evaluate to true for the transition to fire (e.g., `[payment approved]`, `[stock reserved]`).
- **Action**: An operation performed as the transition occurs, written after a slash (`/action`), such as `/charge card` or `/send receipt`.

The standard transition label syntax joins these elements as:

```text
event [guard condition] / action
```

Guard conditions and actions are optional; omit them when they do not exist or add no value to the test objective. Transitions are modeled as **instantaneous** changes from a source state to a target state.

### Interactive order lifecycle walkthrough

Step through the valid transitions of an e-commerce order lifecycle below:

```oca-walkthrough
{
  "id": "ctfl-l-4-2c-state-flow",
  "mode": "flow",
  "platform": "Order Lifecycle State Machine",
  "title": "Valid states and transitions for an e-commerce order",
  "caption": "Trace how events, guards, and actions drive an order from Draft to Delivered or Cancelled.",
  "trademark": "ISTQB is a registered trademark of the International Software Testing Qualifications Board. OpenCert Academy is independent and not affiliated with or endorsed by ISTQB.",
  "nodes": [
    {"id": "draft", "label": "Draft", "sub": "Cart created"},
    {"id": "paid", "label": "Paid", "sub": "Funds authorized"},
    {"id": "shipped", "label": "Shipped", "sub": "Carrier handoff"},
    {"id": "delivered", "label": "Delivered", "sub": "Receipt confirmed"},
    {"id": "cancelled", "label": "Cancelled", "sub": "Order closed"}
  ],
  "steps": [
    {"label": "Draft -> Paid", "note": "Event: submit_payment [card approved] / capture_funds. Moves the order from Draft to Paid and locks line-item prices.", "activeNodes": ["draft", "paid"]},
    {"label": "Paid -> Shipped", "note": "Event: dispatch [inventory picked] / notify_carrier. Once shipped, standard customer cancellation is no longer permitted.", "activeNodes": ["paid", "shipped"]},
    {"label": "Shipped -> Delivered", "note": "Event: confirm_delivery / close_invoice. Completes the forward fulfillment lifecycle.", "activeNodes": ["shipped", "delivered"]},
    {"label": "Draft -> Cancelled", "note": "Event: cancel / release_cart. Abandoned or withdrawn unpaid drafts terminate cleanly with no refund required.", "activeNodes": ["draft", "cancelled"]},
    {"label": "Paid -> Cancelled", "note": "Event: cancel [before pickup] / issue_refund. Reverses payment and restocks inventory when triggered before dispatch.", "activeNodes": ["paid", "cancelled"]}
  ]
}
```

## State diagrams versus state tables

A **state diagram** gives stakeholders a fast visual overview of valid paths. Its blind spot is what it does *not* draw: forbidden transitions are easy to overlook because they do not appear as arrows.

A **state table** is the equivalent tabular representation. Its **rows** represent current states, its **columns** represent events (including guard variants when relevant), and its **cells** show the resulting target state and actions. Crucially, **empty cells explicitly reveal invalid transitions** that should be rejected or ignored gracefully.

| Current state \ Event | `submit_payment` | `dispatch` | `confirm_delivery` | `cancel` |
|---|---|---|---|---|
| **Draft** | Paid / `capture_funds` | *(invalid)* | *(invalid)* | Cancelled / `release_cart` |
| **Paid** | *(invalid)* | Shipped / `notify_carrier` | *(invalid)* | Cancelled / `issue_refund` |
| **Shipped** | *(invalid)* | *(invalid)* | Delivered / `close_invoice` | *(invalid)* |
| **Delivered** | *(invalid)* | *(invalid)* | *(invalid)* | *(invalid)* |
| **Cancelled** | *(invalid)* | *(invalid)* | *(invalid)* | *(invalid)* |

Look at how quickly the state table exposes the problem count:

- **Total states**: `5` (`Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`).
- **Valid transitions**: `5` populated cells (`Draft->Paid`, `Draft->Cancelled`, `Paid->Shipped`, `Paid->Cancelled`, `Shipped->Delivered`).
- **Invalid transitions**: `15` empty cells (`5 * 4 = 20` total cells minus `5` valid cells).

A test case built from a state model is normally written as a **sequence of events** starting from an initial state and checking resulting states and actions at each step. One test case routinely exercises multiple transitions in sequence (for example, `Draft -> Paid -> Shipped -> Delivered` covers 3 valid transitions in one end-to-end flow).

:::warning Test only one invalid transition per test case
When checking invalid transitions, place **only one** invalid event attempt in each test case. If you chain two invalid attempts together and the first one crashes or leaves the order in a corrupted state, you may never know whether the second invalid check works. Isolating invalid transitions prevents **defect masking**, where one defect hides another.
:::

## Coverage criteria compared

CTFL v4.0 focuses on three formal coverage criteria ordered from weakest to strongest:

| Coverage criterion | Coverage items | Formula | Strength & typical use |
|---|---|---|---|
| **All states coverage** | Every distinct state | `(States visited / Total states) * 100` | **Weakest**: can visit all states while skipping valid arrows |
| **Valid transitions coverage** *(0-switch)* | Every single valid transition | `(Valid transitions exercised / Total valid transitions) * 100` | **Most widely used**: guarantees 100% all states coverage |
| **All transitions coverage** | Every cell in the state table (valid + invalid) | `((Valid + attempted invalid transitions) / Total table cells) * 100` | **Strongest of the three**: guarantees both all states and valid transitions; baseline for mission/safety-critical software |

### Worked coverage calculation on the order table

Suppose a team executes **two** test cases starting in `Draft`:

- **TC1**: `submit_payment` -> `dispatch` -> `confirm_delivery` (visits `Draft`, `Paid`, `Shipped`, `Delivered`; covers 3 valid transitions).
- **TC2**: `cancel` (visits `Draft`, `Cancelled`; covers 1 valid transition: `Draft->Cancelled`).

Now measure each criterion:

1. **All states coverage**: Visits `{Draft, Paid, Shipped, Delivered, Cancelled}` = `5 / 5 * 100 = 100%`.
2. **Valid transitions (0-switch) coverage**: Covers `4` of `5` valid transitions (missed `Paid->Cancelled`!). Coverage = `4 / 5 * 100 = 80%`.
3. **All transitions coverage**: Covers `4` valid + `0` invalid = `4 / 20 * 100 = 20%`.

To raise **valid transitions coverage to 100%**, add **TC3**: `submit_payment` -> `cancel` (`Draft->Paid->Cancelled`), exercising the missing `Paid->Cancelled` transition. Adding TC3 reaches `5 / 5 = 100%` valid transitions and `5 / 20 = 25%` all transitions. Reaching **100% all transitions** requires additionally attempting each of the 15 empty cells (typically one isolated negative test case per invalid cell, confirming an error message and verifying the order stays in its prior state).

:::predict Why is 0-switch (valid transitions) coverage strictly stronger than all states coverage?
Every valid transition enters or exits states. To achieve 100% valid transitions coverage on a connected model, your tests must traverse every single arrow, which inevitably visits every state at least once. The reverse is false, as shown by TC1 + TC2 above: all 5 states were visited while the crucial `Paid->Cancelled` refund path remained untested.
:::

### Beyond 0-switch: brief note on 1-switch sequences

In broader testing literature (and beyond the three core criteria examined in CTFL v4.0), **0-switch** refers to testing single valid transitions (`A -> B`), whereas **1-switch** tests valid **pairs of consecutive transitions** (`A -> B -> C`). Testing 1-switch sequences catches subtle state-residue defects, such as an order moving `Draft -> Paid -> Cancelled` failing to clear a coupon flag when a fresh checkout begins. On the CTFL v4.0 exam, know that **valid transitions coverage equals 0-switch coverage** and focus your math on the three syllabus criteria: all states, valid transitions, and all transitions.

## Practical tip: watch for guard-dependent duplicate arrows

When two transitions share the same source state and event name but carry **mutually exclusive guards** (for example, `submit_payment [card valid]` -> `Paid` and `submit_payment [card declined]` -> `PaymentFailed`), treat them as **two separate valid transitions** in both your diagram and your state table. Split the column header or list each guard condition explicitly so neither branch vanishes during coverage counting.

:::exam-lens CTFL v4.0 exam checks for FL-4.2.4
- Memorize the standard syntax: **`event [guard] / action`**.
- **State diagrams** hide invalid transitions visually; **state tables** expose them explicitly as empty cells.
- **Avoid defect masking** by testing **one invalid transition per test case** (not chained invalid jumps).
- Remember the hierarchy: **100% all transitions** implies **100% valid transitions (0-switch)**, which implies **100% all states**.
- Always check whether a question asks for minimum **number of test cases** (event sequences starting from initial state) versus **total coverage items** (states or transitions).
:::
