---
id: pcep-l-3.4.1
exam: pcep
exam_version: "PCEP-30-03 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcep-3.4.1]
lang: en
title: "Dictionaries"
summary: "Key-value pairs, reading with keys and get(), adding, updating and removing entries, membership on keys, and iterating with keys(), values() and items()."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/tutorial/datastructures.html
    title: "Data Structures (Python Tutorial)"
    checked: 2026-12-05
    expect: ["Dictionaries", "Looping Techniques"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python Library Reference)"
    checked: 2026-12-05
    expect: ["Mapping Types", "dict"]
  - url: https://docs.python.org/3/glossary.html
    title: "Glossary (Python documentation)"
    checked: 2026-12-05
    expect: ["mapping", "hashable"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Inventory Refactor: Replacing Fragile Parallel Lists with `dict`
A helpdesk script tracked laptop asset tags, models, and assigned users across three separate parallel lists. One sort on the tags list permanently scrambled who owned which laptop. Replacing parallel lists with a **dictionary (`dict`)** maps every unique asset tag directly to its record with fast hash-based key lookup and zero position-alignment fragility.
:::

## Creating dictionaries and key rules

A **`dict`** stores ordered **key: value** pairs written in `{key: value}` braces (empty dictionary: `{}` or `dict()`):

- **Keys must be unique and hashable**: strings, numbers, and immutable tuples work; lists and dicts raise `TypeError: unhashable type`. If the same key appears twice in a literal (`{"a": 1, "a": 2}`), **the last value wins** (`{"a": 2}`).
- **Values can be any type and may duplicate** (including lists and nested dictionaries).
- **Insertion order preserved** (Python 3.7+): dictionaries remember insertion order, though you still look up entries **by key**, never by numeric position (unless an integer happens to be an explicit key).
- Construct dicts cleanly from pairs or parallel lists: `dict([("a", 1), ("b", 2)])`, `dict(tag="LT-104", user="ana")`, or `dict(zip(tags, users))`.

## Reading, mutating, and removing dictionary entries

| Operation | Behavior on existing key | Behavior on missing key |
|---|---|---|
| `d[key]` | Returns value | Raises **`KeyError`** |
| `d.get(key)` / `d.get(key, default)` | Returns value | Returns **`None`** (or `default`) safely |
| `key in d` / `key not in d` | Tests **keys only** (`True`/`False`) | Never checks values (`val in d.values()` checks values) |
| `d[key] = val` | Overwrites existing value | Inserts new key-value pair |
| `d.update(other)` | Overwrites matching keys | Inserts new keys from `other` |
| `del d[key]` | Removes pair | Raises **`KeyError`** |
| `d.pop(key)` / `d.pop(key, default)` | Removes pair & returns value | Raises `KeyError` (or returns `default` if supplied) |
| `d.clear()` | Empties entire dict | Safe on empty dict |

## Iterating over `keys()`, `values()`, and `items()`

- `for k in d:` iterates over **keys** (identical to `for k in d.keys():`).
- `for v in d.values():` iterates over **values**.
- `for k, v in d.items():` unpacks every **`(key, value)` tuple** cleanly.
- **Never add or delete keys while iterating over `d` directly**: Python raises **`RuntimeError: dictionary changed size during iteration`**. Iterate over `list(d)` if you must delete keys mid-loop.

## Interactive Python 3 workbench: total inventory stock from a `dict`

Complete `inventory_lookup.py` below so it loops over every key in `stock`, adds `stock[item]` to `total`, and prints `48`:

```oca-lab
{
  "id": "pcep-l-3-4-1-dict-code",
  "type": "code",
  "lang": "python",
  "file": "inventory_lookup.py",
  "title": "Iterate Over Dictionary Keys and Sum Values",
  "prompt": "Fix inventory_lookup.py so the loop looks up each key's quantity in stock (stock[item]), adds it to total, and prints 48.",
  "trademark": "Browser-based Python 3 practice workbench. Python is a registered trademark of the Python Software Foundation. OpenCert Academy is not affiliated with the Python Software Foundation or Python Institute.",
  "starter": "stock = {\"cable\": 40, \"switch\": 6, \"router\": 2}\ntotal = 0\nfor item in stock:\n    total += 1\nprint(total)",
  "hint": "Look up each key's value inside the loop: total += stock[item]",
  "diagnostics": [
    { "match": "total\\s*\\+=\\s*1", "why": "Adding 1 counts the number of keys (3) instead of summing their values (48). Use total += stock[item]." }
  ],
  "tests": [
    {
      "name": "Sums stock[item] across all keys and prints 48",
      "mustMatch": "stock\\[item\\]",
      "expectOutput": "48",
      "okMsg": "Summed all dictionary values cleanly: 40 + 6 + 2 = 48.",
      "failMsg": "Add stock[item] inside the loop so stdout prints exactly 48."
    }
  ]
}
```

## Nested dictionaries and frequency counting in practice

```python
# Nested inventory lookup (outer key first, then inner key)
inventory = {
    "LT-104": {"model": "X13", "user": "ana"},
    "LT-105": {"model": "X15", "user": "carla"},
}
print(inventory["LT-105"]["user"])   # carla

# Frequency-counting idiom using .get()
statuses = ["up", "down", "up", "up", "down", "idle"]
counts = {}
for s in statuses:
    counts[s] = counts.get(s, 0) + 1
print(counts)                        # {'up': 3, 'down': 2, 'idle': 1}
```

### Dynamic dictionary views and safe copying

In Python 3, `d.keys()`, `d.values()`, and `d.items()` do not return static lists; they return **live view objects** backed by the dictionary. If you assign `kview = stock.keys()` and then add `stock["firewall"] = 4`, inspecting `list(kview)` immediately includes `"firewall"`. Because views reflect live mutations, mutating a dictionary's keys while iterating directly over `d` or `d.keys()` raises `RuntimeError: dictionary changed size during iteration`. Whenever a loop must add or remove entries, snapshot the keys first with `for k in list(stock.keys()):`.

Like lists, `alias = stock` creates a second reference to the **exact same dictionary**, whereas `clone = stock.copy()` (or `dict(stock)`) creates a shallow copy of the outer mapping. When combining two dictionaries in Python 3.9+, `merged = defaults | overrides` creates a brand-new dictionary where keys in `overrides` replace matching keys from `defaults` without mutating either input, while `defaults.update(overrides)` mutates `defaults` in place and returns `None`.

:::predict Predict before running: what does this snippet print?
```python
laptop = {"tag": "LT-104", "user": "ana", "user": "bruno"}
print("ana" in laptop, "user" in laptop, laptop.get("phone", "N/A"))
```
It prints **`False True N/A`**. First, duplicate key `"user"` keeps only the last value `"bruno"`. Second, `"ana" in laptop` checks **keys** (not values), returning `False`. Third, `get("phone", "N/A")` returns `"N/A"` without raising `KeyError`.
:::

:::warning Common dictionary pitfalls on PCEP-30-03
- **Using `d[missing]` when a key might be absent**: raises `KeyError`; use `d.get(key, default)` or test `if key in d:`.
- **Testing `value in d` expecting value lookup**: `in` searches **keys only**; write `value in d.values()` for values.
- **Using a `list` as a dictionary key**: lists are unhashable (`TypeError`); convert to a `tuple`.
- **Deleting or adding keys while iterating `for k in d:`**: raises `RuntimeError`; iterate over `list(d.keys())` instead.
- **Forgetting that duplicate literal keys overwrite silently**: `{"a": 1, "a": 2}` has `len == 1`.
:::

:::exam-lens PCEP objective 3.4.1 dictionary checklist
- Build, read (`d[k]` vs `d.get(k, default)`), update (`d[k] = v`, `update()`), and remove (`del`, `pop`) dictionary entries cleanly.
- Remember `in` tests keys, duplicate keys keep the last value, keys must be hashable, and `len(d)` counts pairs.
- Iterate over `keys()`, `values()`, and `items()` (unpacking `k, v`), trace nested dicts, and implement frequency counting with `.get(k, 0) + 1`.
:::
