---
id: ctfl-l-4.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.3]
lang: en
title: "White-box testing: statement coverage, branch coverage, and practical value"
summary: "Explain statement testing and branch testing using control flow graphs, prove why 100% branch coverage guarantees 100% statement coverage (and not vice versa), weigh the strengths and blind spots of white-box testing, and practice achieving full branch coverage in Python."
origin: ai-draft
sources:
  - url: https://coverage.readthedocs.io/en/latest/branch.html
    title: "Branch coverage documentation (coverage.py)"
    checked: '2026-12-30'
    expect:
      - branch coverage
      - statement
      - exit
  - url: https://coverage.readthedocs.io/en/latest/
    title: "coverage.py overview documentation"
    checked: '2026-12-30'
    expect:
      - code coverage
      - branch coverage
      - coverage.py
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief A billing dashboard showing 100% green lines right before a tax outage
A SaaS engineering team requires 100% line coverage in CI before merging pull requests. A developer writes a helper that initializes `tax_rate = 0`, checks `if is_taxable:` to fetch the state rate (with no `else` branch), and divides by `net_amount`. One unit test passes `is_taxable = True` and `net_amount = 100`, turning every executable line green at 100% statement coverage. When a tax-exempt nonprofit submits an order, the untouched implicit `False` branch leaks an unhandled rounding defect straight into production.
:::

## Statement testing and statement coverage (FL-4.3.1)

White-box test techniques (also called structure-based techniques) analyze the **internal structure** of code rather than relying only on external specifications. In CTFL v4.0, two code-based techniques anchor foundation knowledge: **statement testing** and **branch testing**. (Safety-critical and specialized domains add stricter criteria such as MC/DC or neural-network coverage, which fall outside Foundation Level scope.)

In **statement testing**, the **coverage items** are **executable statements** inside the test object (declarations, comments, and blank lines are not executable statements). Coverage measures how many of those statements ran at least once during testing:

```text
Statement Coverage (%) = (Exercised executable statements / Total executable statements) * 100
```

When a suite reaches **100% statement coverage**, every executable statement has run at least once. If a line contains an unconditional syntax or logic bug that always throws when reached, running it exposes the defect.

### What 100% statement coverage still misses

Achieving 100% statement coverage is useful, yet it never guarantees defect-free code for two critical reasons:

1. **Data-dependent defects**: A line like `ratio = total / count` executes cleanly during a test with `count = 4`, giving 100% statement coverage while hiding a division-by-zero crash when `count = 0`.
2. **Untested decision outcomes**: Whenever an `if` statement lacks an `else` block, a single test making the condition `True` executes every single line in the function while **never testing what happens when the condition is `False`**.

:::predict Consider a three-line function: `fee = 5`, `if amount < 50: fee = fee + 10`, `return fee`. If one test calls the function with `amount = 20`, what is its statement coverage?
**100% statement coverage.** Every executable line runs when `amount = 20`. Yet the implicit `False` path (when `amount >= 50`) was never exercised at all, leaving half of the conditional decision logic completely untested.
:::

## Branch testing and branch coverage (FL-4.3.2)

To model decision outcomes rigorously, white-box testers map code as a **control flow graph (CFG)** where nodes represent basic blocks of statements and directed edges represent possible transfers of control.

A **branch** is a **transfer of control between two nodes** in the control flow graph. Branches come in two forms:

- **Unconditional branches**: Straight-line flow from one block to the next with no decision involved.
- **Conditional branches**: Transfers governed by a decision outcome, such as:
  - `True` and `False` outcomes of an `if ... then` or `if ... else` decision
  - Individual `case` arms (and default) of a `switch`/`match` block
  - Decisions to **enter/continue** a loop versus **exit** a loop

In **branch testing**, the **coverage items** are the **branches** in the control flow graph:

```text
Branch Coverage (%) = (Exercised branches / Total branches) * 100
```

When a suite reaches **100% branch coverage**, every unconditional and conditional transfer of control has executed at least once.

### Why 100% branch coverage implies 100% statement coverage

Exam questions frequently test the mathematical **subsumption relationship** between these two metrics:

> **100% branch coverage guarantees 100% statement coverage, but 100% statement coverage does NOT guarantee 100% branch coverage.**

The reason follows directly from control flow structure. Every reachable executable statement resides inside a node of the CFG reached via at least one branch. If your tests traverse **every branch**, they inevitably enter **every node** and therefore execute **every reachable statement**. The reverse fails whenever a conditional omits an `else` body (an empty branch contains zero extra statements to trigger, so statement coverage hits 100% while branch coverage stalls at 50%).

### Worked example comparing statement and branch coverage

Look at this small discount function with two independent `if` statements (no `else` blocks):

```python
def apply_discount(amount, is_member):
    discount = 0             # S1
    if amount >= 100:        # S2 (decision D1: True -> S3, False -> S4)
        discount = 10        # S3
    if is_member:            # S4 (decision D2: True -> S5, False -> S6)
        discount = discount + 5  # S5
    return discount          # S6
```

Count the conditional decision outcomes:
- Decision **D1** (`amount >= 100`): branch `D1_T` (to S3) and branch `D1_F` (skipping S3 directly to S4).
- Decision **D2** (`is_member`): branch `D2_T` (to S5) and branch `D2_F` (skipping S5 directly to S6).
- Total conditional branches: **4** (`D1_T`, `D1_F`, `D2_T`, `D2_F`).

| Test case inputs | Statements exercised (of 6) | Statement coverage | Branches exercised (of 4) | Branch coverage |
|---|---|---|---|---|
| `TC1: (120, True)` | S1, S2, S3, S4, S5, S6 | **100%** (6/6) | `D1_T`, `D2_T` | **50%** (2/4) |
| `TC2: (80, False)` | S1, S2, S4, S6 | 66.7% (4/6) | `D1_F`, `D2_F` | **50%** (2/4) |
| **TC1 + TC2 combined** | S1 through S6 | **100%** (6/6) | `D1_T`, `D1_F`, `D2_T`, `D2_F` | **100%** (4/4) |

Look how cleanly the matrix proves both rules:
- **1 test case** (`TC1`) suffices for **100% statement coverage**.
- **2 test cases** (`TC1` + `TC2`) are the **minimum** needed for **100% branch coverage**.
- Even with 100% branch coverage, specific **path combinations** (like `(120, False)` and `(80, True)`) are still unexercised. That is why branch testing cannot catch every bug requiring a specific multi-branch sequence.

### Statement versus branch coverage summary

| Dimension | Statement coverage | Branch coverage |
|---|---|---|
| **Coverage item** | Executable statements | Control flow transfers (conditional + unconditional) |
| **Implicit empty `else` tested?** | No | Yes |
| **Subsumes the other?** | No (weaker) | Yes (100% branch implies 100% statement) |
| **Catches data-dependent faults (e.g., `/ 0`)?** | Not guaranteed | Not guaranteed |
| **Guarantees all path combinations?** | No | No |
| **Common tooling** | `coverage.py`, JaCoCo, Istanbul/c8 | `coverage.py --branch`, JaCoCo, Istanbul/c8 |

## Interactive Python lab: reach 100% branch coverage

The script below tracks whether both conditional decisions (`amount >= 100` and `is_member`) take both their `True` and `False` branches. Currently `cases` contains only one test case, giving **2 of 4 branches (50%)**. Add one minimal test case so that all **4 branches (100%)** execute.

```oca-lab
{
  "id": "ctfl-l-4-3-branch-cov",
  "type": "code",
  "lang": "python",
  "file": "branch_cov.py",
  "title": "Achieve 100% branch coverage with minimal test inputs",
  "prompt": "Add one test case to the cases list so both amount >= 100 and is_member hit True and False branches, printing: 4 100",
  "trademark": "ISTQB is a registered trademark of the International Software Testing Qualifications Board. OpenCert Academy is independent and not affiliated with or endorsed by ISTQB.",
  "hint": "Keep [120, True] and add [80, False] to cases so both conditional decisions execute True and False outcomes.",
  "starter": "def hit_amount(amount):\n    if amount >= 100:\n        return 1\n    return 0\n\ndef hit_member(is_member):\n    if is_member:\n        return 1\n    return 0\n\na_true = 0\na_false = 0\nm_true = 0\nm_false = 0\n# TODO: add a second [amount, is_member] pair for the False outcomes\ncases = [[120, True]]\nfor c in cases:\n    if hit_amount(c[0]) == 1:\n        a_true = 1\n    else:\n        a_false = 1\n    if hit_member(c[1]) == 1:\n        m_true = 1\n    else:\n        m_false = 1\n\ncovered = a_true + a_false + m_true + m_false\nprint(covered, int(covered * 100 / 4))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Remove the TODO comment after adding your second test case to cases."
    }
  ],
  "tests": [
    {
      "name": "Reaches 4 of 4 branches (100%)",
      "expectOutput": "4 100",
      "okMsg": "All 4 conditional branches exercised (100% branch coverage).",
      "failMsg": "Expected output '4 100'. Add a test case where amount < 100 and is_member is False."
    },
    {
      "name": "Uses hit_member function",
      "mustMatch": "hit_member\\(c\\[1\\]\\)",
      "failMsg": "Call hit_member(c[1]) rather than hardcoding covered = 4."
    }
  ]
}
```

## The broader value and limits of white-box testing (FL-4.3.3)

White-box testing delivers three distinct engineering advantages that black-box testing alone cannot provide:

1. **Works even when specifications are weak or outdated**: Because white-box techniques inspect the actual implementation, testers can analyze branches, loops, and error handlers even when requirements documents lag behind code reality.
2. **Objective coverage measurement**: Running only black-box tests gives no visibility into how much source code actually ran. Coverage tools report concrete unexercised lines and branches, pointing testers straight toward blind spots so targeted tests increase confidence.
3. **Applicable statically during dry runs**: Teams do not even have to wait for executable builds. Reviewing pseudocode, design flowcharts, or code not yet ready to compile using mental dry runs applies white-box reasoning during static testing.

Yet white-box testing carries one major structural blind spot: **defects of omission**. If a requirement says *"apply a 5% surcharge for international orders"* and the developer forgets to write that `if` statement altogether, branch coverage tools report 100% green over the missing feature. That is why white-box and black-box techniques always belong together inside one test strategy.

:::warning Chasing 100% coverage without meaningful assertions creates theater
A test that executes every branch without checking return values, exceptions, or side effects achieves 100% branch coverage and 0% defect detection. Measure code coverage to spot **untested areas**, never as a substitute for strong assertions and risk-based black-box checks.
:::

:::exam-lens CTFL v4.0 high-yield checks for Chapter 4.3
- **Branch coverage subsumes statement coverage**: 100% branch -> 100% statement; 100% statement does **not** guarantee 100% branch.
- Remember **defects of omission**: white-box testing inspects what **exists** in code, so it struggles to detect completely **missing requirements**.
- Remember **static use**: white-box reasoning applies to **dry runs** of pseudocode or unready code during reviews.
- On minimum-test-case CFG questions, trace carefully whether `if` blocks are **sequential** (can often be paired into 2 tests: all-T and all-F) or **nested** (count every distinct branch arm!).
:::
