---
id: pcep-l-2.2.5
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-2.2.5]
lang: en
title: "Controlling loops with break, continue and pass"
summary: "Leaving a loop early with break, skipping to the next iteration with continue, placeholders with pass, the else clause of a loop, and tracing loops that use them."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python Tutorial)"
    checked: 2026-12-23
    expect: ["break and continue", "pass Statements"]
  - url: https://docs.python.org/3/reference/simple_stmts.html
    title: "Simple statements (Python Language Reference)"
    checked: 2026-12-23
    expect: ["break", "continue", "pass"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python Language Reference)"
    checked: 2026-12-23
    expect: ["while", "for"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Log Scanner Specification: Skip Comments, Halt on `FATAL`, Stub Warning Hook
Your team's log parser reads lines sequentially: blank lines and `#` comments must be skipped cleanly, hitting `"FATAL"` must halt scanning immediately because trailing stack frames are noise, and a future `"WARN"` branch needs a syntactically valid placeholder until ticketing integration lands. Python maps those three behaviors cleanly to **`continue`**, **`break`**, and **`pass`**, plus the often-misunderstood loop **`else:`** clause.
:::

## Comparing `break`, `continue`, and `pass`

| Statement | Immediate effect on flow | Typical use case | Valid outside a loop? |
|---|---|---|---|
| **`break`** | **Exits the innermost enclosing loop immediately** (skips loop `else:`) | Stop searching once target or `FATAL` is found; exit `while True:` | No (`SyntaxError`) |
| **`continue`** | **Aborts the current pass** and jumps straight to the next iteration / condition test | Skip blank lines, comments, or invalid records | No (`SyntaxError`) |
| **`pass`** | **Does nothing at all** (execution falls straight into the next line) | Empty `if`, loop, function, or class body placeholder | **Yes** |

### Tracing the log scanner end to end

```python
lines = ["start", "", "# note", "load", "FATAL", "ignored"]

for line in lines:
    if line == "" or line.startswith("#"):
        continue
    if line == "FATAL":
        print("Stopping at FATAL")
        break
    if line == "WARN":
        pass   # TODO: forward warnings later
    print("Processing", line)

print("Done")
```

| `line` | Flow decision | Console output |
|---|---|---|
| `"start"` | Falls through all `if` checks | `Processing start` |
| `""` | `continue` skips rest of pass | *(none)* |
| `"# note"` | `continue` skips rest of pass | *(none)* |
| `"load"` | Falls through all `if` checks | `Processing load` |
| `"FATAL"` | Prints message, then `break` exits `for` | `Stopping at FATAL` |
| `"ignored"` | Never visited | `Done` (after loop) |

### The `while` + `continue` infinite-loop trap

In a `for` loop, `continue` automatically advances to the next item. In a **`while`** loop, `continue` jumps straight back to the `while` condition, so placing `continue` **before** updating the counter causes an infinite loop:

```python
# BUG: hangs forever when n reaches 2
n = 0
while n < 5:
    if n == 2:
        continue   # skips n += 1 forever
    n += 1
```

Always update the counter **before** `continue` (or increment at the top of the loop), or switch to a `for` loop.

## Innermost-only scope in nested loops

Both `break` and `continue` control **only the innermost loop** directly containing them:

```python
for i in range(3):
    for j in range(3):
        if j == 1:
            break       # exits ONLY the j loop
        print(i, j)
```

Output: `0 0`, `1 0`, `2 0` (the outer `i` loop continues all three passes). To exit multiple nested loops at once, use a Boolean flag, extract the loops into a function and `return`, or structure the check differently.

## Understanding the loop `else:` clause ("no break occurred")

Both `for` and `while` loops accept an optional **`else:`** clause aligned with the loop header. Read loop `else:` mentally as **"if the loop finished without hitting `break`"**:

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

- When `wanted = "cache1"`, the loop checks all three hosts, never executes `break`, and **runs `else:`** -> prints `not found`.
- When `wanted = "db1"`, `break` fires -> **skips `else:`** -> prints only `found`.
- **Crucial exam edge case**: if `hosts = []` (an empty iterable) or a `while` condition is `False` on entry, `break` never executed, so **`else:` STILL RUNS**. Notice how `else:` eliminates the need for a separate `found = False` boolean flag variable in linear search loops: if the `for` loop locates the item, it handles the match and executes `break`, skipping `else:`; if the loop exhausts every item without matching, control falls directly into `else:` to print `"not found"` or raise an alert cleanly.

### Loop-and-a-half pattern with `while True:` and `break`

```python
total = 0
while True:
    value = int(input("Number (0 to finish): "))
    if value == 0:
        break
    total += value
print("Total:", total)
```

With inputs `5`, `7`, `0`, `break` exits cleanly before `0` is added, printing `Total: 12`.

:::predict Predict before running: what does this snippet print?
```python
for x in range(0):
    print("body")
    break
else:
    print("no break")
```
It prints **`no break`**. Loop `else:` does **not** mean "ran at least once"; it means **"terminated normally without executing `break`"**. Because `range(0)` is empty, `break` never ran, so `else:` executes.
:::

## Scan until the first actionable report

The [Python tutorial's loop else example](https://docs.python.org/3/tutorial/controlflow.html#else-clauses-on-loops) searches for a factor for each candidate integer. A successful search uses `break`; the else block runs when the search exhausts the candidates. Adapt that exact search pattern to a log processor. The labeled lines in this example are prepared training data.

```python
def scan(lines):
    for line in lines:
        if line.startswith("#"):
            continue
        if line.startswith("FATAL"):
            print(line)
            break
        if line.startswith("WARNING"):
            pass
    else:
        print("No fatal event")

scan(["# notes", "WARNING retry", "FATAL disk", "FATAL later"])
scan(["# notes", "WARNING retry"])
scan([])
```

In the first call the comment triggers `continue`. Python skips all following checks for that visit and moves to the warning. The `pass` in the warning suite keeps it syntactically valid and performs no action. The next line prints `FATAL disk` and triggers `break`. The remaining fatal record is never visited, and the outer `else` suite is skipped. The second call exhausts the iterable after the warning and prints `No fatal event`. The empty iterable also exhausts immediately and prints the same result.

| Input shape | Loop body visits | Else runs? |
|---|---|---|
| Comment, warning, fatal, fatal | Three, then break | No |
| Comment and warning | Two, then exhaustion | Yes |
| Empty file represented as an empty list | Zero | Yes |

Read the alignment of the `else` header. Here it lines up with `for`, so it reflects how the search finishes. Aligning an else with the fatal check instead would create an ordinary conditional else. Such a branch could print an absence notice after a warning and before a later fatal line. This is a separate defect from ignoring comments or skipping a warning hook. Verify the last fatal position and the number of absence notices to separate the two.

The [simple statement reference](https://docs.python.org/3/reference/simple_stmts.html#the-break-statement) specifies that a break targets the nearest enclosing loop. If the scanner gains an outer loop over files, the inner break will end the current file's scan, and the next file can still be searched. To stop the entire operation at the first event, a function can return the found event to the caller. Use separate tests for stopping per file and stopping across all files, since identical output from one file would miss the difference. A `return` or an uncaught exception also leaves a loop before normal completion, so the loop else does not run in those cases.

An input that immediately matches the fatal condition should be part of the test as well. If it is found on the first visit, nothing before it is skipped and nothing after it is inspected. A separate input with only comments checks that repeated continues still lead to normal exhaustion. This pair distinguishes an early exit from a sequence of skipped iterations. The messages are examples of report policy and have no special meaning to Python.

:::warning Common loop-control pitfalls on PCEP-30-03
- **Thinking `pass` skips the rest of the iteration**: `pass` is a no-op; subsequent statements in the loop body still run. Use `continue` to skip.
- **Putting `continue` ahead of the counter update in a `while` loop**: freezes the counter and creates an infinite loop.
- **Assuming `break` exits all enclosing nested loops**: `break` terminates only the single innermost loop.
- **Misreading loop `else:` as "if the loop didn't run"**: `else:` runs whenever the loop completes without `break` (including both full normal completion AND zero-pass loops).
- **Writing `break` or `continue` inside a bare `if` outside any loop**: raises `SyntaxError` at compile time.
:::

:::exam-lens PCEP objective 2.2.5 loop control checklist
- Trace exact output of `for` and `while` loops containing `break`, `continue`, and `pass`.
- Spot the `while` + `continue` infinite-loop trap and trace `break` inside nested loops (innermost loop only).
- Predict accurately when a loop's `else:` block executes (normal finish without `break`, including empty loops) vs skips (`break` fired).
:::
