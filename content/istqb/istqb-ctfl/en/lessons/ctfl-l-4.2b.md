---
id: ctfl-l-4.2b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: en
title: "Decision table testing: full, collapsed, limited-entry, and extended-entry tables"
summary: "Model complex multi-condition business rules using limited-entry and extended-entry decision tables, remove infeasible rules, minimize redundant columns, compute coverage over feasible rules, and practice with an interactive checkout policy evaluator."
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
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - validation
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief A silent promotion collision during holiday checkout
An e-commerce team defines three separate promotion tickets: loyalty members receive 10% off, orders of `$100` or more qualify for free shipping, and flash-sale items cannot combine with member discounts. Nobody maps all three rules together in one place. On launch weekend, a loyalty member buys `$120` of flash-sale electronics and receives both the prohibited discount and free express shipping, eroding margins until finance halts promotions. Decision tables turn tangled prose rules into one unambiguous matrix exposing every missing or conflicting combination.
:::

## When to use decision table testing (FL-4.2.3)

Equivalence partitioning and boundary value analysis shine on individual fields and ranges. Business software, however, routinely combines **multiple interacting conditions** to decide which actions occur. **Decision table testing** is a black-box technique built specifically for requirements where outcomes depend on combinations of conditions.

Each decision table organizes logic into rows and columns:

- **Top rows (conditions)**: Inputs, flags, or business predicates evaluated before acting.
- **Bottom rows (actions)**: Resulting outputs, calculations, permissions, or state updates.
- **Columns (decision rules)**: Each column defines one unique combination of condition values paired with the exact actions that must fire.

Decision tables also serve as a powerful **static testing check** while analyzing requirements: empty action cells expose omissions, duplicate rules with differing outputs expose contradictions, and infeasible columns expose sloppy phrasing.

### Standard CTFL v4.0 table notation

| Section | Symbol | Meaning |
|---|---|---|
| **Condition** | `T` | Condition is true (satisfied) |
| **Condition** | `F` | Condition is false (not satisfied) |
| **Condition** | `-` | **Irrelevant** ("don't care"): value does not affect the action outcome |
| **Condition** | `N/A` | **Infeasible**: condition cannot logically hold or apply in this rule |
| **Action** | `X` | Action should occur |
| **Action** | *(blank)* | Action should **not** occur |

Teams may adopt custom symbols (such as `Y`/`N` or `Yes`/`No`) provided the legend stays unambiguous.

## Limited-entry versus extended-entry decision tables

Decision tables come in two structural styles depending on whether rows hold strictly Boolean flags or multi-valued categories:

| Feature | Limited-entry decision table | Extended-entry decision table |
|---|---|---|
| **Condition values** | Strictly Boolean (`T`, `F`, plus `-` or `N/A`) | Multiple values (ranges, partitions, discrete codes such as `Gold`, `Silver`, `Guest`) |
| **Action values** | Strictly Boolean (`X` or blank) | Multiple values (e.g., discount percentage `0%`, `10%`, `20%`, or shipping tier `Standard`, `Express`) |
| **Number of full-table rules** | `2^n` for `n` Boolean conditions | Product of value counts (`k1 * k2 * ... * kn`) |
| **Best fit** | Binary policy flags, eligibility gates, access checks | Tiered pricing, tax brackets, shipping matrices |

For example, an **extended-entry** shipping table might encode a single row `Order total` with values `< $50`, `$50 to $99`, `>= $100` rather than three separate Boolean rows. Extended-entry tables stay compact when inputs represent clean equivalence partitions.

## Worked example: full versus collapsed decision table

Consider an e-commerce checkout rule with **three Boolean conditions** (`n = 3`), producing `2^3 = 8` columns in a **full (unminimized) decision table**:

- **C1**: Customer is a **loyalty member**?
- **C2**: Order contains **hazardous or oversized item**?
- **C3**: Order subtotal is **`>= $100`**?

Business rules:
1. Hazardous or oversized items **never** receive free shipping or express discounts (shipping fee applies; loyalty 10% discount still applies to eligible members).
2. Non-hazardous orders **>= $100** receive **free shipping**.
3. Loyalty members receive a **10% discount** regardless of subtotal.

### Full limited-entry decision table (8 rules)

| Condition / Action | R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 |
|---|---|---|---|---|---|---|---|---|
| **C1: Loyalty member?** | T | T | T | T | F | F | F | F |
| **C2: Hazardous/oversized?** | T | T | F | F | T | T | F | F |
| **C3: Subtotal >= $100?** | T | F | T | F | T | F | T | F |
| **A1: Apply 10% discount** | X | X | X | X | | | | |
| **A2: Grant free shipping** | | | X | | | | X | |
| **A3: Charge standard shipping** | X | X | | X | X | X | | X |

Look closely at pairs of columns whose outcomes match identically:

- **R1 and R2** both apply `A1` and `A3` regardless of C3 (`T` or `F`). They merge into one rule with `C3 = -`.
- **R5 and R6** both apply only `A3` regardless of C3 (`T` or `F`). They merge into one rule with `C3 = -`.

### Collapsed (minimized) decision table (6 rules)

| Condition / Action | R1+2 | R3 | R4 | R5+6 | R7 | R8 |
|---|---|---|---|---|---|---|
| **C1: Loyalty member?** | T | T | T | F | F | F |
| **C2: Hazardous/oversized?** | T | F | F | T | F | F |
| **C3: Subtotal >= $100?** | `-` | T | F | `-` | T | F |
| **A1: Apply 10% discount** | X | X | X | | | |
| **A2: Grant free shipping** | | X | | | X | |
| **A3: Charge standard shipping** | X | | X | X | | X |

Merging columns where a condition does not affect the outcome reduces test cases from **8 to 6** without losing logical completeness. (Formal algebraic minimization algorithms are outside the CTFL v4.0 syllabus scope, so on the exam you merge obvious pairs visually.)

### Handling infeasible combinations

Now suppose we add a domain rule to a **different** checkout feature: *"A guest account cannot hold a loyalty member tier."* If C1 is `Logged-in user?` and C2 is `Active loyalty tier?`, the combination `(C1 = F, C2 = T)` is **logically impossible** (an **infeasible** rule).

- Mark the infeasible condition cell with `N/A` or **delete the entire column** when building the executable test suite.
- Infeasible columns **must be excluded** from the coverage denominator because no valid test input can ever exercise them.

:::predict A policy table starts with 4 Boolean conditions (`2^4 = 16` full columns). Analysis reveals that 4 columns are logically infeasible (impossible combinations). What is the coverage score if your test suite exercises 9 distinct feasible columns?
Coverage counts **only feasible columns** in the denominator: `16-4 = 12` feasible columns. Therefore coverage is `9 / 12 * 100 = 75%` (not `9 / 16 = 56.25%`).
:::

## Coverage calculation and exponential growth

In decision table testing, the **coverage items** are the columns containing **feasible** combinations of conditions:

```text
Decision Table Coverage (%) = (Exercised feasible columns / Total feasible columns) * 100
```

Achieving **100% coverage** means executing at least one test case for every feasible column (whether in the full feasible table or in its properly collapsed form).

One practical limitation requires attention: the full table grows **exponentially** with the number of Boolean conditions (`2^n`).

| Boolean conditions (`n`) | Full-table columns (`2^n`) | Practical mitigation |
|---|---|---|
| 3 | 8 | Test all feasible columns directly |
| 4 | 16 | Remove infeasible rules; collapse irrelevant conditions |
| 6 | 64 | Minimize aggressively and prioritize high-risk rules |
| 10 | 1,024 | Split independent sub-tables or apply risk-based selection |

Splitting a giant table into smaller cohesive tables (for example, pricing rules separate from shipping rules) keeps test maintenance realistic while preserving strong coverage.

## Interactive lab: evaluate checkout discount and shipping policy rules

Use the policy evaluator below to simulate how interacting business rules produce **ALLOW** or **DENY** decisions (using **deny-overrides** evaluation, where any enabled explicit `DENY` rule overrides an `ALLOW` rule and unmatched requests default to implicit `DENY`). Toggle the checkboxes so every checkout request matches its expected decision.

```oca-lab
{
  "id": "ctfl-l-4-2b-decision-policy",
  "type": "policy",
  "title": "Checkout discount and shipping decision-rule evaluator",
  "prompt": "Configure the rules so loyalty members receive discounts and free shipping on standard orders, large guest orders get free shipping, and hazardous items plus guest loyalty discounts stay blocked.",
  "trademark": "ISTQB is a registered trademark of the International Software Testing Qualifications Board. OpenCert Academy is independent and not affiliated with or endorsed by ISTQB.",
  "rules": [
    {
      "id": "r1-member-discount",
      "effect": "ALLOW",
      "subject": "loyalty_member",
      "action": "apply:Discount10",
      "resource": "Cart*",
      "enabled": true
    },
    {
      "id": "r2-member-free-ship",
      "effect": "ALLOW",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "enabled": false
    },
    {
      "id": "r3-guest-large-free-ship",
      "effect": "ALLOW",
      "subject": "guest_over100",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "enabled": false
    },
    {
      "id": "r4-block-hazardous-free",
      "effect": "DENY",
      "subject": "*",
      "action": "ship:FreeStandard",
      "resource": "CartHazardous",
      "enabled": false
    },
    {
      "id": "r5-legacy-guest-discount",
      "effect": "ALLOW",
      "subject": "guest_over100",
      "action": "apply:Discount10",
      "resource": "Cart*",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Loyalty member buys standard cart (10% discount)",
      "subject": "loyalty_member",
      "action": "apply:Discount10",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "Active loyalty rule r1 grants the 10% member discount."
    },
    {
      "label": "Loyalty member ships standard cart >= $100 (free shipping)",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "Enable r2 so eligible loyalty orders receive free standard shipping."
    },
    {
      "label": "Guest buys standard cart >= $100 (free shipping)",
      "subject": "guest_over100",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "Enable r3 to grant free standard shipping for qualifying guest carts."
    },
    {
      "label": "Loyalty member requests free shipping on hazardous cart",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartHazardous",
      "expect": "DENY",
      "explain": "Enable r4 so the explicit DENY rule overrides shipping perks for hazardous items."
    },
    {
      "label": "Guest requests 10% loyalty discount on standard cart",
      "subject": "guest_over100",
      "action": "apply:Discount10",
      "resource": "CartStandard",
      "expect": "DENY",
      "explain": "Disable the legacy misconfigured rule r5 so guests cannot claim member discounts."
    }
  ]
}
```

Notice how an explicit `DENY` rule for hazardous carts cleanly blocks free shipping even when an `ALLOW` rule matches the customer tier. That mirrors how real policy engines encode exception rows in collapsed decision tables.

:::warning Do not collapse rules that differ in side effects
Before merging two columns, verify that **every single action row** matches across both columns, including logging, audit notifications, or error messages. Merging columns that share a primary return value while differing on an email alert silently hides a defect.
:::

:::exam-lens Decision table traps on CTFL v4.0 FL-4.2.3
- Full-table size for `n` Boolean conditions is **`2^n`**. Double-check arithmetic before subtracting infeasible columns.
- **Exclude infeasible rules** from the coverage denominator, and verify whether a collapsed rule `-` represents two merged columns when checking which test cases map to which rules.
- Distinguish **limited-entry** (`T`/`F`, `X`/blank) from **extended-entry** (multi-value partitions, ranges, or named outcomes).
- Remember decision tables excel at **finding gaps and contradictions in requirements**, making them useful during static reviews as well as dynamic test design.
:::
