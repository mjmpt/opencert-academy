---
id: pcep-l-2.1.2
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-2.1.2, pcep-2.1.3]
lang: en
title: "Multiple paths with elif, compound and nested conditions"
summary: "if-elif-else chains evaluated in order, unreachable and redundant branches, several separate ifs, nesting one decision inside another, and combining conditions with Boolean operators."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python Tutorial)"
    checked: 2026-12-05
    expect: ["if Statements", "elif"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["if", "elif", "else"]
  - url: https://docs.python.org/3/reference/expressions.html
    title: "Expressions (Python Language Reference)"
    checked: 2026-12-05
    expect: ["Boolean operations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Report: Unreachable "Distinction" Branch & Overwritten Ticket Priorities
A helpdesk script labeling ticket severity (`P1` company outage, `P2` department, `P3` user, `P4` other) used four independent `if` statements so a `P1` incident got overwritten repeatedly. A teammate switched a separate grading function to `if-elif-else`, put `if score >= 50:` before `elif score >= 90:`, and broke distinction grades for every top student. Mastering evaluation order across `elif` chains, separate `if` statements, compound conditions, and nested blocks eliminates both classes of bugs.
:::

## First-match-wins evaluation in `if-elif-else` chains

Python tests an `if-elif-else` chain strictly from **top to bottom**. The instant a condition evaluates to truthy, Python runs that block and **skips every remaining `elif` and `else` without even evaluating their conditions**:

```python
scope = "department"

if scope == "company":
    priority = "P1"
elif scope == "department":
    priority = "P2"
elif scope == "user":
    priority = "P3"
else:
    priority = "P4"

print(priority)   # P2
```

Because **first match wins**, branch ordering is logic:

- **Unreachable branch**: placing a broader test (`score >= 50`) ahead of a narrower test (`score >= 90`) swallows `95` in the first branch so `elif score >= 90:` can never execute. Always order thresholds from **narrowest / most specific** to broadest.
- **Redundant condition**: after `if x < 0:` and `elif x > 0:`, the final `else:` already guarantees `x == 0`; writing an extra `elif x == 0:` adds noise.

## `if-elif` chains vs independent `if` statements

| Code pattern | How many blocks can run? | When to choose it |
|---|---|---|
| `if` / `elif` / `else` | **At most one** (exactly one if `else` is present) | Mutually exclusive outcomes (`P1`..`P4`, grade bands) |
| Separate `if` statements | **Zero, one, or all** of them | Independent flags or additive checks (for example checking both `if x > 10:` and `if x % 2 == 0:`) |
| Nested `if` | Inner test runs **only** when outer test passes | Dependent follow-up checks (check `logged_in` before checking `role == "admin"`) |

## Interactive Python 3 workbench: fix unreachable `elif` order

Run the starter `grade_band.py` below to observe `score = 95` printing `"pass"`, then reorder the `if`/`elif` conditions so `score = 95` prints `"distinction"` while preserving `"pass"` (`>= 50`) and `"fail"` (`< 50`):

```oca-lab
{
  "id": "pcep-l-2-1-2-elif-code",
  "type": "code",
  "lang": "python",
  "file": "grade_band.py",
  "title": "Fix Unreachable elif Branch Ordering in grade_band.py",
  "prompt": "Reorder the if and elif conditions so scores >= 90 print 'distinction', scores >= 50 print 'pass', and lower scores print 'fail'. Keep score = 95.",
  "trademark": "Browser-based Python 3 practice workbench. Python is a registered trademark of the Python Software Foundation. OpenCert Academy is not affiliated with the Python Software Foundation or Python Institute.",
  "starter": "score = 95\nif score >= 50:\n    grade = \"pass\"\nelif score >= 90:\n    grade = \"distinction\"\nelse:\n    grade = \"fail\"\nprint(grade)",
  "hint": "Check the narrower threshold first: put 'if score >= 90:' before 'elif score >= 50:'.",
  "diagnostics": [
    { "match": "if\\s+score\\s*>=\\s*50", "why": "Testing score >= 50 first catches 95 immediately, making score >= 90 unreachable. Put score >= 90 first." }
  ],
  "tests": [
    {
      "name": "Tests >= 90 before >= 50 and prints 'distinction'",
      "mustMatch": "if\\s+score\\s*>=\\s*90",
      "expectOutput": "distinction",
      "okMsg": "Narrow-before-broad ordering fixed: 95 now reaches 'distinction'.",
      "failMsg": "Put 'if score >= 90:' before 'elif score >= 50:' so score = 95 prints distinction."
    }
  ]
}
```

## Nested conditionals vs flat compound conditions

Indentation determines which `if` owns every `else`:

```python
age = 20
member = True

if age >= 18:
    if member:
        price = 8
    else:
        price = 12
else:
    price = 5

print("Price:", price)   # Price: 8
```

Deeply nested blocks quickly become hard to read. When equivalent, flatten into a single `if-elif-else` chain:

```python
if age < 18:
    price = 5
elif member:
    price = 8
else:
    price = 12
```

Notice that both versions yield `5` for minors, `8` for adult members, and `12` for adult non-members, while the flattened chain stays one indentation level deep. When deciding between nested `if` blocks and a flat `elif` chain, ask whether a second check only makes sense after an outer gate passes (for example verifying `logged_in` before reading `user_role`) or whether all cases form one mutually exclusive partition. Trace every test input top-to-bottom across each condition and verify that no unreachable or redundant branch sits below a broader rule.

:::predict Predict before running: what does this snippet print?
```python
x = 15
if x > 10:
    print("A")
if x > 5:
    print("B")
elif x > 12:
    print("C")
```
It prints **`A`** and then **`B`**. The first `if` is independent (`15 > 10` prints `A`). The second `if` starts a **new** `if-elif` chain where `15 > 5` matches immediately, prints `B`, and skips `elif x > 12:`.
:::

:::warning Common multi-branch and nesting pitfalls
- **Putting a general threshold before a specific threshold**: renders later `elif` branches permanently unreachable.
- **Using independent `if` statements for mutually exclusive buckets**: multiple blocks execute and the last one overwrites earlier results.
- **Misreading which `if` an `else` pairs with**: an `else:` always belongs to the `if` aligned at the **exact same indentation column**, never to a more deeply indented `if` above it.
- **Omitting `else:` when every path must assign a variable**: without a fallback `else:` (or initial default), an unmatched input causes `NameError` later.
:::

:::exam-lens PCEP objectives 2.1.2 & 2.1.3 branching checklist
- Trace `if-elif-else` top-down and stop at the first matching condition without evaluating later branches.
- Detect unreachable and redundant conditions and reorder thresholds from narrowest to broadest.
- Contrast independent `if` sequences with mutually exclusive `elif` chains, and translate between nested `if` blocks and flat compound conditions (`and`/`or`/`not`).
:::
