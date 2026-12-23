---
id: pcap-l-5.2.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-5.2.2]
lang: en
title: "Using else clauses with for and while loops"
summary: "When the else block of a for or while loop runs, why break skips it, and how to use it for search and retry logic."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/controlflow.html
    title: "More Control Flow Tools (Python tutorial)"
    checked: 2026-12-23
    expect: ["else Clauses on Loops", "the else clause is not executed if the"]
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python language reference)"
    checked: 2026-12-23
    expect: ["traditional control flow constructs"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Use a for-else structure."]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A scanner reports that a search ended without a match

A deployment script waits for a database to accept connections before it runs the schema migration. The script checks the port up to five times. If the database answers on any try, the script continues. If all five tries fail, the script must stop and write an alert to the change log. The first draft uses a flag called `found`. The flag is set to `False` before the loop, set to `True` inside the loop, and checked after the loop. A reviewer points out that Python has a built-in mechanism for this: the `else` clause of a loop. The reviewer also warns that the `else` clause is easy to misread, so the team needs a clear rule for when it runs.

## Loop completion, break, and loop else

### The rule in one sentence

The Python tutorial states the rule directly. In a `for` or `while` loop, the `break` statement may be paired with an `else` clause. If the loop finishes without executing the `break`, the `else` clause runs. If the loop ends because of a `break`, the `else` clause does not run.

The tutorial also explains the two loop types. In a `for` loop, the `else` clause runs after the loop finishes its final iteration, when no `break` has happened. In a `while` loop, it runs after the loop condition becomes false. In both cases, a `break` skips the `else` block.

### Other ways to leave the loop

The tutorial adds that other ways of ending the loop early also skip the `else` clause. A `return` statement leaves the function, so the `else` block never runs. A raised exception that is not handled inside the loop has the same effect. Only the normal end of the loop, or the end of the loop after a condition becomes false, leads to the `else` block.

### Empty iterables

A `for` loop over an empty sequence never runs its body. The loop still ends normally, with no `break`. The `else` block runs in that case. Many learners expect the `else` to be skipped for an empty loop, so check this case when you trace code.

### The else clause is not an if-else

The `else` clause belongs to the loop, not to an `if` statement inside it. The reference manual describes the syntax as part of the `for` and `while` statements. The tutorial gives a useful picture. Imagine a sequence of `if` checks inside the loop. Each time the condition is true, a `break` happens. If the condition is never true, the `else` clause outside the loop runs.

The tutorial also compares this `else` with the `else` of a `try` statement. A `try` statement's `else` runs when no exception occurs. A loop's `else` runs when no `break` occurs. This is a good way to remember the rule.

### When to use it

Use a loop `else` when the loop is a search or a retry, and the failure case needs one action. A plain flag does the same job, but the `else` form keeps the success and the failure paths close together. Do not use it when the code is hard to read for the next developer. A comment helps, and so does a named function.

## Verify the search result on exhausted iterables

The first example is a search. The `else` block handles the case where the host is not in the list.

```python
def find_host(hosts, target):
    for host in hosts:
        if host == target:
            print("found", host)
            break
    else:
        print("not found:", target)

find_host(["web01", "db01"], "db01")    # found db01
find_host(["web01", "db01"], "app01")   # not found: app01
```

In the first call, `db01` is the second item. The `if` matches on the second iteration, so the `break` runs and the `else` block is skipped. In the second call, no item matches. The loop finishes its final iteration without a `break`, so the `else` block runs.

The second example is a retry. It uses a `while` loop, and it reads a list of health checks, one per try. The `checks` list stands in for real network calls.

```python
def wait_for_service(checks, limit):
    tries = 0
    while tries < limit:
        if checks[tries]:
            print("up after", tries + 1, "tries")
            break
        tries += 1
    else:
        print("still down after", limit, "tries")

wait_for_service([False, False, True], 5)   # up after 3 tries
wait_for_service([False, False], 2)         # still down after 2 tries
```

Trace the first call step by step:

1. `tries` is 0. The `while` condition `0 < 5` is true. `checks[0]` is `False`, so the `if` is skipped. `tries` becomes 1.
2. `tries` is 1. The condition `1 < 5` is true. `checks[1]` is `False`. `tries` becomes 2.
3. `tries` is 2. The condition is true. `checks[2]` is `True`. The `print` shows `up after 3 tries`, because `tries + 1` is 3. The `break` runs.
4. The loop ends because of the `break`. The `else` block is skipped.

Trace the second call:

1. `tries` is 0. `checks[0]` is `False`. `tries` becomes 1.
2. `tries` is 1. `checks[1]` is `False`. `tries` becomes 2.
3. `tries` is 2. The condition `2 < 2` is false, so the loop ends without a `break`.
4. The `else` block runs and prints `still down after 2 tries`.

The index `checks[tries]` is safe in both calls, because `tries` is always less than `limit`, and `limit` is the length of the list in these examples. In production code, check that the list is long enough before you index it.

The third example shows the empty case, which the exam often uses:

```python
for item in []:
    print("never printed")
else:
    print("runs, because the loop finished without a break")
```

The output is the single line from the `else` block.

## Comparison: loop else versus a flag and an if

| Approach | Code shape | Runs on normal finish | Runs after break | Typical use |
|---|---|---|---|---|
| Loop `else` | `else:` after the loop | yes | no | search or retry with one failure action |
| Flag variable | `found = False` plus a check after the loop | you check the flag | you check the flag | when the flag is needed later |
| `try` `else` | `else:` after `try` | when no exception occurs | not applicable | run code only when an operation succeeds |

## Verify that exhaustion differs from a successful break

The [Python tutorial's loop else example](https://docs.python.org/3/tutorial/controlflow.html#else-clauses-on-loops) finds the first divisor for each candidate and uses the loop else when the inner search exhausts. Adapt that control flow to selected work items.

```python
def find_ready(states):
    for index, state in enumerate(states):
        if state == "ready":
            break
    else:
        return None
    return index

assert find_ready(["ready", "ready"]) == 0
assert find_ready(["wait", "ready"]) == 1
assert find_ready(["wait"]) is None
assert find_ready([]) is None
print(find_ready(["wait", "ready"]))
```

Matching at index zero is distinct from exhausting the input, so the caller should compare the result with `None` if zero is a valid position. The empty sequence also exhausts, which means the else suite returns without trying to read an unassigned index. The test for an empty list protects against a future edit that moves the final return into the else suite. A similar while loop reaches its else suite when the condition becomes false rather than when an iterable emits its last value, but an executed break skips the else suite in both forms.

```oca-walkthrough
{
  "id": "pcap-l-5-2-2-flow",
  "mode": "flow",
  "platform": "Python language and tools",
  "title": "Trace the outcomes of a loop search",
  "caption": "Illustrative trace of the runnable CPython example.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "event0",
      "label": "Match at position zero"
    },
    {
      "id": "event1",
      "label": "Exhaust a nonmatching list"
    },
    {
      "id": "event2",
      "label": "Start with no values"
    }
  ],
  "edges": [
    {
      "from": "event0",
      "to": "event1",
      "label": "next"
    },
    {
      "from": "event1",
      "to": "event2",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Match at position zero",
      "note": "The first ready value causes break and the loop skips its else suite.",
      "activeNodes": [
        "event0"
      ]
    },
    {
      "label": "Exhaust a nonmatching list",
      "note": "The final nonmatching iteration finishes without break, so else returns None.",
      "activeNodes": [
        "event1"
      ]
    },
    {
      "label": "Start with no values",
      "note": "An empty iterable also exhausts normally. The body never assigns an index.",
      "activeNodes": [
        "event2"
      ]
    }
  ]
}
```

## Keep the loop's else aligned with its loop

1. **Reading the `else` as belonging to an `if`.** The indentation tells you which statement owns the `else`. In a loop, it belongs to the loop.
2. **Expecting the `else` to run after a `break`.** A `break` always skips the loop `else`. Use the `else` for the case where nothing was found.
3. **Forgetting that `return` skips the `else`.** A function that returns from inside the loop does not reach the `else` block.
4. **Assuming an empty loop skips the `else`.** An empty iterable finishes without a `break`, so the `else` runs.
5. **Writing a long `else` block.** A short failure action is clear. A long block makes the success path hard to find, so move the logic into a function.

## Trace loop completion, break, and loop else for the exam

- Decide whether the `else` block of a `for` or `while` loop runs, given the presence of `break`, `return` and empty iterables.
- Trace a `while` loop with a `break` and an `else`, including the value of the counter at each step.
- Recognise the `else` as part of the loop syntax, not part of an inner `if`.
- Choose a loop `else` for search and retry code, and explain why it is a good fit.

## Review the loop completion, break, and loop else contract

- The `else` block of a `for` or `while` loop runs when the loop ends without a `break`.
- A `break` skips the loop `else`, and so does a `return` or an unhandled exception.
- In a `for` loop, the `else` runs after the final iteration. In a `while` loop, it runs when the condition becomes false.
- An empty iterable finishes without a `break`, so its `else` block runs.
- Use the loop `else` for search and retry logic with one failure action.
- Trace the counter and the condition at each step before you decide which block runs.
