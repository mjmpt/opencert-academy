---
id: pcep-l-3.4.1
exam: pcep
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCEP-30-02; PCEP-30-02 still described on its own page, retirement date to confirm)"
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

## Scenario

A help desk keeps an inventory of laptops. Each laptop has an asset tag, a model and an assigned user. Today's script stores them in three parallel lists, and one day an engineer sorts one list and breaks the link between tag and user. A colleague suggests a dictionary: look up a laptop by its asset tag and read all its data from one place. This lesson covers how to build, read and change dictionaries, and how to loop over them.

## What you need to know

### Key-value pairs

A **dictionary** (`dict`) stores **pairs**. Each pair has a **key** and a **value**. You use the key to find the value, the way you use a word to find its meaning in a dictionary. It is written with curly braces, with a colon between key and value:

```python
laptop = {"tag": "LT-104", "model": "X13", "user": "ana"}
empty = {}
```

The empty dictionary is `{}`, or `dict()`. Rules for the contents:

- **Keys are unique.** If a key is written twice, the last value wins.
- Keys must be **hashable**, which means their hash value stays stable and they can be compared for equality. Strings and numbers are common hashable keys; tuples are hashable when all their elements are hashable. Lists and dictionaries are unhashable.
- **Values** can be anything, including lists and other dictionaries, and may repeat.
- Dictionaries **keep the order** in which the keys were first inserted. Python guarantees this in current versions, but you do not index a dictionary by position.

### Reading values

`laptop["model"]` returns `"X13"`. A key that does not exist raises a **`KeyError`**. Two safer ways exist:

- `laptop.get("phone")` returns `None` when the key is missing, and `laptop.get("phone", "none")` returns the second argument as a default.
- `"phone" in laptop` tests whether a **key** exists. `in` and `not in` look at keys, not at values.

`len(laptop)` is the number of pairs.

### Adding, updating and removing

The same assignment form adds a new pair or replaces an existing value:

```python
laptop["location"] = "Lisbon"
laptop["user"] = "bruno"
```

The first line adds a new key. The second changes the value of the existing key `user`. `update()` can apply several changes at once from another dictionary. To remove:

| Tool | Effect |
|---|---|
| `del d[key]` | Removes the pair, `KeyError` if the key is missing |
| `d.pop(key)` | Removes the pair and returns its value, `KeyError` if missing |
| `d.pop(key, default)` | Same, but returns the default if the key is missing |
| `d.clear()` | Removes every pair |

### Iterating

A `for` loop over a dictionary gives its **keys**. Three methods give other views:

- `d.keys()` gives the keys.
- `d.values()` gives the values.
- `d.items()` gives `(key, value)` pairs, which a loop can unpack into two variables.

```python
for key, value in laptop.items():
    print(key, "=", value)
```

The views reflect later changes to the dictionary. Never add or remove keys while looping over the dictionary itself, because Python raises a `RuntimeError`. Changing the value of an existing key is fine.

### Choosing the data structure

| Structure | Lookup | Best for |
|---|---|---|
| List | By position | Ordered sequence of similar items |
| Tuple | By position | Fixed record |
| Set | Membership only | Unique values |
| Dictionary | By key | Data with names, fast lookup by identifier |

### Dictionaries compared with lists

A list finds an element by position, and you need to remember that position. A dictionary finds a value by a name that you choose, such as an asset tag, a host name or a user id. When the data has labels, the dictionary is easier to read: `laptop["user"]` says what it means, while `laptop[2]` does not. Lookup by key is also fast even for large dictionaries, for the same reason as set membership: Python uses a hash of the key to find the pair. The cost is that dictionaries use more memory than lists, and keys must be unique and hashable.

### Building dictionaries from other data

`dict()` builds a dictionary from pairs. `dict([("a", 1), ("b", 2)])` gives `{'a': 1, 'b': 2}`, and keyword arguments work for simple string keys: `dict(tag="LT-104", user="ana")`. The built-in `zip()` pairs two lists, so `dict(zip(tags, users))` turns two parallel lists into one dictionary, which is exactly the repair for the problem in the scenario. The `update()` method merges another dictionary into the current one: existing keys receive the new value, and new keys are added.

## How it works in practice

The laptop record in use:

```python
laptop = {"tag": "LT-104", "model": "X13", "user": "ana"}

print(laptop["model"])
print(laptop.get("phone"))
print(laptop.get("phone", "none"))
print("user" in laptop, "ana" in laptop)

laptop["location"] = "Lisbon"
laptop["user"] = "bruno"
del laptop["model"]
print(laptop)
print(len(laptop))
```

The output is:

```
X13
None
none
True False
{'tag': 'LT-104', 'user': 'bruno', 'location': 'Lisbon'}
3
```

`"ana" in laptop` is `False`, because `ana` is a value, and `in` tests keys. After the assignments, `user` holds `bruno`, `location` is a new key, and `model` is gone.

Reading a key that does not exist:

```python
print(laptop["phone"])
```

stops with `KeyError: 'phone'`. Using `get` avoids that.

A dictionary of dictionaries, a typical inventory shape:

```python
inventory = {
    "LT-104": {"model": "X13", "user": "ana"},
    "LT-105": {"model": "X15", "user": "carla"},
}

print(inventory["LT-105"]["user"])
for tag, data in inventory.items():
    print(tag, data["model"])
```

The first line prints `carla`. The loop prints `LT-104 X13` and `LT-105 X15`. Two indexes in a row follow the same rule as for nested lists: outer key first.

Counting with a dictionary, a classic pattern:

```python
words = ["up", "down", "up", "up", "down", "idle"]
counts = {}

for word in words:
    if word in counts:
        counts[word] += 1
    else:
        counts[word] = 1

print(counts)
```

The output is `{'up': 3, 'down': 2, 'idle': 1}`. A shorter form is `counts[word] = counts.get(word, 0) + 1`.

The three views:

```python
stock = {"cable": 40, "switch": 6}
print(list(stock.keys()))
print(list(stock.values()))
print(list(stock.items()))
```

The output is `['cable', 'switch']`, `[40, 6]` and `[('cable', 40), ('switch', 6)]`.

Removing with a default:

```python
print(stock.pop("router", 0))
print(stock.pop("cable"))
print(stock)
```

The first call returns the default `0` because the key is missing. The second returns `40`, and the dictionary becomes `{'switch': 6}`.

## Common pitfalls

- **Reading a missing key with brackets.** `d["x"]` raises `KeyError`. Use `get()` or test with `in`.
- **Testing a value with `in`.** `in` looks only at keys. Use `value in d.values()` for values.
- **Using a list as a key.** Keys must be hashable. Use a tuple.
- **Thinking duplicate keys are kept.** Only one pair exists per key, and the last value written wins.
- **Changing the number of keys while looping over the dictionary.** It raises `RuntimeError`. Loop over `list(d)` or build a new dictionary.
- **Writing `{}` and expecting a set.** `{}` is an empty dictionary. Use `set()` for an empty set.

## Exam focus

- Create empty and populated dictionaries and read values by key.
- Test for keys with `in` and `not in`, and use `get()` to avoid `KeyError`.
- Add new pairs, change values and remove pairs with `del` and `pop()`.
- Iterate through `keys()`, `values()` and `items()`, and unpack key and value in a `for` loop.
- Trace code that counts or groups data with a dictionary.

## Summary

- A dictionary maps unique, hashable keys to values.
- `d[key]` reads a value and raises `KeyError` if the key is missing. `d.get(key)` returns `None` or a default instead.
- `in` and `not in` test keys.
- Assignment adds or replaces a pair, and `del` and `pop()` remove one.
- A `for` loop gives keys. `values()` and `items()` give values and key-value pairs.
- Do not add or remove keys while looping over the dictionary.
