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
    checked: 2026-12-23
    expect: ["while"]
  - url: https://docs.python.org/3/tutorial/introduction.html
    title: "An Informal Introduction to Python (Python Tutorial)"
    checked: 2026-12-23
    expect: ["while"]
  - url: https://docs.python.org/3/reference/expressions.html
    title: "Expressions (Python Language Reference)"
    checked: 2026-12-23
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

## Observe bounded retries with a fixed set of readings

The [Python tutorial's Fibonacci example](https://docs.python.org/3/tutorial/introduction.html#first-steps-towards-programming) starts with two values, tests the current value in a `while` header, and updates state inside the body. The bound is rechecked before each iteration. Use the same control pattern with simulated probe results, so the retry lesson can be tested without making a network request. The [while statement reference](https://docs.python.org/3/reference/compound_stmts.html#the-while-statement) defines the test and body evaluation.

```python
readings = ["WAIT", "WAIT", "READY"]
attempts = 0
last = "UNKNOWN"
while attempts < len(readings) and last != "READY":
    last = readings[attempts]
    attempts += 1
print(last, attempts)
```

The counter starts at zero while the latest result starts at `UNKNOWN`. The first test succeeds because the counter is below the available length and the latest result is still different from `READY`. The body reads position zero and then increments the counter. Each completed body reads exactly one result, so the counter is also the number of attempted reads. The third read yields `READY` and raises the counter to three. On the next check `attempts < len(readings)` is false, and execution leaves the loop.

| Readings | Attempts | Latest result |
|---|---|---|
| Empty list | 0 | UNKNOWN |
| READY, WAIT | 1 | READY |
| WAIT, WAIT | 2 | WAIT |
| WAIT, WAIT, READY | 3 | READY |

Use a case where `READY` appears before the last element. With `["READY", "WAIT"]`, the result is `READY 1`. Here the first part of the condition would allow another read, but the latest result prevents it. Also test a list with no `READY`. The bound should still end the loop and the final status should indicate that readiness was never observed. The empty list confirms the condition can prevent the body from running at all.

If a developer replaces the conjunction with `or`, a false bound may still let the loop body run, attempting to read beyond the list. If the increment goes missing, an initial `WAIT` at position zero is read repeatedly. The useful debugging question is which part of the condition can change from true to false and whether the body always makes the relevant change. A guard may also impose a time limit in production, but this fixed-data test verifies the loop without time or network dependencies.

The browser's retry exercise simulates execution with a limit. That browser limit can protect the study page from a starter loop. A normal Python process relies on your program and environment to stop it. Run the corrected bounded example in CPython before trying a real service probe.

When a retry script labels its first attempt as one, it may still index its first simulated result at zero. In this example the increment happens immediately after dereferencing the result, so the final report counts completed attempts. Placing the increment before the read would skip the first result and could access an out-of-range index on the final allowed pass. Keep the trace of the counter separate from the human-facing attempt label.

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
