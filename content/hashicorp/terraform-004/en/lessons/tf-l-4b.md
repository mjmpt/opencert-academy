---
id: tf-l-4b
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-4b
lang: en
title: Connect resources with attribute references
summary: Use resource references to pass computed identifiers and create implicit
  dependency edges.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/expressions/references
  title: References to Values
  checked: '2026-12-12'
  expect:
  - resource reference
- url: https://developer.hashicorp.com/terraform/language/values/outputs
  title: Output Values
  checked: '2026-12-12'
  expect:
  - Output Values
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
A regional operations team is adding a private application endpoint to an existing Terraform network. The subnet is managed in the same configuration, but an engineer copied its identifier from a console page into the endpoint resource. A replacement network would leave that literal stale, so the change request is to connect the resources through their declared values.
:::

## What you need to know

### A reference names a value, not a lookup operation

In an expression, `aws_subnet.app.id` refers to the `id` attribute of the resource instance named `app` for provider type `aws_subnet`. The leading resource type and local name identify the managed object. The final attribute is supplied by the provider schema. Terraform evaluates this expression from its graph and state rather than searching the cloud account for an object with a similar name. A copied identifier string has no such relationship.

References can appear in arguments, outputs, locals, and other expressions. A resource argument that refers to another managed resource creates an implicit dependency. Terraform can therefore order operations without a separate ordering declaration. When the subnet is replaced, the endpoint receives the new identifier in the planned graph. This is the important difference between a reference and text that happens to look like an identifier.

### Instance addresses express cardinality

A resource without `count` or `for_each` has one address. A resource using `count` has instances addressed by a numeric index, such as `aws_instance.worker[0].id`. A resource using `for_each` has instances addressed by their keys, such as `aws_instance.worker["blue"].id`. The collection form matters: when consuming all instances, a splat expression or a `for` expression expresses that collection; when selecting one, use the deliberate index or key.

The address must match how the producer is declared. Changing a resource from `count` to `for_each` changes its instance addressing model. References written for numeric indexes then need a corresponding update. For a fleet whose identities have operational meaning, stable map keys are often easier to reason about than positions in a list. A position can change when list order changes, while an explicit key describes the intended instance.

### References carry unknown values during planning

Provider-created identifiers are often unknown until apply. Terraform can still build a plan because the graph records which expression depends on which resource. The plan may show a value as known after apply rather than display a literal identifier. That is normal. Do not replace an unknown reference with a guessed value just to make a plan display more completely.

An attribute reference is valid only when the provider exposes that attribute for the configured resource type. A data source has its own address form and reads an existing object according to its arguments. A resource reference points to an object Terraform manages. These concepts should not be mixed: a reference does not import an unmanaged object into state, and a data source does not become a managed resource merely because another block reads its result.

### Dependency edges are useful operational information

Terraform uses the expression graph to order create, update, and destroy actions. If a target references a subnet ID, Terraform knows the subnet must exist before it can configure the target. During destruction, dependency order is reversed where required. This ordering is derived from the data flow, so the configuration communicates both the value and the relationship.

Avoid adding an explicit dependency merely because two resources are conceptually related. If the second resource consumes an attribute from the first, the reference already communicates the necessary edge. Extra edges reduce parallelism and can hide an incomplete data flow. Use an explicit dependency only when a real ordering requirement exists that is not represented by an argument reference, as in a resource that must wait for a separate policy attachment.

### Keep module boundaries explicit

Inside a module, child resources can refer to each other directly. A caller normally consumes a child module's declared output, not an internal resource address. This keeps the module interface stable when its implementation changes. At the root, `module.network.subnet_id` is an output reference. Reaching through module internals couples callers to implementation details and is not a valid substitute for a declared output.

When reviewing a plan, trace references from the input or resource that creates a value to the argument that consumes it. If Terraform proposes replacement unexpectedly, inspect the attribute and instance address that changed. The graph explains ordering, but it does not prove that the selected attribute represents the right business object. Names, keys, and provider configuration still need review.

## How it works in practice

The network team owns a subnet and a service endpoint in one root module. The endpoint must follow the subnet instance created by this configuration.

```hcl
resource "aws_subnet" "app" {
  vpc_id     = var.vpc_id
  cidr_block = "10.40.8.0/24"
  tags       = { Name = "app-private" }
}

resource "aws_vpc_endpoint" "service" {
  vpc_id            = var.vpc_id
  service_name      = var.endpoint_service
  vpc_endpoint_type = "Interface"
  subnet_ids        = [aws_subnet.app.id]
}

output "endpoint_id" {
  value = aws_vpc_endpoint.service.id
}
```

The endpoint argument consumes the subnet's computed ID. That reference creates an implicit edge, so Terraform plans the subnet before the endpoint. The output exposes the endpoint ID to a caller or operator. In a real provider configuration, include the required security group and service-specific arguments. The example focuses on the expression relationship, not on a complete deployment recipe. Use `terraform validate` to check configuration shape, then inspect `terraform plan` to confirm the proposed objects and replacements.

| Expression | Meaning | Use when |
|---|---|---|
| `aws_subnet.app.id` | One managed resource attribute | A single resource instance is declared |
| `aws_subnet.app[0].id` | Attribute of one counted instance | A numeric instance is intentionally selected |
| `aws_subnet.app["blue"].id` | Attribute of one keyed instance | A `for_each` key identifies the intended object |
| `data.aws_vpc.selected.id` | Attribute read from a data source | Configuration needs an existing object lookup |

### Diagnostic follow-up

The subnet is recreated with a new ID, but the endpoint plan still contains the old literal copied from the console. Inspect the expression in `subnet_ids` and compare it with the subnet resource address in the same module. A direct reference such as `aws_subnet.app.id` lets Terraform derive the dependency and use the planned instance value. Then review the plan for endpoint replacement and any unintended network changes. Do not repair a stale value by copying another console ID into source; that repeats the coupling and can point at an object outside the reviewed state.

:::predict The subnet plan replaces its ID while the endpoint still uses the console value from the old subnet. What configuration and plan evidence should be checked before applying?
Verify that the endpoint argument references the intended subnet instance, then inspect the plan for the resulting endpoint action and unrelated replacements. A resource reference expresses value flow and an implicit dependency; a copied literal does not track the managed subnet.
:::

```oca-lab
{
  "id": "tf-l-4b-trace-a-managed-resource",
  "type": "branch",
  "title": "Trace a managed resource reference",
  "prompt": "Use the state address and plan to replace a copied identifier safely.",
  "trademark": "Illustrative Terraform administration exercise based on Terraform documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The subnet is replaced, but the endpoint still contains a console-copied ID. What should be checked first?",
      "choices": [
        {
          "label": "Copy the replacement ID from the console into the endpoint source.",
          "verdict": "avoid",
          "outcome": "This repeats the stale-literal coupling and bypasses the reviewed graph.",
          "explain": "Use the declared resource value."
        },
        {
          "label": "Inspect the endpoint expression and verify it references the intended subnet instance in this configuration.",
          "verdict": "best",
          "outcome": "The check locates whether the value is tracked by Terraform.",
          "explain": "A reference carries the planned ID and implicit dependency.",
          "next": "second"
        },
        {
          "label": "Add depends_on to every resource in the root module.",
          "verdict": "avoid",
          "outcome": "A broad ordering edge does not replace the missing ID value.",
          "explain": "Keep dependency scope narrow and express data flow."
        }
      ]
    },
    "second": {
      "prompt": "The reference is corrected and the plan shows an endpoint replacement. What evidence should determine whether to apply?",
      "choices": [
        {
          "label": "Apply immediately because the reference is syntactically valid.",
          "verdict": "avoid",
          "outcome": "Validation does not approve provider actions or impact.",
          "explain": "Review replacement and service impact first."
        },
        {
          "label": "Remove the subnet from configuration to preserve the old endpoint ID.",
          "verdict": "avoid",
          "outcome": "The change abandons managed network intent and may orphan resources.",
          "explain": "Keep ownership and references consistent."
        },
        {
          "label": "Review the endpoint replacement, affected connections, and any unrelated network changes against the approved change.",
          "verdict": "best",
          "outcome": "The operator evaluates impact at the actual consumer boundary.",
          "explain": "Confirm the endpoint now receives the intended subnet ID and that replacement downtime is approved."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Hard-coding a provider ID breaks the graph and becomes stale after replacement. Reference the managed resource attribute.
- Using a list index after changing a resource to `for_each` confuses two instance models. Update consumers to use keys or a collection expression.
- Expecting a plan to know a provider-created ID before apply misreads unknown values. Review the dependency and replacement actions instead.
- Referencing an internal resource across a module boundary couples callers to implementation. Publish an output and consume that interface.
- Adding `depends_on` when an argument already references the producer adds noise and can restrict parallel execution. Let data flow establish ordering.
:::

:::exam-lens Exam focus
- Read a resource address and identify the selected attribute.
- Distinguish a single instance from `count` and `for_each` instances.
- Explain how a reference creates an implicit dependency.
- Recognize when a module output or data source is the appropriate interface.
:::

## Summary

- Resource references pass provider-computed values between configuration blocks.
- A reference can establish an implicit dependency edge.
- Use the address form that matches the producer instance model.
- Unknown planned IDs can still have a valid graph relationship.
- Module outputs form the supported interface for callers.
