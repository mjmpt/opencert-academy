---
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-2d
lang: en
title: Model stable fleet instances with for_each
summary: Use stable map keys with for_each to represent independently managed infrastructure
  and review address changes safely.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/meta-arguments/for_each
  title: for_each meta-argument reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - The for_each meta-argument accepts a map or a set of strings
  - All values that the for_each argument iterates over must be known before
- url: https://developer.hashicorp.com/terraform/language/meta-arguments/count
  title: count meta-argument reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Use the count meta-argument
  - Use the count argument when you want to create nearly identical instances
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
id: tfadv-l-017
---

:::brief Scenario
A regional healthcare software company operates separate application nodes for billing, records, and reporting. The infrastructure team currently creates three nearly identical virtual machines with `count`, but a change in list order shifted an index and proposed replacing the wrong node. The team needs addresses that follow each service role through additions and removals.
:::

## What you need to know

### Instance identity is part of the configuration design

Terraform normally manages one object for each resource block. `count` and `for_each` let one block describe multiple objects. They differ in how an instance is identified. With `count`, Terraform uses a zero-based integer index. With `for_each`, it uses a map key or set member. Those identities appear in resource addresses and state, so choosing the meta-argument affects how future edits are interpreted.

Use `for_each` when instances represent distinct named things, such as service roles, environments, or named network segments. A map gives each instance a stable key and a value containing its configuration. `each.key` addresses the key, while `each.value` provides the associated value. If an operator removes the `reporting` key, Terraform can target that instance without renumbering `billing` or `records`.

Keys are not cosmetic labels. Renaming a key changes the Terraform address. Terraform can interpret the old address as removed and the new address as added unless the configuration uses a deliberate state move. A production key rename therefore deserves a plan review and, where appropriate, a `moved` block or controlled state migration. Do not treat a key rename as a harmless text cleanup.

### Values must be available before remote changes

Terraform must know the `for_each` map keys or set members before it performs remote resource operations. A list of names in version-controlled input is usually suitable. A key derived from an API-generated ID that only exists after a resource is created is not. Terraform cannot determine the instance addresses in advance when the key set is unknown.

The values associated with known keys can include attributes that become known later, subject to normal expression rules. The important planning boundary is that Terraform must know how many instances exist and what their addresses are. Keep identity in a stable input map, then reference resource results in the per-instance arguments as needed.

Terraform does not implicitly convert a list or tuple into a set for `for_each`. If a collection is intended to define unique string instances, use `toset(...)` explicitly. A set has no positional identity, and duplicate strings collapse into one member. A map is generally clearer when each instance needs distinct values or when the key should express an operational name.

Sensitive values cannot serve as `for_each` keys or members because Terraform exposes instance identities in plans and interfaces. If a sensitive object contains non-sensitive names and secret values, derive a set of only the names for iteration, then retrieve the secret by key in the resource argument using an approved secret mechanism. Never make a secret itself an address component.

### Compare for_each with count

Use `count` for a fixed number of interchangeable instances where index-based identity is acceptable. Use it for a conditional singleton with `count = var.enabled ? 1 : 0`, or a pool where each numbered slot is intentionally equivalent. Avoid building identity from list position when each object has a distinct business role.

Terraform addresses make this distinction visible. An unreplicated resource has an address such as `example.node`. A counted instance has `example.node[0]`. A keyed instance has `example.node["billing"]`. Downstream references must match the collection model. A resource with `for_each` is map-shaped in expressions, while a resource with `count` is list-shaped. Refactoring one model into the other is a state-address change, not just syntax.

## How it works in practice

The team models each node by service role. The example uses a generic provider resource shape for teaching. In a real configuration, use the actual provider's required arguments and pin a tested provider version. The input values are known before planning, so Terraform can construct all three addresses immediately.

```hcl
variable "service_nodes" {
  type = map(object({
    instance_type = string
    subnet_id     = string
  }))

  default = {
    billing  = { instance_type = "small", subnet_id = "subnet-app-a" }
    records  = { instance_type = "medium", subnet_id = "subnet-app-b" }
    reporting = { instance_type = "small", subnet_id = "subnet-app-c" }
  }
}

resource "example_compute_instance" "service" {
  for_each = var.service_nodes

  name          = "health-${each.key}"
  instance_type = each.value.instance_type
  subnet_id     = each.value.subnet_id
}

output "service_addresses" {
  value = {
    for role, node in example_compute_instance.service : role => node.id
  }
}
```

The block produces addresses such as `example_compute_instance.service["billing"]`. The output is a map keyed by role. If the team adds a `search` key, Terraform adds that named instance. If it removes `reporting`, the plan should show only the reporting instance as removed, assuming no other references or configuration changes affect it.

The operational review starts with the input map. Confirm keys match approved service roles, values point to intended network segments, and no secret appears in a key. Then run formatting and validation, initialize against the intended backend, and create a plan with the same variables the automation will use. Inspect the resource addresses in the plan. A line addressing `service["records"]` is more informative than a positional index when the role matters.

Consider a proposed refactor from `count` to `for_each`. First inventory current addresses in state and the desired stable keys. Build a mapping between each existing index and the new key. Use `moved` blocks for address transitions when supported by the selected Terraform version and appropriate to the change, or follow a reviewed state-move procedure. Generate a plan and verify that each move is a state address change, not an unintended destroy and create. Back up state according to the organization's backend procedure before any manual state operation.

| Need | Prefer | Reason | Review concern |
|---|---|---|---|
| Three named services with different settings | `for_each` over a map | Each address carries a role key | Key rename changes identity |
| Optional one-off resource | `count` with zero or one | A simple boolean gate is clear | Address includes index zero when enabled |
| Equal worker slots in a fixed pool | `count` | Integer slots match the operational model | Removing a middle slot can shift later indexes |
| Unique named instances from strings | `for_each` over `toset(...)` | Set members become stable keys | Duplicate strings collapse |
| Instances discovered only after creation | Neither with unknown identity | Terraform must know addresses during planning | Reshape inputs around known keys |

After planning, compare the proposed add, change, move, and destroy actions with the ticket. Ensure an added key does not accidentally use a key that was recently removed for a different real object. Keep naming conventions stable across environments, but include environment in the map key only when it represents a distinct instance identity within the same state.

### Change ticket: map keys preserve fleet identity

A fleet module currently creates three workers with `count`. The request removes the middle worker and adds a replacement with a different role. The proposed plan destroys the instance at index 1 and changes the instance at index 2 to take the old index 1 position. The service owner fears that the whole fleet will be replaced. The plan shows only index-based address shifts and one requested removal, not a replacement of every instance. Still, the address model makes it difficult to express the requested intent because the positions do not describe the workers.

The team changes the configuration to a map keyed by stable roles: `api-a`, `api-b`, and `batch-a`. Each value contains the worker settings. The plan is reviewed for address movement before apply. With stable keys, removing `api-b` targets that address while `api-a` and `batch-a` retain their identities. The team checks that the `for_each` collection is known before remote operations, because Terraform must know the instance keys while planning. A key derived from an attribute that is only known after resource creation would not provide that plan-time identity.

Use `count` for nearly identical instances where their index is an acceptable identity. Use `for_each` when each instance has a meaningful stable key or distinct settings. The choice affects state addresses, so moving from one model to another deserves a deliberate migration plan and review. Do not infer identity from display order or sort behavior when a role name is available. Before applying, read each planned address and action against the service inventory. This evidence catches a mismatch between the intended worker and the object Terraform associates with an address.

:::predict The worker plan shifts index addresses after removing one middle entry, but the request names workers by role and requires the others to retain identity. Which model fits the request?
Use `for_each` over a map keyed by stable role names, with each key known during planning. Then verify that only the removed role is destroyed and the other role addresses remain. Those planned addresses directly test the request's identity requirement.
:::

:::warning Common pitfalls
- **Using a list of role names with `count`.** Inserting one item can shift indexes. Use a map keyed by stable roles when identity matters.
- **Passing a list directly to `for_each`.** Convert string collections explicitly with `toset`, or use a map when values differ.
- **Deriving keys from newly created remote IDs.** Those IDs are unknown before apply. Keep keys in known configuration data.
- **Renaming a key casually.** Terraform sees a new address. Review a state move and confirm the plan has no unexpected replacement.
- **Putting sensitive data in a key.** Instance addresses are visible. Iterate over non-sensitive names and read secrets separately.
:::

:::exam-lens Exam focus
- Choose `for_each` for distinct instances with meaningful stable identities.
- Recognize `each.key` and `each.value` and the keyed resource address form.
- Identify when values are not known early enough for planning.
- Compare index-based `count` addresses with key-based `for_each` addresses.
- Evaluate a refactor as a state-address change that needs an explicit plan review.
:::

## Summary

- `for_each` creates one instance for each map key or set member.
- Terraform must know the instance keys before remote resource operations.
- Stable keys keep distinct service identities from depending on list position.
- A key rename changes the resource address and may require a deliberate state move.
- Sensitive values must not be used as instance keys.
- Review addresses and planned actions before applying collection changes.

```oca-lab
{
  "id": "terraform-advanced-017-fleet-identity-branch",
  "type": "branch",
  "title": "Preserve worker identity in the plan",
  "prompt": "Read the worker addresses and request before deciding.",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "The request removes one worker by role. A count-based plan shifts index addresses for the remaining workers. What should the team do?",
      "choices": [
        {
          "label": "Model workers with for_each using stable role keys known during planning, then inspect address actions.",
          "next": "review",
          "verdict": "best",
          "outcome": "Configuration identity matches service identity",
          "explain": "Stable role keys keep the surviving worker addresses tied to their roles instead of list positions."
        },
        {
          "label": "Keep count and reorder the list until the plan appears smaller.",
          "verdict": "avoid",
          "outcome": "Index identity remains fragile",
          "explain": "Reordering can change which object an index represents. It does not give the requested workers stable identity."
        }
      ]
    },
    "review": {
      "prompt": "The for_each plan destroys only api-b and retains api-a and batch-a. What should authorize the next step?",
      "choices": [
        {
          "label": "Proceed because for_each always prevents replacement.",
          "verdict": "avoid",
          "outcome": "The plan's actual actions go unreviewed",
          "explain": "for_each does not guarantee a safe change. Keys, value changes, and planned actions still require review."
        },
        {
          "label": "Compare each address and action with the approved role inventory and confirm all keys are known before planning.",
          "verdict": "best",
          "outcome": "The plan is checked against the requested fleet",
          "explain": "The actions now match the removal request, and known keys establish stable addresses during planning."
        }
      ]
    }
  },
  "trademark": "Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```
