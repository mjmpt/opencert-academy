---
id: pcep-l-2.2.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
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

## Scenario

An operations engineer wants a script that retries a health check until the service answers, but at most five times. The first version never stops on the weekend, because the counter that limits the retries is changed in the wrong place and the loop keeps running with a log line every second until somebody kills the process. A different script asks for a password and keeps asking until it receives a non-empty answer. Both are `while` loops, and both need a clear plan for how the loop ends.

## What you need to know

### The while loop

A `while` statement repeats a block **as long as its condition is true**. Python checks the condition **before every pass**. If it is false the first time, the block never runs.

```python
while condition:
    statement_1
    statement_2
```

Each run of the block is called an **iteration**. After the last statement of the block, Python goes back to the condition. The loop ends when the condition becomes false, and execution continues with the first line after the block. Use `while` when you do **not know in advance** how many repetitions you need. For a known number of repetitions, a `for` loop with `range()` is usually clearer. The next lessons show it.

### Loop-control variables

A loop needs something that changes so the condition can eventually become false. That something is the **loop-control variable**, and it has three jobs:

1. **Initialize** it before the loop.
2. **Test** it in the condition.
3. **Update** it inside the block.

```python
attempts = 0              # initialize
while attempts < 3:       # test
    attempts += 1         # update
```

Forgetting the update is the classic way to create an infinite loop.

### Sentinel values

A **sentinel** is a special value that means "stop". The loop reads data until it receives the sentinel. An empty line or the word `"quit"` are typical choices.

```python
line = input("Command: ")
while line != "quit":
    print("Running", line)
    line = input("Command: ")
```

The pattern is: read once before the loop, test the value, process it, read again at the end of the block. The first read before the loop is called the **priming read**.

### Infinite loops

A loop whose condition never becomes false runs forever. Sometimes this is on purpose: `while True:` is the standard way to write a loop that exits from inside with `break` (covered later). Accidental infinite loops come from a missing update, an update in the wrong direction (`count = count-1` when the test is `count < 10`), or a condition that can never be false (`while x >= 0:` with `x` only growing). A floating-point counter can also fail to hit a target exactly. Stop a runaway script in the terminal with Ctrl+C, which raises a `KeyboardInterrupt`.

### The walrus operator

Python has an **assignment expression**, written `:=` and nicknamed the **walrus operator**. It assigns a value to a name and also gives the value back, so it can be used inside a condition. The loop above can be written without the priming read:

```python
while (line := input("Command: ")) != "quit":
    print("Running", line)
```

Each iteration, `input()` runs, the answer is stored in `line`, and the comparison happens with the same value. The parentheses around the assignment expression are needed here. Use it where it removes a duplicated line, and avoid it where it makes the condition harder to read. A plain `=` cannot be used in a condition, but `:=` can.

### Tracing a loop

To trace a loop, write a small table with one column per variable and one row per iteration. Start with the values before the loop, check the condition, run the block, record the new values, and repeat. Stop when the condition is false.

## How it works in practice

The retry script from the scenario:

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

Trace it:

| Iteration | `attempts` before the test | Condition | Action |
|---|---|---|---|
| 1 | 0 | `0 < 5 and not False` is true | `attempts` becomes 1, prints `Check 1` |
| 2 | 1 | true | `attempts` becomes 2, prints `Check 2` |
| 3 | 2 | true | `attempts` becomes 3, prints `Check 3`, `healthy` becomes `True` |
| end | 3 | `3 < 5 and not True` is false | Loop ends |

The full output is:

```
Check 1
Check 2
Check 3
Done after 3 checks
```

The compound condition has two exit routes: the retries run out, or the service becomes healthy.

A summing loop with a sentinel:

```python
total = 0
number = int(input("Number (0 to stop): "))
while number != 0:
    total += number
    number = int(input("Number (0 to stop): "))
print("Total:", total)
```

With the inputs `4`, `6`, `10` and `0`, the loop runs three times and prints `Total: 20`. The sentinel `0` is never added to the total because the check happens before the block.

A loop whose condition is false at the start does not run at all:

```python
n = 10
while n < 5:
    print("never printed")
print("n is", n)
```

The output is just `n is 10`.

A countdown, showing the update going in the right direction:

```python
count = 3
while count > 0:
    print(count)
    count -= 1
print("Liftoff")
```

The output is `3`, `2`, `1`, each on its own line, then `Liftoff`. If the update line were `count += 1`, the value would grow and `count > 0` would stay true forever, which is an infinite loop.

### Loop design checklist

| Question | Answer |
|---|---|
| What starts the loop? | Initial value of the control variable |
| When does it continue? | The condition is true |
| What changes each pass? | The update statement |
| How does it end? | The condition becomes false (or `break`) |
| Might it run zero times? | Yes, if the condition is false at the start |

## Common pitfalls

- **Forgetting to update the control variable.** The condition never changes and the loop never ends. Stop it with Ctrl+C and add the update.
- **Updating in the wrong direction.** Counting up with a `> 0` test, or down with a `< n` test, never finishes.
- **Adding the sentinel to the result.** Test before processing, so the stop value is not counted.
- **Expecting the loop to run once at least.** A `while` loop checks first. If the condition starts false, the block never runs.
- **Using floats as counters.** `while x != 1.0:` with `x += 0.1` may never be exactly equal. Use `<` or integers.
- **Leaving out the parentheses around `:=`.** In most conditions the assignment expression must be enclosed in parentheses to be valid.

## Exam focus

- Write a `while` loop with initialization, a test and an update.
- Trace a loop by hand and give the exact output, including the case where the block never runs.
- Use a sentinel value to end input processing.
- Recognize conditions and updates that give an infinite loop.
- Read and write a simple loop condition that uses the walrus operator `:=`.

## Summary

- `while` repeats its block as long as the condition is true, checking before each pass.
- A control variable is initialized, tested and updated.
- A sentinel value ends a loop that reads data, and a priming read starts it.
- Infinite loops come from missing or wrong updates, or from conditions that never become false.
- `:=` assigns inside an expression and removes duplicated reads.
- A trace table with one row per iteration is the reliable way to find the output.
