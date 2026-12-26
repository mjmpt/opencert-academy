---
id: tf-l-4f
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-4f
lang: en
title: Make dependency ordering explicit when needed
summary: Rely on expression references for normal dependencies and use depends_on
  for hidden ordering requirements.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/meta-arguments/depends_on
  title: depends_on Meta-Argument
  checked: '2026-12-12'
  expect:
  - depends_on
- url: https://developer.hashicorp.com/terraform/language/expressions/references
  title: References to Values
  checked: '2026-12-12'
  expect:
  - resource reference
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
A release team provisions an application service and a separate access policy attachment. The service resource does not consume any attribute from the attachment, but the service must not be created before the policy is attached. A maintenance change also includes resources that already pass attributes between each other, and reviewers need to decide where explicit ordering is actually justified.
:::

## What you need to know

### Terraform builds a dependency graph

Terraform analyzes references between configuration objects and creates dependency edges. If a resource argument refers to another resource attribute, Terraform knows the producer must be available before the consumer can be configured. This is an implicit dependency. The graph allows independent operations to proceed in parallel while respecting required order.

The same graph affects destruction. A dependent object generally must be removed before its prerequisite. Thinking in graph terms helps explain why ordering is not simply the order of blocks in a file. Moving blocks up and down does not establish a dependency. Terraform derives relationships from expressions and supported meta-arguments.

### depends_on expresses a hidden dependency

The `depends_on` meta-argument names objects that must be processed before the declaring object. It is intended for dependencies Terraform cannot infer from an argument reference. A policy attachment can be an example when the service resource has no argument that consumes an attachment attribute but operational correctness still requires the attachment first.

`depends_on` is declared as a static list of references to resource or module objects. It is not a general expression that dynamically computes arbitrary runtime ordering. Its placement and target scope matter: depending on a whole module can create a broader relationship than one carefully chosen resource dependency. Use the narrowest object that represents the real prerequisite.

### Prefer data flow over ordering declarations

If a consumer uses a producer's value, include the actual reference in the argument. This communicates both the value and the ordering reason. Adding `depends_on` as well is redundant. Broad explicit dependencies can make plans more conservative because Terraform must wait even when only some values are relevant. They can also lead to more values remaining unknown until apply.

An explicit dependency is not a substitute for missing configuration. If an application needs a policy ARN, pass or reference that ARN through the correct resource argument. Do not add a dependency and leave the actual value hard-coded. The graph would be ordered, but the service could still point to the wrong policy.

### Module dependencies should stay narrow

A module can have a `depends_on` argument when the module as a whole must wait for another object. This is a coarse relationship because all resources and data sources in the module can be affected. Before adding it, see whether a specific module input can carry an upstream resource value instead. That creates a more precise edge and documents the required input.

Dependencies influence lifecycle planning but do not guarantee that an external system has completed every asynchronous internal task. Terraform waits for provider operations to return according to provider behavior. If a service accepts a request before a separate application-level readiness condition is true, model the appropriate resource or verification separately. Do not mistake graph ordering for an end-to-end health check.

### Read plans as graph changes

When a dependency changes, inspect the plan for create, update, replacement, and destroy actions. A graph edge can affect ordering without changing a provider argument, so the plan may show fewer direct differences than expected. Use `terraform graph` when a complex configuration makes relationships difficult to inspect, then review the relevant portion rather than treating the rendered graph as a substitute for plan review.

For the release team's policy attachment, explicit ordering is warranted only if the service has no data reference that conveys the relationship. For the other resources, normal attribute references already express the prerequisite. Keeping this distinction prevents the configuration from becoming a blanket chain that sacrifices safe parallelism. During review, identify the prerequisite in operational terms and point to the exact Terraform object that represents it. If the explanation is only that one block should run first, ask whether the ordering is actually required or merely reflects source-file layout. If a provider argument can carry the upstream identifier, prefer that relationship because it makes the value path auditable. When no such argument exists, document the reason next to the explicit edge. Recheck the plan after removing an old dependency because the graph may now expose parallel operations that previously waited unnecessarily. Correctly scoped relationships allow unrelated resources to proceed while preserving the specific ordering the service needs.

## How it works in practice

A service consumes a policy attachment that is represented by a separate resource. If the provider's service resource has no argument that references that attachment, express the hidden prerequisite narrowly.

```hcl
resource "example_policy_attachment" "service_access" {
  policy_id = var.policy_id
  target_id = var.target_id
}

resource "example_service" "api" {
  name = var.service_name

  depends_on = [example_policy_attachment.service_access]
}
```

The example uses a generic provider schema to show the Terraform relationship. Verify exact resource names and required arguments in the provider documentation for a real deployment. If the service resource instead accepted the attachment ID and used it as an argument, that reference would normally create the dependency and the explicit declaration would be unnecessary. Keep the list narrow and review the plan after adding the edge.

| Relationship | Preferred mechanism | Reason |
|---|---|---|
| Consumer needs producer attribute | Attribute reference | Passes the value and creates an implicit edge |
| Ordering exists with no value reference | Narrow `depends_on` | Declares a genuine hidden prerequisite |
| Whole module must wait | Module-level `depends_on` only when necessary | Broad effect across module objects |
| Blocks appear in a chosen file order | No dependency created | Source order is not graph ordering |

### Diagnostic follow-up

A service resource depends on a separate policy attachment, but the plan graph does not show the service waiting for that attachment. Check whether the service consumes an attachment attribute. If it does, use that reference and remove redundant ordering metadata. If the provider exposes no value argument, the hidden prerequisite may justify a narrow `depends_on` on the attachment. Then inspect the graph and planned actions. Avoid making the entire module wait when only one resource requires the prerequisite; broad edges can delay unrelated work and conceal the true relationship.

:::predict The service must wait for a policy attachment that it does not reference. What graph evidence and dependency scope should be reviewed before applying?
Inspect whether any service argument consumes an attachment attribute and review the plan graph. If no data reference can express the real prerequisite, add a narrow explicit dependency on that attachment, then confirm the service waits without blocking unrelated module resources.
:::

```oca-lab
{
  "id": "tf-l-4f-add-only-a-real-hidden-d",
  "type": "branch",
  "title": "Add only a real hidden dependency",
  "prompt": "Use the graph and service contract to select a narrow ordering edge.",
  "trademark": "Illustrative Terraform administration exercise based on Terraform documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The service must wait for a policy attachment, but no service argument consumes its ID. What should be confirmed?",
      "choices": [
        {
          "label": "Confirm the provider exposes no usable attachment attribute and inspect the plan graph for the missing prerequisite.",
          "verdict": "best",
          "outcome": "The review establishes that the relationship is genuinely hidden.",
          "explain": "A value reference is preferred when the service can consume one.",
          "next": "second"
        },
        {
          "label": "Add module-level depends_on to the whole platform module.",
          "verdict": "avoid",
          "outcome": "The edge blocks unrelated objects and obscures the narrow prerequisite.",
          "explain": "Use the smallest graph edge that models the relationship."
        },
        {
          "label": "Rely on source block order because attachment is written first.",
          "verdict": "avoid",
          "outcome": "HCL source order does not create graph order.",
          "explain": "Make the dependency explicit in data flow or metadata."
        }
      ]
    },
    "second": {
      "prompt": "The provider has no attachment argument, and the graph confirms this service alone requires the attachment first. What is the next change?",
      "choices": [
        {
          "label": "Add depends_on to every resource in the module.",
          "verdict": "avoid",
          "outcome": "The unnecessarily broad graph can slow and obscure operations.",
          "explain": "Scope the edge to the service resource."
        },
        {
          "label": "Add a resource-level depends_on on the policy attachment, then verify the graph and plan scope.",
          "verdict": "best",
          "outcome": "The edge captures the hidden prerequisite without delaying unrelated resources.",
          "explain": "Inspect planned changes and ensure the service now waits for attachment completion."
        },
        {
          "label": "Create a dummy output solely to force unrelated ordering.",
          "verdict": "avoid",
          "outcome": "An invented value does not model a real provider contract.",
          "explain": "Keep the graph tied to actual dependencies."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Assuming source file order controls operations causes unsafe plans. Terraform uses graph edges, not block position.
- Adding `depends_on` beside an existing value reference is redundant. Let the input reference express the prerequisite.
- Depending on an entire module for one object creates an unnecessarily broad edge. Depend on the narrow prerequisite.
- Treating ordering as a readiness probe confuses provider operation completion with application health. Model health separately.
- Leaving a hard-coded identifier while adding ordering preserves the wrong data flow. Reference the actual required value.
:::

:::exam-lens Exam focus
- Distinguish implicit dependencies from explicit `depends_on`.
- Choose the narrowest prerequisite when an edge is not inferable from a value reference.
- Explain why source order does not control graph order.
- Understand that dependency order is not an end-to-end readiness guarantee.
:::

## Summary

- References normally communicate both values and ordering.
- Use `depends_on` for real hidden prerequisites.
- Avoid redundant or overly broad explicit dependency edges.
- Terraform graph behavior is independent of file order.
- Review plans after changing dependencies and model readiness separately.
