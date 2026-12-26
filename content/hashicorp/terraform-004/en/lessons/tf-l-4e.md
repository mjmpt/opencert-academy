---
id: tf-l-4e
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-4e
lang: en
title: Build configuration with expressions and functions
summary: Use conditional, for, and function expressions to transform inputs into resource
  arguments.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/expressions/for
  title: For Expressions
  checked: '2026-12-12'
  expect:
  - For Expressions
- url: https://developer.hashicorp.com/terraform/language/functions
  title: Built-in Functions
  checked: '2026-12-12'
  expect:
  - Built-in Functions
- url: https://developer.hashicorp.com/terraform/language/expressions/type-constraints
  title: Type Constraints
  checked: '2026-12-12'
  expect:
  - Type Constraints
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
A cloud engineering team receives an approved map of service tiers from a release pipeline. Each tier needs a normalized name, tags, and a different retention period for production. The team wants one declarative configuration that derives these values from inputs without generating HCL files outside Terraform.
:::

## What you need to know

### Expressions calculate values declaratively

Terraform expressions can refer to literals, variables, locals, resource attributes, and function results. They can combine values with operators, conditionals, and collection transformations. An expression describes the desired value; it is not an imperative script that runs statements in a chosen sequence. Terraform evaluates dependencies from references and builds a graph around the values.

A conditional expression has the form `condition ? true_value : false_value`. Both result branches should have compatible types. Use it for a genuine choice, such as selecting a retention period based on the environment. Avoid nested conditionals that encode a complicated policy in one line. For several discrete cases, a map lookup with a deliberate fallback can be easier to review.

### For expressions transform collections

A `for` expression iterates over a list, tuple, map, or object and produces a new collection. Bracket delimiters produce a tuple-like sequence; braces produce an object or map with keys and values. The iteration can include an `if` clause to filter elements. This is useful when an input has approved and disabled services, or when resource outputs must be reshaped into an output map.

When iterating a map, a two-symbol form provides the key and value. The key can preserve identity while the value supplies fields. A filter should express an actual selection rule, not hide resources that ought to be visible in the plan. A `for` expression is not itself a resource declaration. To create repeated managed resources, pair an appropriate collection with `for_each` on a resource or module.

### Functions perform focused transformations

Terraform provides built-in functions for string, collection, numeric, encoding, filesystem, and other operations. Functions take arguments and return a value. Common examples include `merge` for combining maps, `keys` for obtaining map keys, `toset` for type conversion, and `length` for counting elements. Function names and argument types matter, so check the language reference when building less familiar expressions.

Functions should make intent clearer. A long expression with several conversions may be better expressed as a named local that separates stages. Locals do not create an imperative execution step. They name an expression result for reuse and readability. A local can also keep a normalization rule consistent across resource arguments and outputs.

### Normalize once and preserve meaning

String functions such as `lower` or `replace` can normalize labels, but changing a displayed label is not always safe for a resource's identity. Terraform instance keys should be predictable. If a key is derived from mutable input, renaming that input can change the address and cause a resource to be replaced or moved. Use canonical keys from the owning system when possible and review plans when normalization rules change.

Map merging has an override order. In `merge(a, b)`, later maps take precedence for duplicate keys. This is useful when a required tag must override a caller-provided value, or when defaults should be overridden by explicit settings. Put maps in the intended precedence order and make the policy visible. Do not assume a merge is additive when keys collide.

### Keep expression results typed

Conditional branches and function arguments must produce compatible types. A list of numbers and a string are not interchangeable just because both can be printed. Conversions such as `tostring`, `tolist`, or `toset` should be deliberate. Terraform's type system often performs conversions when possible, but relying on surprising coercion makes modules harder to maintain.

An expression can be syntactically valid and still be operationally wrong. For example, a filter that excludes production because it checks the wrong field may create fewer resources than expected. Review plans against input data, especially after changing filters, keys, or merge order. Use focused locals to make calculations inspectable. The release pipeline can then supply one input object and the configuration can derive the consistent resource arguments. Test expression behavior with representative inputs that include empty collections, duplicate tag keys, disabled records, and an unknown tier. These are configuration-level cases, not a reason to provision infrastructure. `terraform console` can help evaluate expressions against a prepared configuration, while `terraform validate` checks structural validity. Keep the final resource plan as the authority for what the expression produced. If output keys or membership changed, explain that change in the review so operators can distinguish an intentional policy update from an accidental filter or normalization bug.

## How it works in practice

The pipeline provides a map of service records. The configuration normalizes tags and selects retention by tier.

```hcl
locals {
  retention_days = {
    dev   = 7
    stage = 30
    prod  = 365
  }

  services = {
    for key, service in var.services : lower(key) => {
      name = service.name
      tier = service.tier
      tags = merge(var.common_tags, service.tags, { ManagedBy = "Terraform" })
      retention_days = lookup(local.retention_days, service.tier, 30)
    } if service.enabled
  }
}

resource "aws_s3_bucket" "service" {
  for_each = local.services
  bucket   = each.value.name
  tags     = each.value.tags
}
```

Later maps in `merge` override earlier values, so the required ManagedBy tag cannot be replaced by a service-specific tag. The `for` expression filters disabled services and creates a map keyed by normalized input keys. `lookup` supplies a 30-day fallback for an unexpected tier, but production systems may prefer validation that rejects unknown tiers. Review the resulting addresses and plan before applying a key-normalization change.

| Tool | Result | Appropriate use |
|---|---|---|
| Conditional `? :` | One of two compatible values | A small binary policy choice |
| `for` expression | Transformed collection | Reshape or filter input values |
| `merge` | Combined map or object | Apply defaults and explicit override precedence |
| `lookup` | Map value or fallback | Read a key where a fallback is genuinely safe |

### Diagnostic follow-up

The production plan shows a resource under a new normalized key and a changed tag. The input key changed only in case, but `lower(key)` now maps it to the same normalized name as another entry. Inspect the original keys, the transformed collection, and the final resource addresses before applying. Normalization can collide and change `for_each` identity; a valid expression does not guarantee unique business identifiers. Also confirm that the tag merge order still makes the required `ManagedBy` value win. If the key set changes, treat it as an address migration and review any planned replacement before proceeding.

:::predict A lowercased service key now collides with another normalized key and the plan proposes address changes. What should be examined before applying?
Compare raw input keys with normalized output keys, resulting resource addresses, and merge precedence for required tags. Resolve the collision and review whether any state address migration is needed. A syntactically valid transformation can still change instance identity.
:::

:::warning Common pitfalls
- Putting the required tag map first in `merge` lets later input override it. Order arguments to match the intended precedence.
- Using an arbitrary fallback for a critical tier can mask bad input. Validate required policy values when fallback is unsafe.
- Changing normalized `for_each` keys changes resource addresses. Inspect the plan and plan a state move when needed.
- Expecting a `for` expression to create resources confuses value transformation with resource repetition. Use resource `for_each`.
- Combining nested conditions, conversions, and filters in one expression obscures behavior. Name intermediate results with locals.
:::

:::exam-lens Exam focus
- Interpret conditional expressions and compatible result types.
- Explain how `for` expressions iterate, filter, and reshape collections.
- Recognize the precedence behavior of `merge`.
- Review how changing keys can affect resource instance addresses.
:::

## Summary

- Expressions calculate values in Terraform configuration.
- For expressions transform and filter collections.
- Functions make focused value transformations.
- Merge argument order determines which duplicate map key wins.
- Derived instance keys affect resource identity and deserve plan review.
