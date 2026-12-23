---
id: pcap-l-5.2.1b
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-5.2.1]
lang: en
title: "Mapping, OR, AS and class patterns in match-case"
summary: "Matching dictionary payloads with mapping patterns, combining alternatives with OR and AS patterns, and matching objects with class patterns, with the syntax rules that the reference gives."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/reference/compound_stmts.html
    title: "Compound statements (Python language reference)"
    checked: 2026-12-23
    expect: ["An OR pattern matches each of its subpatterns in turn", "A mapping pattern contains one or more key-value patterns", "A class pattern represents a class and its positional and keyword arguments"]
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

## Event records arrive through several compatible formats

A platform team receives webhook events from the build server. Each event is a dictionary. A deploy event has a type, an environment and extra fields such as a build number. An alert event has a type and a level. The team needs one routing function that sends production and staging deploys to the release channel, sends critical alerts to the on-call pager, and ignores everything else. A second service sends typed point objects, and the team wants a quadrant check that uses the same `match` style. The first version uses nested `if` statements and `dict.get` calls. This lesson shows how mapping, OR, AS and class patterns replace that code, and which syntax rules the reference puts on them.

## Mapping, OR, AS, and class pattern constraints

### Mapping patterns

The reference manual describes a mapping pattern as one or more key-value patterns, with a syntax similar to a dictionary display. A mapping pattern succeeds when the subject is a mapping, every key in the pattern is present in the subject, and the pattern for each key matches the matching value. Extra keys in the subject are allowed. The pattern does not need to list every key.

A double star pattern, such as `**rest`, collects the keys that the pattern did not name. The reference says that at most one double star pattern may appear in a mapping pattern, and that it must be the last item. Duplicate literal keys in one pattern raise a `SyntaxError`, so the code is rejected before it runs.

The reference also explains that the mapping subject is read with the two-argument form of its `get()` method. A key that is only created by `__missing__` does not count as present.

### OR patterns

An OR pattern is two or more patterns separated by the vertical bar. The reference says that the OR pattern tries each subpattern in turn, from left to right, and succeeds as soon as one succeeds. If none of them succeeds, the OR pattern fails.

Two rules matter for the exam. Only the final subpattern may be irrefutable, which means it always matches. Each subpattern must bind the same set of names. If one alternative binds `x` and another binds `y`, the code is invalid. Alternatives that bind no names, such as literals or wildcards, are always valid.

### AS patterns

An AS pattern matches an OR pattern on its left side and then binds the whole subject to the name on its right side. The reference says that the name cannot be an underscore. For example, `case "prod" | "staging" as env:` checks the value, and if it passes, sets `env` to the value that matched.

### Class patterns

A class pattern names a class and then lists its keyword or positional arguments. The reference states that the subject must be an instance of the class, tested with `isinstance()`. If the subject is not an instance, the pattern fails. If a class pattern has keyword arguments, Python reads each attribute by name and matches the subpattern against it. If an attribute is missing, the pattern fails. Positional arguments are converted to keyword patterns with the class attribute `__match_args__`.

Built-in types such as `int` and `str` accept one positional subpattern that matches the whole subject. This is a special case that the reference describes separately.

## Route known mapping records and capture fields

The first example routes webhook events. It uses mapping patterns, an OR pattern with an AS pattern, and a double star pattern.

```python
def route(event):
    match event:
        case {"type": "deploy", "env": "prod" | "staging" as env, **rest}:
            return f"release channel: deploy to {env}, extra keys {sorted(rest)}"
        case {"type": "deploy", "env": env}:
            return f"deploy to unknown environment {env}"
        case {"type": "alert", "level": "high" | "critical"}:
            return "page on-call"
        case _:
            return "ignored"

print(route({"type": "deploy", "env": "staging", "build": 7}))
print(route({"type": "deploy", "env": "dev"}))
print(route({"type": "alert", "level": "critical"}))
print(route({"type": "alert", "level": "low"}))
print(route(["deploy"]))
```

Trace each call:

1. The first call has `type` equal to `"deploy"` and `env` equal to `"staging"`. The OR pattern matches `"staging"`, and the AS pattern binds `env` to `"staging"`. The double star pattern collects the remaining key, so `rest` is `{"build": 7}`. The output is `release channel: deploy to staging, extra keys ['build']`.
2. The second call has `env` equal to `"dev"`. The first case fails, because `"dev"` is not in the OR pattern. The second case matches any `env`, so it runs. The output is `deploy to unknown environment dev`.
3. The third call has `level` equal to `"critical"`. The first two cases fail on `type`. The third case matches. The output is `page on-call`.
4. The fourth call has `level` equal to `"low"`. No case matches, so the wildcard runs and the output is `ignored`.
5. The fifth call passes a list. A mapping pattern fails on a list, so the wildcard runs and the output is `ignored`.

The second example uses class patterns with a dataclass. Keyword patterns read the attributes `x` and `y`.

```python
from dataclasses import dataclass

@dataclass
class Point:
    x: int
    y: int

def quadrant(p):
    match p:
        case Point(x=0, y=0):
            return "origin"
        case Point(x=0, y=_) | Point(x=_, y=0):
            return "on an axis"
        case Point(x=x, y=y) if x > 0 and y > 0:
            return "first quadrant"
        case _:
            return "other"

print(quadrant(Point(0, 0)))     # origin
print(quadrant(Point(0, 5)))     # on an axis
print(quadrant(Point(3, 4)))     # first quadrant
print(quadrant(Point(-1, 2)))    # other
```

The second case is an OR pattern. Each alternative binds no names, so the rule about matching names is satisfied. The third case binds `x` and `y`, then uses a guard. The point `(-1, 2)` fails the guard, so it reaches the wildcard.

The following snippet shows two rules that are checked when the code is compiled:

```python
# SyntaxError: the two alternatives bind different names (x and y).
# case [x] | [y]:
#     pass

# SyntaxError: a literal key appears twice in one mapping pattern.
# case {"env": "prod", "env": "staging"}:
#     pass
```

## Comparison of pattern kinds

| Pattern | Subject it needs | Binds names | Typical use |
|---|---|---|---|
| Mapping `{"key": p}` | a mapping that has the key | from subpatterns and `**rest` | JSON or dictionary payloads |
| Sequence `[a, *b]` | a sequence of the right length | captures and `*rest` | command lines, tuples |
| OR `p1 \| p2` | any value that matches one alternative | must match the same names | several accepted literals |
| AS `p as name` | any value that matches `p` | `name` for the whole subject | keep the value and its parts |
| Class `Cls(attr=p)` | an instance of `Cls` with the attributes | captures in subpatterns | typed objects |

## Match a mapping with extra keys without losing the source

The [Python matching reference](https://docs.python.org/3/reference/compound_stmts.html#mapping-patterns) specifies that a mapping pattern tests the listed keys. The [AS pattern rules](https://docs.python.org/3/reference/compound_stmts.html#as-patterns) let a successful pattern also bind the whole subject. Adapt those features to a record with additional metadata.

```python
def label(event):
    match event:
        case {"state": ("open" | "ready"), "id": number} as source:
            return number, len(source)
        case _:
            return None

assert label({"state": "ready", "id": 18, "owner": "ops"}) == (18, 3)
assert label({"state": "closed", "id": 18}) is None
assert label({"state": "ready"}) is None
print(label({"state": "open", "id": 18}))
```

The first match captures the numeric identifier and the whole mapping, including the extra owner field. A mapping lacking the required ID fails the pattern. The state must satisfy one of the two literal alternatives, while the identifier is a capture even if its value has an unexpected type. If the application also requires an integer ID, add a guard or a suitable nested pattern and test that rule independently. Match success supports a known shape and value constraint. A general schema may require additional checks.

## Verify what a successful mapping pattern captures

1. **Expecting a mapping pattern to match an exact dictionary.** Extra keys are allowed. Use `**rest` only when you need the extra keys.
2. **Binding different names in OR alternatives.** Each alternative must bind the same names, or the code will not compile.
3. **Using an AS pattern with an underscore.** The name after `as` cannot be `_`.
4. **Forgetting the attribute name in a class pattern.** `Point(0, 0)` uses positional arguments that depend on `__match_args__`. Keyword patterns such as `Point(x=0, y=0)` read the attributes directly and are easier to check.
5. **Assuming a guard applies to every alternative.** A guard belongs to the whole case clause. It is evaluated after the full pattern matches, and it does not repeat for each OR alternative.

## Trace mapping, or, as, and class pattern constraints for the exam

- Decide whether a mapping pattern matches a given dictionary, including the rule about extra keys.
- Trace an OR pattern with an AS pattern and show which value the name receives.
- Recognise the `SyntaxError` for OR alternatives that bind different names, and for duplicate literal keys.
- Predict the result of a class pattern with keyword arguments, including a failed guard.

## Review the mapping, or, as, and class pattern constraints contract

- A mapping pattern matches when every named key is present and its pattern matches. Extra keys are allowed.
- A double star pattern collects the other keys. It must be last, and only one may appear.
- An OR pattern tries its alternatives from left to right and must bind the same names in each.
- An AS pattern binds the whole subject to a name, and the name cannot be an underscore.
- A class pattern checks `isinstance()` and then matches attributes by keyword or by `__match_args__`.
- Guards run after the whole pattern matches, and a failed guard moves on to the next case.
