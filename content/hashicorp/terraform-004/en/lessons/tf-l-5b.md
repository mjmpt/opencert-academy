---
id: tf-l-5b
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-5b
lang: en
title: Input and output scope across module boundaries
summary: Pass values into child module inputs and expose only intentional results
  through child outputs.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/values/variables
  title: Use input variables to add module arguments
  checked: '2026-12-12'
  expect:
  - input variables
  - optional validation block
- url: https://developer.hashicorp.com/terraform/language/values/outputs
  title: Use outputs to expose module data
  checked: '2026-12-12'
  expect:
  - output values
  - child module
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
An application team calls a network module and expects the private subnet IDs to appear automatically in the root module. The plan fails because the child requires a region and CIDR inputs, and the application module cannot refer to an internal child resource address. The team needs a clear module contract that passes required values in and exports only the subnet identifiers the caller needs.
:::

## What you need to know

### Each module has its own namespace

Terraform evaluates a root module and each child module as separate configuration scopes. A variable declared in the root module is referenced there as `var.name`. A child module does not automatically inherit every variable declared in its caller. The caller passes values through arguments in the `module` block, and those values are bound to variables declared by the child module.

The same applies in the other direction. A child resource's attributes are not directly addressable from the root module. The child module must declare an output, and the caller refers to it as `module.<label>.<output>`. This interface boundary lets a module change its internal resource layout without forcing every caller to use those internal addresses.

### Child input variables define a contract

A module's variable block defines the name, type, description, default, sensitivity, and validation rules for an input. An input without a default is required. The caller supplies its value in the module block using an argument with the same name. The module author should keep inputs focused on decisions the caller needs to make, rather than exposing every internal resource setting.

Type constraints help catch mismatched data shapes. A child module can accept a map of subnet objects instead of many unrelated strings. Validation can reject unsupported regions or tiers before resources are created. Defaults should represent safe, intentional behavior. A default for an environment-specific security setting can accidentally hide a missing caller decision, so required inputs are often clearer for important policy choices.

### Child outputs expose selected results

An `output` block declares a value the module makes available to its caller. It can expose a subnet ID, endpoint, or a structured set of resource attributes. The output value expression can reference resources and data sources inside the child module. The parent cannot reference those internal labels directly.

Outputs are also used by the CLI and HCP Terraform, and root module outputs can serve as interfaces to other Terraform configurations. Mark an output sensitive when the value itself is sensitive. Sensitive output marking affects display but does not remove a value from state. Avoid exporting secrets unless the caller truly needs them.

### Scope is not a dependency mechanism

Passing a value into a module does not automatically create a dependency on every resource in the calling module. References to resource attributes establish Terraform graph dependencies. If a module requires an ordering relationship that cannot be represented by a value reference, use an explicit dependency only when appropriate. Keep module interfaces based on needed data rather than reaching into the caller's hidden resources.

Likewise, a child module cannot read a root variable by name, and the root cannot reach into a child's resource namespace. This prevents accidental coupling. A module should receive explicit inputs and expose intentional outputs. When changing a module interface, consider all callers and review plans because new required variables or changed output shapes can break configurations.

### Provider configuration has a separate path

Provider configurations are not ordinary module variables. A child module can inherit a default provider configuration from its parent, or a caller can pass provider configurations using the module block's `providers` meta-argument. Provider aliases support cases where a child needs a non-default configuration. Keep provider routing clear in multi-account or multi-region designs; do not model credentials as normal child inputs.

An input's default is evaluated within the child module and is used only when the caller omits that argument. Passing `null` is not always equivalent to omission because the child may interpret null according to the variable type and downstream expression. When troubleshooting an unexpected value, check the root assignment, the module argument, and the child default in that order. This reveals where the contract supplied the value rather than encouraging a hidden cross-scope reference.

This distinction appears in exam scenarios that describe a child module unable to find a provider or using the wrong account. The module's variables carry configuration data. Provider mappings decide which configured provider instance the child uses.

## How it works in practice

The root configuration chooses a region and CIDR map, then passes them to a child module. The child module owns subnet resources and exports only the IDs required by the application module. Resource details remain inside the child scope.

```hcl
# root/main.tf
variable "region" {
  type = string
}

module "network" {
  source = "./modules/network"

  region      = var.region
  subnet_cidrs = {
    app = "10.40.1.0/24"
    db  = "10.40.2.0/24"
  }
}

module "service" {
  source     = "./modules/service"
  subnet_ids = module.network.private_subnet_ids
}

# modules/network/variables.tf
variable "region" {
  type = string
}

variable "subnet_cidrs" {
  type = map(string)
}

# modules/network/outputs.tf
output "private_subnet_ids" {
  value = { for name, subnet in aws_subnet.private : name => subnet.id }
}
```

The module label `network` is local to the root module's call site. The child module variable names `region` and `subnet_cidrs` form its input contract. The root expression `module.network.private_subnet_ids` references a declared output. The expression does not grant access to `aws_subnet.private` directly from the root. The service module receives the output as its own input called `subnet_ids`.

When troubleshooting, inspect the child module's variable declarations and outputs, then compare them with the call site argument names. Use `terraform validate` to catch undeclared or unsupported arguments. A plan can then show whether the passed values produce the intended resource changes. If a child output is unknown until apply, downstream planning can carry an unknown value until the producing resource is created.

| Direction | Declaration | Caller or consumer syntax | Scope |
|---|---|---|---|
| Into child module | Child `variable` block | `module` block argument | Caller supplies explicit value |
| Out of child module | Child `output` block | `module.label.output` | Caller sees exported value |
| Provider routing | Provider configuration and mapping | `providers` meta-argument | Selects provider instance |
| Internal resource | Resource block in child | No direct parent reference | Private implementation detail |

### Diagnostic follow-up

A child module is deploying into the wrong cloud account even though the root passes the expected account name as a variable. Inspect the provider configuration and any alias mapping in the module call. Provider selection is separate from ordinary input variables; passing an account label does not route provider credentials. Confirm the root provider alias and the child `providers` mapping, then review the plan's target account and region before apply. Do not pass credentials as child variables or assume a child can access a root resource by name. Keep the module's data interface separate from provider routing.

:::predict The child module receives the expected account-name input but the plan targets another account. What provider evidence should be inspected?
Check the configured provider instance, alias, and module `providers` mapping, then confirm the plan's account and region. Ordinary variables carry data; they do not select provider credentials or routing. Avoid passing secrets through module inputs.
:::

:::warning Common pitfalls
- **Expecting automatic variable inheritance.** Pass every required child input in the module block.
- **Referencing a child resource from the root.** Export it with an output, then use `module.label.output`.
- **Confusing module arguments with provider configuration.** Route provider instances through provider mappings, not credential variables.
- **Adding outputs for every internal detail.** Export only what callers need to keep the module interface stable.
- **Assuming a sensitive output is absent from state.** Sensitivity redacts display; state access still requires protection.
- **Renaming a required variable without checking callers.** Update every call site and review the resulting plan.
:::

:::exam-lens Exam focus
- Trace values from a caller argument to a child input variable.
- Identify why a parent cannot access a child resource directly.
- Use module outputs to expose selected child values.
- Distinguish input and output scope from provider configuration mapping.
:::

## Summary

- Modules have separate namespaces and explicit boundaries.
- A caller passes arguments that bind to child input variables.
- A child output exposes selected values to its caller.
- Parent modules cannot reference child resources directly.
- Provider configuration is routed separately from ordinary input variables.
- Sensitivity changes display behavior, not state permissions.
