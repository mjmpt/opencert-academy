---
id: pcep-l-2.2.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-2.2.1]
lang: en
title: "Repeating with while loops"
summary: "Condition-controlled loops, loop-control variables and sentinel values, tracing a loop, infinite loops and how to avoid them, and the walrus operator in a while condition."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["while"]
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-05
    expect: ["while"]
  - url: https://docs.python.org/3/reference/expressions.html
    title: "Expressions (Python Language Reference)"
    checked: 2026-12-05
    expect: ["Assignment expressions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Weekend Incident: Runaway Health-Check Loop
An SRE wrote a `while` loop to retry an HTTP health check up to five times until the service replies healthy. Over the weekend, the loop spun forever and filled `/var/log` because the retry counter was never incremented on the retry path. A `while` loop is the ideal tool when iteration count is unknown upfront, provided you control three things explicitly: **initialization**, **test condition**, and **progress update**.
:::

## How condition-controlled `while` loops execute

A **`while`** loop tests its condition **before every iteration** and executes its indented block repeatedly while the condition remains truthy. If the condition is already `False` on entry, the body executes **zero times**.

Every counter-driven `while` loop follows three non-negotiable parts:

1. **Initialize** the loop-control variable before the loop (`attempts = 0`).
2. **Test** it in the header (`while attempts < 5 and not healthy:`).
3. **Update** it inside the body toward termination (`attempts += 1`).

```python
attempts = 0
max_attempts = 5
healthy = False

while attempts < max_attempts and not healthy:
    attempts += 1
    print("Check", attempts)
    if attempts == 3:
        healthy = True

print("Done after", attempts, "checks")
```

### Tracing iterations cleanly in a table

| Pass | `attempts` before test | Condition (`attempts < 5 and not healthy`) | Action inside block |
|---|---|---|---|
| 1 | `0` | `True` | `attempts -> 1`, prints `Check 1` |
| 2 | `1` | `True` | `attempts -> 2`, prints `Check 2` |
| 3 | `2` | `True` | `attempts -> 3`, prints `Check 3`, `healthy -> True` |
| Exit | `3` | `False` (`not True` is `False`) | Loop exits; prints `Done after 3 checks` |

## Interactive Python 3 workbench: stop the infinite loop in `retry_check.py`

The starter script below simulates a countdown retry timer whose update moves in the **wrong direction** (`count += 1` instead of `count -= 1`, causing an infinite loop caught by the runtime safety guard!). Fix the update so it counts `3`, `2`, `1` and prints `"Ready"`:

```oca-lab
{
  "id": "pcep-l-2-2-1-while-code",
  "type": "code",
  "lang": "python",
  "file": "retry_check.py",
  "title": "Fix Infinite Loop Update Direction in retry_check.py",
  "prompt": "Fix the loop update so count decreases from 3 down to 1 (printing 3, 2, 1 on separate lines) and exits cleanly to print Ready.",
  "trademark": "Browser-based Python 3 practice workbench. Python is a registered trademark of the Python Software Foundation. OpenCert Academy is not affiliated with the Python Software Foundation or Python Institute.",
  "starter": "count = 3\nwhile count > 0:\n    print(count)\n    count += 1\nprint(\"Ready\")",
  "hint": "Change count += 1 to count -= 1 so count moves toward 0 and makes count > 0 False.",
  "diagnostics": [
    { "match": "count\\s*\\+=\\s*1", "why": "Incrementing count moves it further above 0 forever (infinite loop). Decrement with count -= 1." }
  ],
  "tests": [
    {
      "name": "Counts down 3, 2, 1 and prints Ready",
      "mustMatch": "count\\s*-=\\s*1|count\\s*=\\s*count\\s*-\\s*1",
      "expectOutput": "3\n2\n1\nReady",
      "okMsg": "Loop terminates cleanly after 3 iterations and prints 3, 2, 1, Ready.",
      "failMsg": "Script must decrement count and print 3, 2, 1, and Ready on separate lines."
    }
  ]
}
```

## Sentinel loops and the walrus operator (`:=`)

When reading user or stream data of unknown length, stop on a **sentinel value** (such as `"quit"` or `0`). Classic sentinel loops use a **priming read** before the loop and a matching read at the bottom of the loop so the sentinel itself is never processed:

```python
total = 0
number = int(input("Number (0 to stop): "))   # priming read
while number != 0:
    total += number
    number = int(input("Number (0 to stop): "))
print("Total:", total)
```

Python 3.8+ added the **assignment expression (`:=`)**, nicknamed the **walrus operator**, which both assigns a value and returns it inside an expression, eliminating the duplicated priming read:

```python
while (line := input("Command: ")) != "quit":
    print("Running", line)
```

Note two rules tested on PCEP:
- Plain `=` is **illegal** inside a `while` condition (`SyntaxError`); only `:=` is permitted.
- Parentheses around `(line := input(...))` are essential here; without them, `line` would be assigned the Boolean result of `input(...) != "quit"` instead of the text typed by the user. Note also that `while` loops shine whenever termination depends on runtime state (user input, network responses, or convergence), whereas a `for` loop with `range()` is cleaner and less error-prone whenever the exact iteration count is known upfront.

### Causes of accidental infinite loops (and how to stop them)

1. Missing update statement inside the loop body.
2. Updating in the wrong direction (`count += 1` when testing `count > 0`).
3. Testing floating-point equality (`while x != 1.0:` with `x += 0.1` skips `1.0` due to binary rounding -> use `<` or integer counters).
4. In a real terminal, press **`Ctrl+C`** to raise `KeyboardInterrupt` and stop a runaway script.

:::predict Predict before running: what does this snippet print?
```python
n = 10
while n < 5:
    print("inside")
    n += 1
print("final:", n)
```
It prints only **`final: 10`**. Because `while` checks `10 < 5` **before** the first iteration and finds `False`, the body executes zero times and `n` remains `10`.
:::

:::warning Common `while` loop pitfalls on PCEP-30-03
- **Assuming `while` always runs at least once**: Python has no `do-while` loop; an initially false condition executes zero passes.
- **Adding the sentinel value into the total**: always check `number != 0` before running `total += number`.
- **Omitting parentheses around `:=` inside a comparison**: `while line := input() != "quit":` binds `line` to `True`/`False`, not the input string.
- **Using float `!=` as a loop stop condition**: binary float drift causes `0.1 + 0.1 + ...` to miss `1.0` and loop forever.
:::

:::exam-lens PCEP objective 2.2.1 `while` loop checklist
- Construct and trace `while` loops (initialization, pre-check condition, progress update), including zero-iteration cases.
- Implement sentinel-controlled loops with priming reads or parenthesized walrus operator (`:=`) expressions.
- Diagnose infinite loops (missing update, wrong sign, float `!=`) and choose `while` (unknown count) vs `for` (known iterable/count).
:::
