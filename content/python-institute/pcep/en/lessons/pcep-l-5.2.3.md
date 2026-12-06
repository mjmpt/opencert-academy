---
id: pcep-l-5.2.3
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
objective_ids: [pcep-5.2.3]
lang: en
title: "The random module"
summary: "random(), randint(), choice(), sample() and shuffle(), what pseudorandom means, how seed() makes results repeatable, and the errors for empty sequences and oversized samples."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/random.html
    title: "random module (Python Library Reference)"
    checked: 2026-12-05
    expect: ["random()", "randint", "choice", "sample", "shuffle", "seed"]
  - url: https://docs.python.org/3/tutorial/modules.html
    title: "Modules (Python Tutorial)"
    checked: 2026-12-05
    expect: ["import"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-05
    expect: ["sequence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A QA engineer must pick three test servers at random from a pool of twenty, roll a six-sided die in a simulation, and shuffle a list of test cases. When a test fails, the team needs to run exactly the same random selection again to reproduce the problem, and the results keep changing. The `random` module generates the values, and `seed()` is the switch between "different every time" and "repeatable".

## What you need to know

### Pseudorandom numbers

A computer follows exact rules, so it cannot produce truly random numbers by itself. The `random` module uses an algorithm that produces a sequence of numbers that **looks** random. This is called **pseudorandom**. The sequence depends on a starting value, the **seed**. By default Python seeds the generator from system data, such as the time or the operating system's randomness, so each run is different. The module is not suitable for passwords or security tokens, where the `secrets` module belongs.

### The main functions

| Call | Returns |
|---|---|
| `random.random()` | A float `x` with `0.0 <= x < 1.0` |
| `random.randint(a, b)` | An integer from `a` to `b`, **both included** |
| `random.randrange(stop)` | An integer from `0` up to, not including, `stop` |
| `random.choice(seq)` | One element chosen from a non-empty sequence |
| `random.sample(seq, k)` | A list of `k` **different** elements (no repeats) |
| `random.shuffle(lst)` | Mixes a list **in place** and returns `None` |
| `random.seed(n)` | Initializes the generator |

Details to remember:

- `random()` never returns exactly 1.0, but it can return 0.0.
- `randint(1, 6)` can return 1, 6 and everything in between. It is the only common function where the upper limit is included.
- `choice([])` raises `IndexError`, because there is nothing to choose.
- `sample(items, k)` raises `ValueError` if `k` is larger than the number of items. It does not change the original list, and each position is used at most once. Choosing with `choice` several times can repeat an element.
- `shuffle` changes the list itself and returns `None`, as `list.sort` does. A line such as `mixed = random.shuffle(items)` leaves `mixed` as `None`. To keep the original, shuffle a copy, or use `sample(items, len(items))`.

### Seeding

`random.seed(value)` puts the generator in a known state. The same seed gives the **same sequence** of results every time:

```python
random.seed(42)
print(random.random())
```

This prints `0.6394267984578837` on any run. Calling `random.seed(42)` again restarts the sequence, so the next `random()` gives the same value again. Seeds make tests reproducible and let you share a failing case. Without a call to `seed`, the sequence is different on each run.

### Scaling the output

Because `random()` gives a float from 0 to 1, you can scale it: `random.random() * 10` gives a float below 10. For integers use `randint` or `randrange`. To pick an element by index, `items[random.randrange(len(items))]` has the same effect as `choice`.

### Using random with collections

The functions that take a sequence work with lists, tuples and strings: `random.choice("abc")` returns one character, and `random.sample(range(1, 50), 6)` draws six different numbers from 1 to 49, which is the shape of a lottery draw. `sample` accepts a `range` directly, so you do not need to build a long list first. If you need to pick by weight, or draw with repeats, other functions exist in the module, but they are outside this exam.

### Testing code that uses random values

Random output makes a program hard to test, because the expected value changes every run. Two techniques help. First, call `random.seed(n)` at the start of the test so the sequence is fixed. Second, test properties instead of exact values: the result of `randint(1, 6)` is always between 1 and 6, a sample has no duplicates, and a shuffled list has the same elements as the original. Both techniques appear in the examples above. In real projects, a failing random test is far more useful when the seed is printed in the log, because anyone can then replay it.

## How it works in practice

Choosing test servers and rolling a die:

```python
import random

servers = ["web1", "web2", "web3", "db1", "db2", "cache1"]

pick = random.choice(servers)
trio = random.sample(servers, 3)
roll = random.randint(1, 6)

print(pick in servers)
print(len(trio), len(set(trio)))
print(1 <= roll <= 6)
```

The output is `True`, then `3 3`, then `True`. The sample has three elements and no duplicates. The actual names differ from run to run, which is why the checks here test properties and not the names.

Making a run repeatable:

```python
import random

random.seed(7)
first = [random.randint(1, 6) for _ in range(5)]

random.seed(7)
second = [random.randint(1, 6) for _ in range(5)]

print(first == second)
```

The output is `True`. Resetting the seed restarts the sequence, so both lists hold the same five dice. Print the seed in the test log, and anyone can replay the run.

Shuffling in place:

```python
cases = ["a", "b", "c", "d"]
result = random.shuffle(cases)
print(result)
print(sorted(cases))
```

The first print shows `None`. The second shows `['a', 'b', 'c', 'd']`, because `sorted` puts the shuffled list back in order. The list `cases` itself is in a new random order after the call.

The two error cases:

```python
try:
    random.choice([])
except IndexError:
    print("nothing to choose")

try:
    random.sample([1, 2, 3], 10)
except ValueError:
    print("sample too large")
```

The output is `nothing to choose` and `sample too large`.

A probability simulation with a threshold:

```python
random.seed(1)
failures = 0
for _ in range(1000):
    if random.random() < 0.05:
        failures += 1
print(failures > 0)
```

A threshold of 0.05 means each check "fails" with a probability of about 5 percent, so over 1,000 checks about 50 failures are expected. The line prints `True`.

### Choosing the function

| Task | Function |
|---|---|
| A float between 0 and 1 | `random()` |
| A die roll, 1 to 6 | `randint(1, 6)` |
| One random element | `choice(seq)` |
| Several different elements | `sample(seq, k)` |
| Mix a list | `shuffle(list)` |
| Same results on every run | `seed(n)` |

## Common pitfalls

- **Expecting `randint(1, 6)` to stop at 5.** Both ends are included.
- **Assigning the result of `shuffle`.** It returns `None`. The list is changed in place.
- **Using `choice` repeatedly and expecting different elements.** Elements can repeat. Use `sample`.
- **Asking `sample` for more elements than exist.** It raises `ValueError`.
- **Calling `choice` on an empty list.** It raises `IndexError`.
- **Using `random` for security.** The numbers are predictable. Use `secrets` for tokens.
- **Seeding inside a loop.** The same value comes out every time.

## Exam focus

- Import `random` and generate floats with `random()` and integers with `randint()`.
- Select one element with `choice()` and several unique elements with `sample()`.
- Explain what pseudorandom means and how `seed()` makes results repeatable.
- Know the range of each function, including the included upper limit of `randint()`.
- Recognize the errors for empty sequences and samples that are too large.

## Summary

- The `random` module produces pseudorandom values from an algorithm and a seed.
- `random()` gives a float in `[0.0, 1.0)`, and `randint(a, b)` includes both limits.
- `choice()` picks one element, and `sample()` picks several different ones.
- `shuffle()` reorders a list in place and returns `None`.
- The same `seed()` gives the same sequence, which makes tests repeatable.
- The module is for simulations and games, not for passwords.
