---
id: tf-l-4d
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-4d
lang: en
title: Model configuration with complex types
summary: Use collection and structural types to represent repeatable infrastructure
  inputs safely.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/expressions/type-constraints
  title: Type Constraints
  checked: '2026-12-12'
  expect:
  - Type Constraints
- url: https://developer.hashicorp.com/terraform/language/expressions/for
  title: For Expressions
  checked: '2026-12-12'
  expect:
  - For Expressions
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
An operations team has three application tiers with different subnet counts and tags. Earlier changes copied an almost identical resource block for each tier, and one tier missed a security update. The team wants a single input structure that preserves each tier's identity while keeping Terraform's expected data shape clear.
:::

## What you need to know

### Collections represent repeated values

Terraform's collection types include list, set, and map. A list is ordered and can contain repeated values. A set contains distinct values without a meaningful order. A map associates unique string keys with values. Choose by semantics, not by whichever syntax is shortest. If a value is a stable identity such as `blue` or `green`, a map makes the key explicit. If sequence matters, a list is the appropriate shape.

Collection element types matter. `list(string)` says every element is a string. `map(number)` says each map value is numeric. A typed empty collection can be important because an untyped empty literal may not communicate the desired element type in every context. Type constraints help a caller and Terraform agree on both the outer collection and its members.

### Structural types describe records

An object type describes a fixed set of named attributes, each with a type. A tuple describes a fixed number of positions where each position can have a different type. Use an object for a record such as a subnet definition with a name, CIDR, and optional tag map. Use a tuple only when position is meaningful and the positions are deliberately heterogeneous. Most operational configuration is easier to review as named object attributes.

Type conversion can occur when a value is assigned to a compatible constraint. That convenience does not mean every shape is interchangeable. A map and object can be structurally similar, but a specific object constraint documents expected fields. Optional object attributes can supply defaults in supported Terraform versions. Use them carefully, because a default is part of the module's behavior and should be documented.

### Choose the identity model before using repetition

`count` creates instances indexed by numbers. It suits a fixed number of interchangeable instances where their identities do not depend on names. `for_each` creates instances keyed by map keys or set elements. It suits named items whose identity should remain tied to a meaningful key. Removing an item from the middle of a list can shift numeric positions. Removing one map key does not relabel the other keys.

Complex variables often support `for_each` directly. A map of objects can produce a resource for each key, while each object's fields configure that instance. This avoids separate parallel lists where item at index 1 in one list must match item at index 1 in another. Parallel lists are fragile because insertion or sorting can misalign them.

### Optional fields and defaults need intent

An object may include optional attributes for values that are not needed by all instances. A default can make the caller interface concise, but too many optional fields can obscure which settings matter. Keep the required core small and make genuine variations explicit. Use a `map(string)` for arbitrary user-defined tags because the set of tag names can differ, while use an object when the set of properties is known.

The type declaration itself is documentation, but it does not validate every real-world requirement. A string CIDR field is still any string unless validation checks the range or an appropriate provider argument validates it later. Use variable validation for constraints that can be checked in Terraform. Keep validation messages concrete so an operator can correct the value without guessing.

### Convert shape at the boundary, not in every resource

If a caller has an ordered list but resource identity is name-based, convert or define the input as a map before using `for_each`. This keeps the key choice visible. If an external interface provides JSON, review how JSON arrays, objects, strings, numbers, and booleans map into Terraform values. Avoid designing a module around accidental input coercions that callers do not understand.

For the tier request, one map of objects captures each tier as a single record. The resource block can use the key as a stable instance key and the value's fields for arguments. The plan then reports named instances, which makes replacement review more understandable than an anonymous numeric index. Establish a sample input file with at least two records, including one record that uses optional fields and one that omits them. Run validation and inspect the planned addresses before rolling the module into every tier. This catches misspelled object attributes and confirms that the intended keys survive transformation. Keep example inputs alongside module documentation so future maintainers see the accepted shape without learning it from a provider error. When a schema changes, update the sample and callers together. A typed interface is most useful when actual callers exercise its edge cases and the plan shows the resulting instance names clearly.

## How it works in practice

The platform uses named tiers and each one has a CIDR plus optional tags. A map of objects keeps the related settings together.

```hcl
variable "subnets" {
  type = map(object({
    cidr_block = string
    tags       = optional(map(string), {})
  }))
  description = "Named application subnet definitions."
}

resource "aws_subnet" "tier" {
  for_each   = var.subnets
  vpc_id     = var.vpc_id
  cidr_block = each.value.cidr_block
  tags       = merge(each.value.tags, { Name = each.key })
}

output "subnet_ids" {
  value = { for name, subnet in aws_subnet.tier : name => subnet.id }
}
```

The map key becomes the instance identity. The object value groups the CIDR with its tags. `optional` gives a missing tags attribute an empty map, and `merge` adds the required Name tag. The output is a map keyed by the same names, so callers do not need to infer which numeric index represents staging. A real team should also validate CIDR suitability and ensure the values do not overlap.

| Type | Shape | Identity or ordering |
|---|---|---|
| `list(string)` | Repeated strings | Ordered, duplicate values allowed |
| `set(string)` | Distinct strings | No stable sequence |
| `map(object(...))` | Named records | Explicit string keys |
| `tuple([string, number])` | Fixed positions | Position and per-slot type matter |

### Diagnostic follow-up

A map of subnet objects produces an unexpected destroy and create for a tier even though its CIDR is unchanged. Compare the old and new `for_each` keys and inspect the full resource addresses in the plan. Terraform uses map keys as instance identity; renaming `stage` to `staging` changes the address and may appear as replacement. Confirm whether the rename is intentional, and use an approved state address migration when preserving the existing object is the goal. Do not switch to list indices as a shortcut, because reordering can move identity between tiers. Validate CIDR overlap separately from address identity.

:::predict A subnet's CIDR is unchanged, but changing a map key from `stage` to `staging` proposes destroy/create. What should be verified before applying?
Inspect the old and new instance addresses and confirm whether the key rename is intentional. `for_each` keys define identity, so a key change can change the address despite identical values. If the same object should remain managed, plan an approved state address migration and separately validate network values.
:::

:::warning Common pitfalls
- Using parallel lists for names and CIDRs risks mismatching elements. Store related attributes in one object per stable key.
- Relying on list position as durable identity can cause instance address churn. Use `for_each` with meaningful keys when identity is named.
- Choosing a set when output order matters makes assumptions about ordering. Use a list for ordered data.
- Assuming a string type validates its semantic format leaves invalid CIDRs to fail later. Add suitable validation.
- Overusing optional attributes makes the module contract hard to scan. Keep required and optional fields intentional.
:::

:::exam-lens Exam focus
- Distinguish list, set, and map semantics.
- Read object and tuple constraints by their named or positional fields.
- Select `count` or `for_each` based on identity requirements.
- Explain why map keys help stabilize named repeated resources.
:::

## Summary

- Collection types represent groups with different ordering and identity rules.
- Object types group named fields into one record.
- A map of objects suits named repeated infrastructure inputs.
- Stable keys make `for_each` instances easier to review.
- Type constraints describe shape, while validation checks additional rules.
