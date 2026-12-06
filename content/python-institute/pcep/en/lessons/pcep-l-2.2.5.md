---
id: pcep-l-2.2.5
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-2.2.5]
lang: en
title: "Controlling loops with break, continue and pass"
summary: "Leaving a loop early with break, skipping to the next iteration with continue, placeholders with pass, the else clause of a loop, and tracing loops that use them."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python Tutorial)"
    checked: 2026-12-05
    expect: ["break and continue", "pass Statements"]
  - url: https://docs.python.org/3/reference/simple_stmts.html
    title: "Simple statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["break", "continue", "pass"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-05
    expect: ["while", "for"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A log-processing script reads lines from a file. It must stop as soon as it finds the line `FATAL`, because anything after that is noise. It must skip blank lines and comment lines without stopping. And the team is adding a rule for later: a placeholder branch that should do nothing yet but must not break the syntax. These three needs map to three statements that change the normal rhythm of a loop: `break`, `continue` and `pass`.

## What you need to know

### break

The `break` statement **ends the innermost loop immediately**. Python does not finish the current iteration and does not check the loop condition again. Execution continues with the first line after the loop.

```python
for n in range(10):
    if n == 3:
        break
    print(n)
```

This prints `0`, `1` and `2`. When `n` reaches 3, the `break` leaves the loop before `print` runs. The lines after the loop run normally.

With `break`, a `while True:` loop becomes a clean way to write "repeat until something happens", with the exit test in the middle of the block.

### continue

The `continue` statement **skips the rest of the current iteration** and moves to the next one. In a `for` loop, the next item is taken. In a `while` loop, the condition is checked again.

```python
for n in range(5):
    if n == 2:
        continue
    print(n)
```

This prints `0`, `1`, `3` and `4`. The value 2 is skipped, but the loop carries on.

The difference in one sentence: `break` leaves the loop, and `continue` only leaves the current pass. Be careful with `continue` in a `while` loop. If the update of the control variable comes after the `continue`, the skipped pass never updates it, and the loop can become infinite.

### pass

The `pass` statement **does nothing**. It exists because Python needs at least one statement in every block, and sometimes you do not have a statement yet or do not want one:

```python
for line in lines:
    if line.startswith("#"):
        pass
    else:
        process(line)
```

It is a placeholder for code you will write later, an empty branch, or an empty function body. It does not skip anything, and the rest of the block runs after it. That is the main difference from `continue`.

| Statement | Effect | Typical use |
|---|---|---|
| `break` | Leaves the innermost loop | Found what you were looking for |
| `continue` | Skips to the next iteration | Ignore unwanted items |
| `pass` | Does nothing | Empty block, placeholder |

### Only the innermost loop

In nested loops, `break` and `continue` apply to the **innermost** loop that contains them. A `break` in the inner loop ends the inner loop and the outer loop continues with its next item. To leave both loops, you need a flag variable, a `return` inside a function, or a separate function.

### The else clause on a loop

A `for` or `while` loop may have an `else` block. It runs when the loop **finishes normally**, meaning the iterable ran out or the `while` condition became false. It does **not** run when the loop was ended by `break`.

```python
for n in [3, 5, 7]:
    if n % 2 == 0:
        print("even found")
        break
else:
    print("all odd")
```

No even number exists, so the loop finishes normally and the output is `all odd`. If the list contained 4, the `break` would run and the `else` would be skipped. The clause reads naturally as "if the search found nothing", which is its most common use.

### Tracing loops with these statements

Trace with a table of the loop variable and the action. For `break`, stop the table at the break and continue with the code after the loop. For `continue`, record that the rest of the block was skipped for that row.

## How it works in practice

The log scanner:

```python
lines = ["start", "", "# note", "load", "FATAL", "ignored"]

for line in lines:
    if line == "":
        continue
    if line.startswith("#"):
        continue
    if line == "FATAL":
        print("Stopping at FATAL")
        break
    print("Processing", line)

print("Done")
```

The trace:

| `line` | Action |
|---|---|
| `"start"` | Not blank, not a comment, not FATAL, so it prints `Processing start` |
| `""` | `continue`, nothing printed |
| `"# note"` | `continue`, nothing printed |
| `"load"` | Prints `Processing load` |
| `"FATAL"` | Prints `Stopping at FATAL` and `break` leaves the loop |
| `"ignored"` | Never reached |

The output is:

```
Processing start
Processing load
Stopping at FATAL
Done
```

An input loop with `while True` and `break`:

```python
total = 0
while True:
    value = int(input("Number (0 to finish): "))
    if value == 0:
        break
    total += value
print("Total:", total)
```

With the inputs 5, 7 and 0, the output is `Total: 12`. The exit test is in the middle of the block, so the sentinel is not added.

A trap with `continue` in a `while` loop:

```python
n = 0
while n < 5:
    if n == 2:
        continue
    n += 1
```

When `n` becomes 2, `continue` jumps back to the condition without running `n += 1`. The value stays 2 forever. The program hangs. The fix is to update `n` before the `continue`, or to use a `for` loop.

A search with `else`:

```python
hosts = ["web1", "web2", "db1"]
wanted = "cache1"

for host in hosts:
    if host == wanted:
        print("found")
        break
else:
    print("not found")
```

The output is `not found`. With `wanted = "db1"`, the output would be `found`, and the `else` would be skipped.

`break` in nested loops:

```python
for i in range(3):
    for j in range(3):
        if j == 1:
            break
        print(i, j)
```

The output is `0 0`, `1 0` and `2 0`. The `break` ends only the inner loop each time, and the outer loop keeps going.

## Common pitfalls

- **Confusing `break` and `continue`.** `break` ends the loop, and `continue` ends only the current pass.
- **Using `pass` to skip an iteration.** `pass` does nothing, and the rest of the block still runs. Use `continue` to skip.
- **Placing `continue` before the update in a `while` loop.** The control variable never changes and the loop never ends.
- **Expecting `break` to leave nested loops.** It leaves only the innermost loop.
- **Thinking `else` on a loop means "if the loop did not run".** It means "if the loop was not stopped by `break`". An empty loop also runs the `else`.
- **Writing `break` or `continue` outside a loop.** It is a `SyntaxError`.

## Exam focus

- Trace loops that contain `break` and `continue` and give the exact output.
- Decide whether a loop needs `break`, `continue` or `pass` for a described behavior.
- Explain that `pass` is a placeholder and does not change the flow.
- Know that `break` and `continue` affect only the innermost loop.
- Predict when the `else` block of a loop runs.

## Summary

- `break` ends the innermost loop at once.
- `continue` skips the rest of the current iteration and goes to the next one.
- `pass` does nothing and keeps a block syntactically valid.
- In nested loops these statements act on the innermost loop only.
- A loop `else` runs only when the loop was not ended by `break`.
- A `continue` placed before the update in a `while` loop can make the loop infinite.
