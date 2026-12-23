---
id: pcep-l-5.2.3
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-5.2.3]
lang: en
title: "The random module"
summary: "random(), randint(), choice(), sample() and shuffle(), what pseudorandom means, how seed() makes results repeatable, and the errors for empty sequences and oversized samples."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/random.html
    title: "random module (Python Library Reference)"
    checked: 2026-12-23
    expect: ["random()", "randint", "choice", "sample", "shuffle", "seed"]
  - url: https://docs.python.org/3/tutorial/modules.html
    title: "Modules (Python Tutorial)"
    checked: 2026-12-23
    expect: ["import"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-23
    expect: ["sequence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief QA Automation Ticket: Reproducing a Flaky Randomized Canary Test
A QA engineer builds a canary script that picks three distinct hosts from a 20-server pool, simulates failure probabilities, and shuffles test execution order. When test run #412 uncovers a race condition, the team cannot reproduce it because every run selects different hosts. Python's standard **`random`** module powers simulations and sampling, while **`random.seed()`** turns any failing randomized run into an exact, replayable sequence.
:::

## Pseudorandomness, seeding, and security boundaries

Computers execute deterministic algorithms, so `random` produces **pseudorandom** numbers derived mathematically from an internal state initialized by a **seed**:
- **Default behavior (no `seed()` call)**: Python initializes the generator from OS entropy / system time, producing a different sequence on every run.
- **Deterministic replay (`random.seed(n)`)**: passing a fixed seed (such as `42`) guarantees the **exact same sequence** on every run and every call after resetting that seed. Logging the seed on test startup lets engineers replay flaky QA failures on demand.
- **Not cryptographically secure**: never use `random` to generate passwords, API keys, or session tokens; Python provides the **`secrets`** module for security-sensitive randomness.

## Core `random` functions and exact bounds

| Function call | Output type & exact bounds | Key exam detail |
|---|---|---|
| **`random.random()`** | `float` in **`[0.0, 1.0)`** (`0.0 <= x < 1.0`) | Can return `0.0`; **never** returns `1.0` |
| **`random.randint(a, b)`** | `int` in **`[a, b]`** (**both ends INCLUDED**) | Only common Python function with an **inclusive** upper bound |
| **`random.randrange(start, stop[, step])`** | `int` in **`[start, stop)`** (`stop` excluded) | Matches `range()` rules; `randrange(6)` returns `0..5` |
| **`random.choice(seq)`** | One item from non-empty sequence (`list`, `tuple`, `str`) | Raises **`IndexError`** on empty sequence `[]` |
| **`random.sample(pop, k)`** | New **`list`** of `k` **distinct** positions (no repeats) | Raises **`ValueError`** if `k > len(pop)`; original untouched |
| **`random.shuffle(lst)`** | Reorders mutable `list` **in place**, returns **`None`** | Assigning `x = random.shuffle(lst)` sets `x` to `None` |
| **`random.seed(val)`** | Returns `None`; resets PRNG state | Identical seed -> identical future outputs |

### Subtle differences tested heavily on PCEP-30-03

1. **`randint(1, 6)` vs `randrange(1, 6)`**: `randint(1, 6)` can produce `1, 2, 3, 4, 5, 6`; `randrange(1, 6)` excludes `6` and only produces `1, 2, 3, 4, 5`.
2. **`choice()` vs `sample()`**: calling `random.choice(servers)` three times **can pick the same server twice** (sampling *with* replacement). `random.sample(servers, 3)` draws 3 distinct positions (*without* replacement) and also works directly on `range(1, 50)` without building a giant list first.
3. **`shuffle()` mutates in place like `list.sort()`**: to shuffle without modifying the original list (or to shuffle an immutable tuple), either copy first (`copy = items[:]; random.shuffle(copy)`) or call `random.sample(items, len(items))`.

## Reproducible QA sampling and property checks in practice

```python
import random

servers = ["web1", "web2", "web3", "db1", "db2", "cache1"]

# 1. Reproducible draw using a logged seed
random.seed(7)
first_rolls = [random.randint(1, 6) for _ in range(5)]
random.seed(7)
second_rolls = [random.randint(1, 6) for _ in range(5)]
print(first_rolls == second_rolls)           # True

# 2. Unique canary trio & in-place shuffle
trio = random.sample(servers, 3)
print(len(trio), len(set(trio)))             # 3 3 (guaranteed unique)

cases = ["t1", "t2", "t3", "t4"]
ret = random.shuffle(cases)
print(ret, sorted(cases))                    # None ['t1', 't2', 't3', 't4']

# 3. Scaling random() for probability thresholds (5% simulated error rate)
random.seed(1)
faults = 0
for _ in range(1000):
    if random.random() < 0.05:
        faults += 1
print(faults > 0)                            # True

# 4. Expected errors on empty / oversized calls
try:
    random.choice([])
except IndexError:
    print("Empty sequence")

try:
    random.sample([1, 2, 3], 5)
except ValueError:
    print("Sample size k exceeds population")
```

### Testing code that relies on `random`

Two habits make randomized scripts testable: (1) fix the seed (`random.seed(42)`) inside unit tests for exact assertions, and (2) assert **invariants** (bounds `1 <= roll <= 6`, uniqueness `len(set(trio)) == 3`, and element preservation `sorted(cases) == original_sorted`) so tests remain meaningful across any seed.

:::predict Predict before running: what does this snippet print?
```python
import random
items = [10, 20, 30]
res = random.shuffle(items)
print(res, len(items))
```
It prints **`None 3`**. `random.shuffle(items)` reorders `items` in place and returns `None`, keeping all 3 original elements intact.
:::

## Draw distinct test cases without modifying the population

The [Python random library examples](https://docs.python.org/3/library/random.html#examples) contrast selecting from a population with replacement and sampling without replacement. The [sample function reference](https://docs.python.org/3/library/random.html#random.sample) specifies that the original population stays unchanged. The following exercise uses synthetic ticket IDs and a dedicated `Random` instance for a QA fixture. It does not use randomness for account or security decisions.

```python
import random

population = ["R14", "R15", "R16", "R17"]
generator = random.Random(12)
selected = generator.sample(population, 3)
assert len(selected) == 3
assert len(set(selected)) == 3
assert set(selected).issubset(population)
assert population == ["R14", "R15", "R16", "R17"]
assert random.Random(12).sample(population, 3) == selected
print(len(selected), len(population))
```

This fixture seeds a separate generator so that unrelated uses of the module-level generator do not consume its state. It asserts the selection size, the fact that a population with distinct members yields distinct selections, and the condition that each selected item belongs to the source. It also checks that the original list has the same order and length. The two identical generator configurations make their first sample the same within the running Python environment. The expected printed counts are 3 and 4. No specific list order is required for the QA report.

| Request | Documented operation | What to check |
|---|---|---|
| Select a fixed number of distinct positions | `sample(population, 3)` | Output length, source membership, source unchanged |
| Select one item on each independent call | `choice(population)` | Repeated calls may return the same item |
| Rearrange a mutable list | `shuffle(population)` | The list changes in place and retains its members |
| Request more sampled positions than exist | `sample(population, 5)` | Raises `ValueError` when only four positions exist |

Distinct positions may still contain equal values when the original list contains duplicated IDs. The uniqueness assertion above relies on the explicit four distinct labels. A report that must select distinct ticket IDs should first validate or deduplicate the population under a stated policy. Include a size-zero case and an oversize request so the behavior at both ends is visible.

An exact seeded sample is useful as a fixture when the runtime version, population order, and sequence of calls are controlled. In general tests, prefer the documented properties of the API and keep the seed as reproduction evidence. The [reproducibility notes](https://docs.python.org/3/library/random.html#notes-on-reproducibility) explain which guarantees apply across Python versions. The sample algorithm and a fixed human-facing order do not need to be part of this fixture's contract.

Keep the original ordered population near a test failure report. Sampling a list sorted in a different order with the same seed can produce different labels, because the sequence of selected positions is applied to different values. That is a data change even when no code in the sampling call changed.

:::warning Common `random` module traps on PCEP-30-03
- **Assuming `randint(1, 6)` excludes `6`**: `randint(a, b)` **includes both `a` and `b`**; `randrange(1, 6)` excludes `6`.
- **Assigning `mixed = random.shuffle(items)`**: leaves `mixed` equal to `None`; `shuffle()` mutates `items` in place.
- **Calling `random.seed(42)` inside a loop**: resets the generator on every iteration, emitting the exact same number every single time.
- **Expecting `random.random()` to return `1.0`**: its range is half-open `[0.0, 1.0)`, strictly less than `1.0`.
- **Confusing `choice([])` (`IndexError`) with `sample([1, 2], 5)` (`ValueError`)**: memorize both exact exception classes.
- **Using `random` for passwords or auth tokens**: pseudorandom generators are predictable; use the `secrets` module instead.
:::

:::exam-lens PCEP objective 5.2.3 `random` module checklist
- Explain pseudorandom generation, why `random.seed(n)` reproduces exact sequences, and why `secrets` (not `random`) is required for security tokens.
- Predict exact bounds and return types for `random()` (`[0.0, 1.0)`), `randint(a, b)` (inclusive), `randrange(stop)` (exclusive), `choice(seq)`, `sample(seq, k)` (unique, new list), and `shuffle(lst)` (in-place, returns `None`).
- Recognize `IndexError` from `choice([])` and `ValueError` from `sample(seq, k)` when `k > len(seq)`.
:::
