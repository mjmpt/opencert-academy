---
id: ctfl-l-4.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: en
title: "Equivalence partitioning and boundary value analysis (2-value and 3-value)"
summary: "Partition inputs and outputs into disjoint equivalence classes, calculate EP and Each Choice coverage, and derive 2-value and 3-value boundary value analysis tests with worked coverage calculations."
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
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest unit testing framework (Python Docs)"
    checked: '2026-12-30'
    expect:
      - test case
      - test suite
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief An off-by-one coupon bug on an order minimum
A retail checkout service grants a 10% loyalty discount for integer order totals from `$10` through `$50` inclusive. Orders below `$10` receive no discount, and orders above `$50` qualify for a different tier. A developer accidentally writes `if total < 50:` instead of `if total <= 50:`. A quick smoke test with `$25` passes, yet every customer ordering exactly `$50` receives the wrong tier. Equivalence partitioning groups ranges systematically, and boundary value analysis aims squarely at the edges where off-by-one bugs hide.
:::

## Equivalence partitioning fundamentals (FL-4.2.1)

**Equivalence partitioning (EP)** divides data into subsets called **equivalence partitions** based on the expectation that the test object treats every member of a partition in the same way. If testing one representative value exposes a defect, any other value from the same partition should expose that same defect. Testing one value per partition therefore provides broad coverage with minimal duplication.

Partitions can describe almost any data element: user inputs, outputs, configuration parameters, internal states, time-related intervals, or API fields. They may be:

- **Continuous or discrete** (temperature ranges versus integer quantities)
- **Ordered or unordered** (numeric ages versus payment method codes such as `CARD`, `BANK`, `CASH`)
- **Finite or infinite** (valid HTTP status codes versus all integers above `100`)

Two mathematical rules govern valid partitioning: partitions must be **non-empty** and must **never overlap**. Every value in the domain belongs to exactly one partition.

### Valid versus invalid partitions

- **Valid partitions** hold values the specification expects the software to accept and process normally.
- **Invalid partitions** hold values that should be rejected, ignored, or handled by error paths (or values with no defined processing in the specification). Teams should agree explicitly on how they define valid versus invalid for each feature, because one organization might treat zero as invalid for a quantity field while another treats it as a valid cart-clearing action.

### Worked EP example: integer order quantity (1 to 100)

Suppose a warehouse API accepts an integer `quantity` between `1` and `100` inclusive. Orders of `1` to `10` pay standard shipping, orders of `11` to `100` receive bulk shipping, and values outside `1..100` are rejected.

| Partition ID | Range / values | Validity | Expected behavior | Sample representative value |
|---|---|---|---|---|
| **P1** | `< 1` (e.g., `0`, `-5`) | Invalid | Return `400 Bad Request` | `0` |
| **P2** | `1` to `10` | Valid | Accept with standard shipping | `5` |
| **P3** | `11` to `100` | Valid | Accept with bulk shipping | `42` |
| **P4** | `> 100` (e.g., `101`, `500`) | Invalid | Return `400 Bad Request` | `150` |

Note that you should keep **invalid partitions separate** rather than lumping `< 1` and `> 100` into one generic invalid class. Testing only `0` would never confirm that the upper rejection check exists at all.

### Measuring EP coverage and Each Choice coverage

In EP, each identified partition (both valid and invalid) is a **coverage item**:

```text
EP Coverage (%) = (Number of exercised partitions / Total number of identified partitions) * 100
```

If a test suite exercises `5` and `42` from the table above (covering P2 and P3, skipping P1 and P4), EP coverage is `2 / 4 * 100 = 50%`. Achieving **100% EP coverage** requires exercising every valid and every invalid partition at least once.

When a feature has **multiple independent parameters** (for example, `quantity` with 4 partitions and `region` with 3 partitions), the simplest combined criterion is **Each Choice coverage**. Each Choice coverage requires that every partition from every parameter set appears in at least one test case. Using the example above, **4 test cases** suffice to achieve 100% Each Choice coverage (repeating one region value on the fourth case) rather than all `4 * 3 = 12` pairs. Each Choice does **not** verify parameter combinations; use decision tables or pairwise approaches when interactions carry risk.

:::predict A ticket booking form accepts passenger count from 1 to 6 inclusive (integers) and seat class `Economy`, `Business`, or `First`. How many **minimum** test cases achieve 100% Each Choice coverage covering valid and invalid passenger counts?
Passenger count has **3 partitions**: invalid low (`< 1`), valid (`1..6`), and invalid high (`> 6`). Seat class has **3 valid partitions** (plus 1 invalid partition if invalid codes are possible). Ignoring an invalid seat class, **3 test cases** cover all 3 passenger partitions and all 3 seat classes in parallel, for example: `(0, Economy)`, `(3, Business)`, and `(8, First)`. Note that in practice, avoid combining two invalid inputs in a single test case if the first check masks the second.
:::

## Boundary value analysis (FL-4.2.2)

**Boundary value analysis (BVA)** concentrates test data at the edges of equivalence partitions because developers frequently misplace relational operators (`<` instead of `<=`, `>` instead of `>=`), make off-by-one indexing mistakes, or omit boundary checks altogether.

BVA applies **only to ordered partitions** (where elements have a meaningful sequence such that if two values belong to a partition, every value between them also belongs to that partition). You can run BVA on numeric totals, ages, string lengths, and calendar dates, but **not** on unordered sets such as country codes or colors.

### 2-value BVA versus 3-value BVA

CTFL v4.0 defines two variants of BVA that differ in which coverage items belong to each boundary:

| Aspect | 2-value BVA | 3-value BVA |
|---|---|---|
| **Coverage items per boundary** | **2 items**: the boundary value itself and its **closest neighbor** in the adjacent partition | **3 items**: the boundary value plus **both** immediate neighbors (one inside, one outside) |
| **Non-boundary items included?** | No (every item sits right on a partition edge) | Yes (includes one interior neighbor next to each boundary) |
| **Rigor** | Standard; smaller test count | Higher; catches relational mutations that 2-value BVA misses |
| **Coverage formula** | `(Exercised 2-value items / Total 2-value items) * 100` | `(Exercised 3-value items / Total 3-value items) * 100` |

### Worked calculation: integer range `[10, 50]`

Consider an integer promo-code threshold where values `< 10` are invalid/ineligible, `10` through `50` inclusive are eligible, and `> 50` fall outside the promo tier. The minimum boundary of the valid partition is `10` and the maximum boundary is `50`.

Let us enumerate every coverage item carefully:

| Boundary point | 2-value BVA coverage items | 3-value BVA coverage items |
|---|---|---|
| Lower edge (`10`, adjacent invalid `9`) | `9`, `10` | `9`, `10`, `11` |
| Upper edge (`50`, adjacent invalid `51`) | `50`, `51` | `49`, `50`, `51` |
| **Unique total coverage items** | **4 items**: `{9, 10, 50, 51}` | **6 items**: `{9, 10, 11, 49, 50, 51}` |

Now compute sample coverage scores:

- Suppose a test suite runs `{10, 25, 50}`.
  - Under **2-value BVA**: exercised items are `{10, 50}` (`25` is not a boundary item). Coverage = `2 / 4 * 100 = 50%`.
  - Under **3-value BVA**: exercised items are `{10, 50}` (`25` is neither boundary nor neighbor). Coverage = `2 / 6 * 100 = 33.3%`.
- Suppose a test suite runs `{9, 10, 50, 51}`.
  - Under **2-value BVA**: `4 / 4 * 100 = 100%`.
  - Under **3-value BVA**: `4 / 6 * 100 = 66.7%` (missing `11` and `49`).

### Why 3-value BVA catches bugs that 2-value BVA misses

Suppose the specification states: *"Grant the coupon when `amount <= 10`."*

Now suppose a developer accidentally codes: `if amount == 10:` instead of `if amount <= 10:`.

- **2-value BVA** picks `10` (boundary of `<= 10`) and `11` (closest neighbor in `> 10`).
  - Input `10`: expected grant, actual grant (PASS).
  - Input `11`: expected reject, actual reject (PASS).
  - The defect **escapes** completely.
- **3-value BVA** picks `9`, `10`, and `11`.
  - Input `9`: expected grant, actual **reject** (FAIL: defect caught immediately).

Remember this exact scenario: whenever the wrong operator changes a range test into an equality test (or shifts by two), 2-value BVA can pass blindly while 3-value BVA catches the interior neighbor.

:::warning Watch data precision when computing neighbors
The "closest neighbor" depends on the **increment of the data type**. For integer dollars, the neighbor below `10` is `9`. For currency rounded to two decimal places, the closest neighbor below `10.00` is `9.99`, not `9.00`. Always check the specification's data type and precision before selecting boundary values.
:::

## Interactive Python lab: generate 2-value and 3-value BVA sets

Fix `bva_2(low, high)` and `bva_3(low, high)` below so they return the exact 2-value and 3-value boundary coverage item lists for the closed integer partition `[10, 50]`. Click **Run & Check** to test your code in the browser.

```oca-lab
{
  "id": "ctfl-l-4-2-bva-lab",
  "type": "code",
  "lang": "python",
  "file": "bva_check.py",
  "title": "Generate 2-value and 3-value BVA coverage items",
  "prompt": "Fix bva_2 and bva_3 so they return the sorted 2-value items [9, 10, 50, 51] and 3-value items [9, 10, 11, 49, 50, 51] for the closed integer range [10, 50].",
  "trademark": "ISTQB is a registered trademark of the International Software Testing Qualifications Board. OpenCert Academy is independent and not affiliated with or endorsed by ISTQB.",
  "hint": "bva_2 returns [low-1, low, high, high+1]. bva_3 adds the interior neighbors low+1 and high-1.",
  "starter": "def bva_2(low, high):\n    # TODO: include low-1, low, high, and high+1\n    return [low, high]\n\ndef bva_3(low, high):\n    # TODO: include both neighbors of low and both neighbors of high\n    return [low-1, low, high, high+1]\n\nprint(bva_2(10, 50))\nprint(bva_3(10, 50))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Replace both TODO comments and return the complete boundary value lists."
    }
  ],
  "tests": [
    {
      "name": "Prints exact 2-value and 3-value BVA lists",
      "expectOutput": "[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]",
      "okMsg": "Both 2-value (4 items) and 3-value (6 items) BVA sets match [10, 50].",
      "failMsg": "Expected output:\n[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]"
    },
    {
      "name": "Computes interior neighbors dynamically",
      "mustMatch": "low\\s*\\+\\s*1",
      "failMsg": "Use low+1 and high-1 inside bva_3 instead of hardcoding numbers."
    },
    {
      "name": "No hardcoded output list",
      "mustNotMatch": "\\[9,\\s*10,\\s*11",
      "failMsg": "Derive the lists from low and high parameters rather than hardcoding literals."
    }
  ]
}
```

## Avoid double-counting shared boundaries

When two **valid** integer partitions touch directly (for example, `P1 = 1..10` and `P2 = 11..20`), their boundary values overlap in 3-value BVA:

- Boundary of `P1` max (`10`) generates `{9, 10, 11}` under 3-value BVA.
- Boundary of `P2` min (`11`) generates `{10, 11, 12}` under 3-value BVA.
- The **unique** coverage item set across the junction is `{9, 10, 11, 12}` (4 unique values, not 6).

Always deduplicate boundary values before computing the denominator of a BVA coverage percentage, because every value in the input space counts once as a distinct coverage item.

:::exam-lens Quick math checks for CTFL v4.0 FL-4.2.1 and FL-4.2.2
- Count **every** valid AND invalid partition for EP coverage questions, and check whether values listed in the prompt fall inside the same partition (duplicates count only once toward coverage).
- Verify **ordered versus unordered**: if a prompt offers colors, OS names, or payment methods, BVA does **not** apply.
- For **2-value BVA** vs **3-value BVA**, check whether the prompt explicitly asks for "2-value", "3-value", or describes an `if x == 10` defect that requires the interior neighbor (`9`).
- Always verify **precision** (`1` for integers, `0.01` for cents, `0.1` for tenths) before calculating adjacent values.
:::
