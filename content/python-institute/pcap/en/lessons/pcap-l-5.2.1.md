---
id: pcap-l-5.2.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-5.2.1]
lang: en
title: "Structural pattern matching with match-case"
summary: "The match statement, case clauses, wildcard and capture patterns, sequence patterns, guards, and how match-case differs from if-elif-else."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python language reference)"
    checked: 2026-12-23
    expect: ["The match statement is used for pattern matching", "Wildcard Patterns"]
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python tutorial)"
    checked: 2026-12-23
    expect: ["match Statements"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Perform structural pattern matching with"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A dispatcher needs to distinguish event shapes

A chat bot for the operations team reads a line from a change-request channel and decides what to do. A line such as `move up` or `quit` must map to one action. A line that does not match any command must return a clear error. The first version of the bot is a long `if-elif-else` chain that repeats `command.split()` in every branch and checks the length of the list by hand. A review comment asks for a `match` statement, because the bot needs to check the shape of the command as well as its words. This lesson explains how `match-case` works, and where it is different from a chain of comparisons.

## Subject values, patterns, and the first matching case

### The match statement

The reference manual says that the `match` statement is used for pattern matching. It takes one subject expression, which is evaluated once. Then it compares the subject with the patterns of each `case` clause, in the order the clauses appear in the source. The first clause whose pattern matches runs its block. The other clauses are skipped. A `match` statement with no matching clause does nothing, unless a wildcard clause exists.

`match` and `case` are soft keywords. They are keywords only inside a `match` statement, so a name such as `match = 3` is still valid code. You should still avoid that style in practice, because it makes code harder to read.

### Kinds of pattern

The reference manual lists several pattern forms. The ones that appear most often are:

- **Literal patterns**: numbers, strings, `None`, `True` and `False`. A literal matches a value equal to it.
- **Capture patterns**: a bare name. It always matches and binds the subject to that name. A capture pattern does not compare the subject with a variable that has the same name.
- **Wildcard pattern**: the underscore `_`. It always matches and binds nothing. It is the default case, and it must come last.
- **Value patterns**: a dotted name such as `Color.RED`. It compares the subject with the value of that name.
- **Sequence patterns**: a list or tuple shape, such as `["move", direction]`. The length must match, unless a star pattern such as `*others` collects the remaining items.
- **Mapping patterns**: a dictionary shape with keys, such as `{"action": action}`. Extra keys are allowed.
- **OR patterns**: alternatives separated by `|`, such as `case "y" | "yes":`.

### Guards and the as pattern

A **guard** is an `if` clause after a pattern. The pattern must match first. Then the guard is evaluated. If the guard is false, Python moves on to the next case. The reference manual describes this order. A guard can use names captured by the pattern.

The `as` pattern binds the whole matched value to a name, for example `case ["move", _] as command:`. It is useful when you need both the whole value and its parts.

### How match-case differs from if-elif-else

An `if-elif-else` chain tests each condition as a Boolean expression. A `match` statement compares the structure of one subject. Two differences matter in practice. First, a sequence pattern checks the length and the items in one step, so you do not need `len()`. Second, a capture pattern can bind names during the test, so you do not need a separate assignment. A chain of comparisons is still better when the conditions have no shared subject, such as checking several unrelated flags.

## Exercise literal, sequence, and guarded patterns

The bot splits the line into words and matches the list of words. Study the function below before you read the trace.

```python
def describe(line):
    match line.split():
        case ["quit"]:
            return "stop"
        case ["move", direction] if direction in {"up", "down"}:
            return f"moving {direction}"
        case ["move", *others]:
            return f"unknown move: {' '.join(others)}"
        case _:
            return "unknown command"

print(describe("quit"))        # stop
print(describe("move up"))     # moving up
print(describe("move left"))   # unknown move: left
print(describe("jump"))        # unknown command
print(describe("move"))        # unknown move:
```

Trace each call:

1. `describe("quit")`: `"quit".split()` gives `["quit"]`. The first case is a sequence of length one with the literal `"quit"`, so it matches. The function returns `"stop"`.
2. `describe("move up")`: the split gives `["move", "up"]`. The first case needs length one, so it fails. The second case is a sequence of length two with the literal `"move"` and a capture `direction`. The subject matches, and `direction` becomes `"up"`. The guard checks that `"up"` is in the set. It is, so the function returns `"moving up"`.
3. `describe("move left")`: the second case matches the shape, but the guard `direction in {"up", "down"}` is false. Python does not stop. It tries the third case. The star pattern `*others` collects `["left"]`, so the function returns `"unknown move: left"`.
4. `describe("jump")`: no sequence case has the word `"jump"` in the first position, so the wildcard case runs.
5. `describe("move")`: the split gives `["move"]`. The second case needs two items, so it fails. The third case collects an empty list into `others`. The join of an empty list is an empty string, so the output ends with a colon and a space.

The next example shows the trap that the exam tests. A bare name in a case clause is a capture, not a comparison:

```python
expected = 200
status = 404

match status:
    case expected:          # capture: always matches, and rebinds expected to 404
        print("matched the variable")

match status:
    case 200:
        print("OK")
    case 404:
        print("Not found")  # this line runs
```

The first `match` prints `matched the variable`, because the capture pattern always matches. It does not compare `status` with the value of `expected`. The second `match` compares with literals and prints `Not found`. To compare with a constant in a `match`, use a dotted name such as `Status.OK` (a value pattern) or a literal.

## Comparison: match-case versus if-elif-else

| Feature | match-case | if-elif-else |
|---|---|---|
| Subject | evaluated once, then matched | each condition evaluates its own expression |
| Shape checks | sequence and mapping patterns | you write `len()` and indexing by hand |
| Binding names | captures bind during the test | assign inside each branch |
| Default | `case _:` must come last | `else:` must come last |
| Best for | one value with several shapes | unrelated conditions |

## Route empty, waiting, and active event records

The [Python tutorial's match examples](https://docs.python.org/3/tutorial/controlflow.html#match-statements) demonstrate literal matching and point-style sequence patterns. Adapt the sequence and guard examples to a queue record.

```python
def route(event):
    match event:
        case ("work", count) if count > 0:
            return f"dispatch {count}"
        case ("work", 0):
            return "waiting"
        case ():
            return "empty"
        case _:
            return "review"

assert route(("work", 2)) == "dispatch 2"
assert route(("work", 0)) == "waiting"
assert route(()) == "empty"
assert route(("other", 2)) == "review"
print(route(("work", 2)))
```

A two-element record with the correct first field can match the sequence pattern, then undergo the guard. If the count is zero the guard is false and the following literal case can handle it. Here the order keeps the general fallback at the end and makes the zero count's policy visible. The language reference treats sequence-pattern support separately from generic iteration. A string is excluded even though it can be iterated. Check data types before pattern guards rely on comparisons such as `count > 0`. A malformed record may require a separate validation case rather than a guard that raises.

```oca-walkthrough
{
  "id": "pcap-l-5-2-1-flow",
  "platform": "Python standard language and library",
  "mode": "flow",
  "title": "Follow a guarded sequence pattern",
  "caption": "Illustrative trace of the runnable CPython example.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "step0",
      "label": "Compare the subject shape"
    },
    {
      "id": "step1",
      "label": "Check the matching guard"
    },
    {
      "id": "step2",
      "label": "Choose the first selected suite"
    }
  ],
  "edges": [
    {
      "from": "step0",
      "to": "step1",
      "label": "next"
    },
    {
      "from": "step1",
      "to": "step2",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Compare the subject shape",
      "note": "The subject must match two fields with the literal work first.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Check the matching guard",
      "note": "A positive captured count passes the guard. Zero falls through to the next case.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Choose the first selected suite",
      "note": "The matching suite produces a dispatch label for two items, or waiting for zero.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Keep the fallback after specific cases

1. **Writing a bare name for a constant.** A bare name captures the subject. Use a literal or a dotted name for comparison.
2. **Putting the wildcard first.** `case _:` matches everything, so the cases after it can never run. Put it last.
3. **Expecting a guard to change the pattern.** A guard runs after the pattern matched. If the guard fails, Python tries the next case, it does not stop.
4. **Forgetting the length in sequence patterns.** `["move", direction]` only matches lists of exactly two items. Use `*rest` to accept more.
5. **Using match for unrelated flags.** When the conditions do not test one subject, an `if-elif-else` chain is clearer.

## Trace subject values, patterns, and the first matching case for the exam

- Trace which case runs for a given subject, including cases skipped because of a failed guard.
- Recognise a capture pattern and explain why a bare name does not compare with a variable.
- Predict the result of sequence patterns with star patterns and length checks.
- Explain why the wildcard case must be last, and why the default case is optional.

## Review the subject values, patterns, and the first matching case contract

- A `match` statement evaluates its subject once and tries `case` clauses in source order.
- The first matching clause runs. A guard after a pattern must also be true.
- A bare name is a capture pattern. It always matches and binds the subject.
- The underscore is the wildcard. It matches anything, binds nothing and must come last.
- Sequence patterns check the shape and length of a list or tuple, and star patterns collect the rest.
- Use `match` when one subject has several shapes, and `if-elif-else` for unrelated conditions.
