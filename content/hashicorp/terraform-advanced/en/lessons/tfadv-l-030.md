---
id: tfadv-l-030
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-4b
lang: en
title: Call modules with explicit contracts
summary: Select a module source, pass its inputs, consume its outputs, and understand initialization and dependency
  behavior.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/modules/configuration
  title: Use modules in your configuration
  checked: '2026-12-13'
  expect:
  - source argument
  - input variables
  - module output values
- url: https://developer.hashicorp.com/terraform/language/block/module
  title: module block reference
  checked: '2026-12-13'
  expect:
  - The module block instructs Terraform to create resources
  - source argument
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
A healthcare software team has a reviewed network module in a separate repository. The production root configuration must create two isolated application networks from that module, each with a different CIDR range and environment label. A downstream firewall configuration needs the resulting network IDs. The change reviewer must confirm that the source is reproducible, arguments match the child interface, and output references preserve Terraform's dependency graph.
:::

## What you need to know

### A module call has a source and a local name

A `module` block calls a child module. Its label is a local name used in expressions, while its `source` tells Terraform where to obtain the module configuration. Sources can refer to local paths, registry modules, or supported remote locations. The choice affects how the code is distributed and how the team controls changes.

Local sources are useful for modules maintained in the same repository. They make coordinated edits straightforward, but the root and module changes travel together. Registry sources provide a standard way to consume published modules. Git sources can pin a branch, tag, or commit reference depending on the source syntax. For production workflows, choose a reference that makes reviewed changes reproducible. A floating branch can change the downloaded module content without a corresponding root configuration edit.

`terraform init` installs modules required by the configuration. When a module source changes, initialization may need to update the downloaded module. Treat that as a dependency change: review the source and version selection, then inspect the plan. Initialization downloads configuration; it does not apply the resources declared in that configuration.

### Pass arguments that match the child variables

Arguments in the module block provide values to the child module's input variables. The argument names must correspond to variables declared by the child. Types, validation, and defaults in the child determine what values are acceptable. A root should pass environment-specific choices explicitly when they matter to review, such as a subnet, region, or naming prefix.

Avoid relying on a module's undocumented defaults for critical production decisions. A default is useful for a safe, predictable behavior that applies broadly. It is not a substitute for passing a value that differs by environment or must be visible in a pull request. The module documentation and input variable declarations together describe the contract.

Each module block is a distinct call. Two calls to the same module source have separate module addresses and manage separate instances of that module's resources. They can receive different inputs. This is how repeated infrastructure can share implementation without sharing resource identity.

### Consume outputs through the module interface

The root refers to a child output as `module.<label>.<output_name>`. This reference exposes only what the module declares in an output block. Referencing an output derived from a managed resource also expresses a data dependency. Terraform can order the dependent operation from that reference, and the plan can show the relationship.

If the root needs an attribute that the module does not expose, do not reach into the child by guessing its internal resource address. Add a deliberate output to the module and update its interface. This makes the dependency visible and lets the module maintainers change the internal resource structure without breaking consumers unnecessarily.

An output can be unknown until apply when its value comes from a resource not yet created. That is normal. Terraform can still build a dependency graph from the reference even when it cannot know the final value during planning. Review the planned actions and the reason a value is unknown rather than replacing the reference with a placeholder string.

### Understand dependency and provider boundaries

References between module outputs and other arguments create implicit dependency edges. Add `depends_on` to a module only when a real dependency exists but Terraform cannot infer it through data references. Broad explicit dependencies can delay work and make plans harder to understand.

Provider configurations are normally declared in the root module and passed to child modules. The child module declares provider requirements so Terraform knows the provider source and compatible versions, but that is distinct from configuring credentials or account details. Aliased provider configurations can be passed explicitly when a child must use another account or region. The caller should make that routing clear in code review.

## How it works in practice

The root consumes a private module source pinned to an immutable Git commit. The sample module accepts `name` and `cidr_block` and exposes `network_id`. Confirm that the real module declares these inputs and output before adopting the call.

```hcl
module "clinical_network" {
  source = "git::https://example.invalid/platform/network.git?ref=8f3c2b1"

  name       = "clinical-prod"
  cidr_block = "10.70.0.0/20"
}

module "reporting_network" {
  source = "git::https://example.invalid/platform/network.git?ref=8f3c2b1"

  name       = "reporting-prod"
  cidr_block = "10.71.0.0/20"
}
```

The example shows the source and inputs, but the reserved `.invalid` hostname deliberately cannot retrieve code. Replace it with the organization's approved repository before running initialization. The same pinned reference in both calls makes the reviewed implementation explicit. Each label provides a separate address space for its child resources.

If the module exposes `network_id`, a consumer can pass the output to another resource:

```hcl
resource "example_firewall_attachment" "clinical" {
  network_id = module.clinical_network.network_id
  policy_id  = var.clinical_policy_id
}

output "clinical_network_id" {
  value = module.clinical_network.network_id
}
```

The provider-specific firewall resource is illustrative. Use the actual provider schema in a deployment. The module output reference is the important Terraform expression: it passes the ID produced by the module and gives Terraform a dependency relationship. Do not hard-code an ID that Terraform is expected to create.

For a review, first inspect the child interface and source revision. Then initialize and validate the root in the intended environment. A normal workflow includes `terraform init`, `terraform validate`, and `terraform plan`. Confirm that initialization selected the expected module content, the plan uses the intended CIDR ranges, and no unrelated resource is changed. Apply only after the plan and target workspace have been reviewed according to the team's change process.

| Source pattern | Typical use | Review point |
| --- | --- | --- |
| Relative local path | Module maintained beside the root configuration | Confirm repository-relative path and coupled release |
| Registry address with version | Published reusable module | Confirm selected registry version and constraints |
| Git URL with revision | Module distributed from source control | Pin a reviewed tag or commit for reproducible use |

### Read the plan at the module boundary

Plans show resource addresses with module path components. A resource inside the `clinical_network` call appears under that module path. This helps the operator associate planned creates and updates with the correct call. When two calls share a source, their local labels distinguish their instances.

If a plan proposes replacement, inspect which input or provider attribute caused it and check the module's documentation. A module call does not make resource changes automatically safe. Its abstraction can simplify configuration, but the root still owns the decision to apply the plan. When changing a source revision, compare the module changes and resulting plan as one reviewed unit.

:::predict A root calls the same local module twice with distinct CIDR and environment arguments. A firewall resource refers to the first call output, but a reviewer proposes hard-coding the network ID because the module call appears earlier in the file. What does the configuration evidence support?
Keep the firewall argument connected to the module output. Terraform builds dependencies from references, so the output reference expresses that the firewall needs the network result regardless of the visual order of blocks. Hard-coding an identifier removes that relationship and can leave the firewall attached to a stale network after a replacement. The two module calls should have distinct local labels and explicit arguments, and each downstream resource should reference the matching call output. Confirm that the child module declares the input names and output value used by the root, then initialize after source changes. The evidence is the two separate call instances and their returned identifiers, not their position in the file.
:::

:::warning Common pitfalls
- Using a moving source reference makes later initialization capable of retrieving different configuration. Pin a reviewed release or commit where reproducibility matters.
- Assuming initialization applies infrastructure confuses module installation with resource lifecycle actions. Review the plan and apply separately.
- Passing an argument that the child does not declare produces a validation error. Read the child variables before writing the call.
- Guessing a child resource address couples the caller to implementation. Expose a purposeful output instead.
- Reusing one module label for multiple calls is invalid within the same module. Give each call a unique local name.
- Adding broad `depends_on` to hide missing data flow obscures the actual relationship. Prefer output references and reserve explicit dependencies for real hidden ordering needs.
:::

:::exam-lens Exam focus
- Interpret the module label, source, input arguments, and output references.
- Choose a source and revision that suit the distribution and reproducibility requirement.
- Recognize that repeated calls share implementation but have distinct addresses and inputs.
- Distinguish module initialization from planning and applying resources.
- Trace output references as both data flow and dependency information.
:::

## Summary

- A module call uses a unique local label and a module source.
- Input arguments must match the child module's declared variables.
- A child output is referenced through `module.<label>.<output>`.
- Output references carry values and let Terraform infer dependencies.
- Pin reviewed sources where reproducible module content is required.
- Initialize, validate, and review the plan before applying module changes.
