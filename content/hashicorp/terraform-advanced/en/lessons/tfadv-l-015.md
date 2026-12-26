---
id: tfadv-l-015
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-2c
lang: en
title: Normalize deployment inputs with HCL collection functions
summary: Use collection and string functions to turn inconsistent deployment input into stable, reviewable Terraform
  values.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/functions
  title: Terraform built-in functions reference
  checked: '2026-12-13'
  expect:
  - transform and combine values
  - Built-in Functions
- url: https://developer.hashicorp.com/terraform/language/expressions/for
  title: Terraform for expressions
  checked: '2026-12-13'
  expect:
  - for expression
  - produce either an object value or a tuple value
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A platform team receives service names and tags from three product groups. One group uses uppercase names, another sends duplicate regions, and the third omits optional labels. The infrastructure module must create a predictable map for downstream resources without hiding invalid input or changing the meaning of a requested deployment.
:::

## What you need to know

### Functions transform values inside expressions

Terraform has built-in functions for strings, numbers, collections, encoding, and other tasks. A call has a function name followed by arguments in parentheses. Functions return values; they do not create resources or provide a general-purpose programming loop. Use them where a resource argument, local value, variable validation, or output expects an expression.

The `terraform console` command evaluates expressions using the current configuration context. It is useful for checking a transformation before connecting it to a resource. For simple pure expressions, test literal values first. Then test boundary cases such as an empty list, a missing map key, mixed case, and repeated values. This separates expression behavior from provider API behavior.

### Lists, sets, and maps have different contracts

A list is ordered and may contain duplicates. A set contains distinct values without a meaningful order. A map associates unique string keys with values. Function choice should preserve the contract downstream consumers need. `distinct` removes repeated values from a list while preserving the first occurrence order. `toset` changes a collection into a set and discards duplicates. Do not rely on set iteration to preserve input ordering.

Functions such as `flatten`, `concat`, `merge`, `keys`, `values`, `sort`, `length`, `contains`, and `lookup` help normalize structured inputs. Their result types matter. For example, `keys` returns a list of strings in lexical order, while `values` corresponds to those keys in the same order. `merge` combines maps or objects, with later arguments taking precedence for duplicate keys. That precedence is operationally significant: document which source is authoritative instead of merging blindly.

### For expressions shape the result

A `for` expression iterates over a collection and produces a tuple or object. It is syntax, not a built-in function, but it commonly composes with functions. The expression can transform each element, filter elements with an `if` clause, or use the two-symbol form to access both key and value. Brackets produce a tuple-like sequence; braces produce an object with keys. A grouping mode can collect duplicate keys into lists.

A stable map is often more useful as a `for_each` input than a positional list. A map keyed by a durable service identifier means a reorder does not change the identity of every instance. That choice should be based on the resource addressing contract, not simply on whichever expression is shortest. Terraform may convert compatible collection types at argument boundaries, but conversions do not make an unstable key design safe.

### String helpers should be explicit

`lower`, `upper`, `trimspace`, `replace`, `join`, and `split` solve common string normalization needs. Normalize only values whose semantics permit it. Lowercasing a DNS label may be appropriate, while lowercasing a case-sensitive external identifier may corrupt it. `format` can create predictable labels from known values, but a generated name still needs to satisfy the target API's naming rules.

`coalesce` selects the first non-null, non-empty string argument. `coalescelist` does a similar job for lists. They do not mean “pick any value that looks usable” for every type. A zero number or `false` can be a meaningful value and should not be replaced just because it is false-like in another language. Use a conditional expression when the selection rule is more specific.

### Errors are preferable to silent invention

`lookup(map, key, default)` provides a default when a key is absent. `try` evaluates expressions in order and returns the first one that does not error. Both can help with optional input, but broad `try` expressions can mask malformed structure. Prefer explicit type constraints and variable validation for required input. Use a fallback only when the fallback has a documented operational meaning.

Terraform evaluates functions during expression evaluation. A function result does not itself describe an infrastructure dependency. Resource references create graph dependencies; a string assembled from a local path or a static list does not make Terraform wait for another resource to generate a file. That distinction is especially important for filesystem functions, covered in the next lesson.

## How it works in practice

A release pipeline provides service records as a list of objects. The module needs stable lower-case keys and normalized tag maps. It rejects duplicate normalized service names rather than silently allowing one record to overwrite another. The example uses a `for` expression for shaping, plus functions for normalization and duplicate detection.

```hcl
variable "services" {
  type = list(object({
    name      = string
    regions   = list(string)
    team_tags = map(string)
  }))

  validation {
    condition = length(distinct([
      for service in var.services : lower(trimspace(service.name))
    ])) == length(var.services)
    error_message = "Service names must remain unique after normalization."
  }
}

locals {
  service_by_name = {
    for service in var.services :
    lower(trimspace(service.name)) => {
      regions = sort(tolist(toset(service.regions)))
      tags = merge(
        { managed_by = "terraform" },
        { for key, value in service.team_tags : lower(trimspace(key)) => trimspace(value) }
      )
    }
  }
}
```

The validation checks the normalized values, not just the raw strings. Thus `Payments` and ` payments ` conflict, which is the intended contract for lower-case resource keys. The local value uses a map comprehension. Its keys are normalized names, regions are deduplicated and sorted for stable display, and tags are normalized at their boundaries. Since the team map is the later argument to `merge`, a team-provided `managed_by` value would override the default. If that is not allowed, validate that the reserved key is absent or change the merge policy.

Test the expression in a disposable configuration with representative input. For example, inspect `local.service_by_name` in `terraform console`. Run `terraform fmt` and `terraform validate` after editing. Validation checks configuration structure and types; a plan still checks how the values affect proposed resource actions. Review the plan when key changes could replace instances or alter provider arguments.

| Need | Useful choice | Review point |
|---|---|---|
| Remove repeated values while retaining first-seen list order | `distinct(list)` | Does first occurrence have a defined meaning? |
| Build unique membership input | `toset(list)` | Is order irrelevant to the consumer? |
| Combine defaults with overrides | `merge(base, override)` | Which map wins on a duplicate key? |
| Create one object per stable name | Object `for` expression | Can two inputs normalize to the same key? |
| Select an optional map value | `lookup(map, key, default)` | Is the default safe and documented? |

### Incident: normalization merged two application records

A release request supplies application labels as `Billing`, `billing `, and `Portal`. The module normalizes case and trims whitespace before building a map keyed by label. The resulting plan contains only two entries, while the request lists three records. The first explanation is that Terraform ignored one element because the input was a set. The actual evidence is the normalized key collision: two distinct source strings become the same key after the chosen transformations. A set's uniqueness behavior can also remove duplicate values, but here the map construction makes the collision consequential and the original labels show why it occurred.

The team does not silently select one Billing record. It asks the service owners whether the two records are duplicate representations or separate applications. They confirm that they are aliases for one application but have distinct contacts. The team changes the input contract to use an explicit stable application identifier as the map key and keeps the display label as an attribute. It then uses a `for` expression to create the provider-facing shape from that keyed object. The plan displays all three stable keys, including both owners, and reviewers compare the derived values with the approved request.

Collection functions and `for` expressions can make messy inputs consistent, but they cannot decide business identity. Before applying `distinct`, `toset`, `merge`, or a map comprehension, identify what happens when values repeat or keys collide. `lower` and `trimspace` are useful when the contract says those differences are insignificant. They are unsafe as an implicit identity policy when case or spacing distinguishes records. A transformation should be readable enough that a reviewer can trace an input through each step and see whether an element is dropped, grouped, or renamed.

:::predict The normalized map has two source labels that both become `billing`, and the approved request records different contacts for them. What should the module use as identity?
Use stable application identifiers as map keys and retain the human-readable label and contact as values. Do not let normalization collapse the entries until the owners confirm they represent one record. The differing contacts are evidence that label normalization alone cannot define identity.
:::

:::warning Common pitfalls
- Treating a set as an ordered list. Sort explicitly when stable presentation or serialization matters.
- Using `merge` without noticing that later maps win. Establish source precedence and reserve protected keys.
- Assuming `distinct` lowercases values. Normalize first, then detect duplicates on the normalized representation.
- Using `try` around an entire nested expression. A broad catch can turn malformed input into an unnoticed default.
- Assuming `coalesce` handles every type or preserves `false` and zero as selected values. Match the function to the type and decision rule.
- Changing a resource's `for_each` key without reviewing state consequences. A key change can change resource addresses and produce replacement or destroy/create actions.
:::

:::exam-lens Exam focus
- Distinguish list behavior from set behavior, especially ordering and duplicate handling.
- Predict which value wins when maps are combined with `merge`.
- Read list and object `for` expressions and identify their result shape.
- Choose string normalization functions without altering meaningful identifiers.
- Use `terraform console` to test expressions and then validate the configuration.
:::

## Summary

- Functions return transformed values and do not create infrastructure by themselves.
- Collection type determines whether order and duplicate values are meaningful.
- `for` expressions shape collections, while built-in functions perform focused transformations.
- Normalize before checking uniqueness when normalized values become resource keys.
- Fallbacks should encode an intentional rule, not hide invalid input.
- Inspect plans when computed values affect resource addresses or arguments.
