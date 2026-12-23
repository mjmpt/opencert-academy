---
id: pcpp1-l-016
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.8
lang: en
title: Extending dict for explicit configuration defaults
summary: Use a dict subclass when missing-key behavior must be specialized without changing ordinary lookup semantics.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/collections.html
  title: Container datatypes
  checked: '2026-12-23'
  expect:
  - defaultdict
  - dict subclass
- url: https://docs.python.org/3/reference/datamodel.html
  title: Data model
  checked: '2026-12-23'
  expect:
  - special method names
  - Every object has an identity, a type and a value
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A configuration map needs a default that does not insert

A desktop inventory tool reads optional per-site configuration from dictionaries. Older site files omit the `region` key, so reports need a visible fallback. Operators also need to tell whether a value came from the file or was supplied by the default rule.

## Dictionary lookup, missing values, and insertion

### Dictionary subclassing preserves familiar lookup

A class that inherits from `dict` can reuse dictionary operations such as key lookup, iteration, assignment, and membership testing. It can override a specific method where domain behavior differs. The standard library's `collections` documentation also presents `defaultdict` as a `dict` subclass that calls a factory for missing values. These examples show that built-in containers can be extended for a focused purpose.

The special method `__missing__` is the hook used by a dictionary when `d[key]` does not find a key. A subclass can define this method to calculate or return a missing value. This does not mean every lookup-like method behaves identically. For ordinary dictionaries, `get()` returns its supplied fallback (or `None`) when a key is absent; it does not invoke `__missing__`. Membership testing also checks whether a key is stored, not whether the subclass could synthesize a value.

### Defaults can be generated or merely reported

`defaultdict` is useful when a missing key should cause a value from a factory to be created and stored, such as a new empty list for grouping. For configuration reporting, silently inserting a default during a read can obscure the difference between source data and fallback policy. A custom subclass may instead return a calculated fallback without storing it. The exact policy should match whether a read is supposed to mutate configuration.

This distinction also guides serialization and display. If a method returns a default without storing it, `key in config` remains false and iteration omits the key. If the application needs a complete effective configuration, build that view explicitly rather than assuming ordinary dictionary contents include computed values.

### Keep validation and fallback rules separate

Missing data and invalid data are different conditions. A fallback can handle an omitted key, but it should not hide a present value with the wrong type or an unsupported region code. Validate values at input boundaries. Then the missing-key hook can implement a small, predictable rule. Broad exception handling around lookup is dangerous because it can turn programming errors into plausible configuration values.

## Compare bracket access with get and membership

The inventory report uses `global_region` when a site file omits its own region. A dictionary subclass can provide that fallback only for bracket lookup, while keeping source membership visible.

```python
class SiteSettings(dict):
    def __init__(self, values=(), *, global_region="eu-west"):
        super().__init__(values)
        self.global_region = global_region

    def __missing__(self, key):
        if key == "region":
            return self.global_region
        raise KeyError(key)

settings = SiteSettings({"name": "north-lab"}, global_region="eu-central")
print(settings["region"])
print("region" in settings)
print(settings.get("region", "unset"))
```

On Python 3, the output is `eu-central`, `False`, and `unset`. The first line uses `dict.__getitem__`, which asks `__missing__` to handle the absent key. The membership check remains false because no key was inserted. The `get` call uses its own default behavior and does not call `__missing__`.

The class raises `KeyError` for other missing keys, preserving normal dictionary lookup expectations. It keeps the fallback in an instance attribute rather than inserting it into the mapping. If callers need the resolved region consistently, expose a named method such as `effective_region()` or document that bracket lookup alone invokes the rule. Avoid assuming that `items()`, `get()`, and indexing all expose a synthesized value.

Consider a report that prints both the configured and effective region. The configured value should be derived from membership, not from a bracket lookup that applies the fallback. For example, the report can print `settings.get("region", "not configured")` in its provenance column and `settings["region"]` in its routing column. These values answer different questions. One says what the file supplied; the other says what the application will use. Keeping the two meanings separate helps an operator explain why a site with no local setting was routed to the organization default.

This behavior should be tested at the class boundary. Check an existing key, an absent special key, an absent unrelated key, and the same absent special key through `get`. Also test that lookup did not change `len(settings)` or iteration results. These checks are small, but they prevent a later refactor from accidentally turning a read into a write or from returning a fallback for every typo. Tests should assert the intended exception for unknown keys rather than merely checking that the common case works.

| Need | Suitable choice | Effect of a missing key |
|---|---|---|
| Create a mutable bucket on first indexed lookup | `defaultdict(list)` | Factory value is created and stored |
| Return a configuration fallback without recording it | Small `dict` subclass with `__missing__` | Bracket lookup returns fallback; mapping stays unchanged |
| Read with a one-off fallback | `mapping.get(key, fallback)` | Returns fallback without mutation or subclassing |

Before using a custom subclass in shared code, check how the object is copied, updated, and encoded by the application. Constructors and update paths can load values that did not pass through a custom setter. Keep the subclass contract small and test the specific methods on which operators rely. If multiple lookup methods must share the same fallback policy, explicit wrapper methods can be clearer than surprising behavior attached to only one operation.

For deployment, avoid placing credentials or access tokens in a custom mapping simply because the class adds defaults. The subclass does not provide access control or encryption. Apply the same permissions and secret-handling rules as for an ordinary dictionary, and ensure debug output does not reveal sensitive entries. A fallback key is a convenience for configuration behavior, not a substitute for validating the complete configuration before making network or filesystem changes.

## Verify that the missing fallback applies only to brackets

The [Python dictionary reference](https://docs.python.org/3/library/stdtypes.html#dict) specifies that a dict subclass's `__missing__()` is called by square-bracket lookup, with no other operation invoking it. The fixture models an explicitly defined fallback without creating new entries.

```python
class Settings(dict):
    def __missing__(self, key):
        return "<unset>"

settings = Settings(retries=3)
assert settings["retries"] == 3
assert settings["region"] == "<unset>"
assert settings.get("region") is None
assert "region" not in settings
settings.setdefault("region", "local")
assert settings["region"] == "local"
print(settings["region"])
```

The fallback value from bracket access is returned without inserting the key. Get returns its own default for the absent key, and membership remains false. Setdefault inserts its supplied value because this example has no region entry. A test of only bracket lookups would miss a caller that used get and expected the custom fallback.

## Keep default retrieval separate from mutation

- **Expecting `get()` to call `__missing__`.** It does not. Use bracket lookup or write an explicit helper for the desired policy.
- **Assuming the fallback is stored.** A custom hook can return a value without changing the dictionary. Check membership and iteration separately.
- **Using a default to hide invalid values.** Validate present data so malformed settings do not appear to be merely absent.
- **Choosing `defaultdict` for read-only defaults.** Its factory is intended to create and store values on missing indexed access.
- **Overriding broad dictionary behavior for one rule.** A small hook or helper is easier to explain and test.

## Trace __missing__ behavior for the exam

- Recognize `dict` inheritance and a narrowly overridden behavior.
- Distinguish `__missing__`, `get`, and membership testing.
- Compare a custom dictionary subclass with `defaultdict` and a one-off `get` fallback.
- Predict whether a missing-key access changes the underlying mapping.

## Check all documented mapping access paths

- Subclassing `dict` can specialize missing-key behavior while retaining mapping operations.
- `__missing__` applies to bracket lookup through `__getitem__`.
- A returned fallback need not be stored in the dictionary.
- `defaultdict` creates and stores a value from its factory for missing indexed access.
- Test lookup, membership, iteration, and mutation as separate behaviors.
