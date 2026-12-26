---
id: tf-l-4c
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-4c
lang: en
title: Shape module inputs and outputs
summary: Declare typed input variables and publish intentional output values at module
  boundaries.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/values/variables
  title: Input Variables
  checked: '2026-12-12'
  expect:
  - Input Variables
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
A platform group is turning a one-off staging configuration into a reusable module. The current file embeds a CIDR, a project label, and an operator-facing endpoint ID in several places. Reviewers cannot tell which values are caller choices and which are implementation details, so the team needs a clear input and output contract.
:::

## What you need to know

### Input variables define a module contract

An input variable lets a caller provide a value to a module. A `variable` block can declare a type, description, default, and validation rules. A required variable has no default. A default is suitable when the value is genuinely optional or has a safe, predictable choice. It should not conceal an environment-specific value that every caller ought to decide.

Type constraints make the contract executable. A string variable should not be used for a list of subnet IDs merely because both can be rendered as text. Types help Terraform detect incompatible input and support useful editor feedback. Descriptions explain intent, units, accepted formats, or ownership. Variable names should describe meaning rather than the current value, such as `environment` instead of `prod`.

### Values can arrive through several mechanisms

At the root module, values may be set with `-var`, a variable definition file, environment variables using Terraform's `TF_VAR_name` convention, or an applicable default. Variable precedence determines which supplied value is selected when multiple mechanisms set the same variable. Teams should choose a predictable interface and avoid leaving multiple competing sources in automation.

A `.tfvars` file is useful for non-secret environment values that belong with a particular run configuration. It is not automatically safe for credentials. Marking a variable `sensitive = true` changes how Terraform displays the value in common output paths, but it does not encrypt the value in state or make a committed file confidential. Secret handling needs an appropriate backend, runtime injection, and access controls.

### Outputs publish selected results

An output block names a value that the module intends to make available. At the root module, outputs can be displayed by the CLI after apply. A parent module can refer to a child module output through `module.<label>.<output>`. Outputs are the stable boundary between a module's internal resources and its callers. They can also be marked sensitive to reduce display exposure, but state remains a consideration.

An output should serve a consumer. Publishing every internal attribute creates a brittle interface and may disclose values that operators should not see casually. Output descriptions explain why the value matters. If a downstream module needs a subnet ID, expose that ID intentionally. If a caller needs only a URL, publishing an entire resource object is unnecessary.

### Variable and output validation solve different tasks

Input validation can reject an invalid caller value with a useful message. For example, an environment variable can permit only known deployment tiers. Validation is evaluated when Terraform evaluates the input. Outputs can use preconditions to assert facts about a result where supported by the construct, while resource preconditions and postconditions describe assumptions around an operation. Do not use a description as a substitute for machine-checked constraints.

Defaults deserve special review. If a required network range is accidentally given a broadly reusable default, every caller may inherit an unsafe value without realizing it. Conversely, making every cosmetic label mandatory burdens callers without improving correctness. Ask whether a caller must consciously choose the value, whether a default is safe, and whether the type captures its shape.

### Root variables and child variables have different callers

The root module's caller is usually a person or automation process that invokes Terraform. A child module's caller is the parent configuration. Each module has its own variable scope. A root variable does not automatically become visible inside a child module. The parent must pass the value as an argument in the module block, which makes the module dependency and configuration contract visible.

Likewise, a child output is not globally visible. The parent reads it through the module call. This explicit flow makes it easier to replace a module, test it with different inputs, and review which information crosses the boundary. The staging conversion should therefore pass environment and CIDR into the child and expose only the endpoint value used by its next consumer. The contract review should include a caller table showing the variable name, type, whether it is required, and the system that supplies it. That table prevents a release pipeline from quietly omitting an input during a module upgrade. Compare old and new module interfaces before changing a shared module, because removing an input or changing its type affects every caller. For outputs, record the consuming module or operator workflow. An output without a consumer often becomes a promise that nobody needs, while a missing output encourages callers to reach into internal resources. Treat input and output changes as API changes and review them in the same change request as the implementation.

## How it works in practice

The root module selects the environment and calls a reusable service module. The child module validates the tier and reports a useful endpoint value.

```hcl
variable "environment" {
  type        = string
  description = "Deployment tier selected by the caller."
  validation {
    condition     = contains(["dev", "stage", "prod"], var.environment)
    error_message = "environment must be dev, stage, or prod."
  }
}

module "service" {
  source      = "./modules/service"
  environment = var.environment
  cidr_block  = var.service_cidr
}

output "service_endpoint" {
  value       = module.service.endpoint
  description = "Endpoint for the deployed service."
}
```

The root declares and supplies its own variables, while the child declares variables matching the arguments passed to it. Terraform does not implicitly copy root variables into a child. The parent reads the child's output using the module address. A team can set `environment` in a tfvars file or its automation interface, then review the plan before applying. Avoid storing credentials in that ordinary file merely because it is convenient.

| Construct | Direction | Purpose |
|---|---|---|
| `variable` | Caller to module | Accept a typed configuration value |
| `module` argument | Parent to child | Pass a value explicitly across a module call |
| `output` | Module to caller | Publish a chosen result |
| `sensitive` | Display behavior | Redact ordinary CLI presentation, not encrypt state |

### Diagnostic follow-up

A child module reports an unsupported argument after the root caller adds `cidr_block`. Compare the child module's declared variables with the names passed in the module block; root variables are not automatically visible inside the child. Also inspect whether the child output used by the root is actually declared. Correct the interface at the intended boundary, then validate and plan. Do not make the child read a root variable by name or expose internal resources merely to silence the error. Keep any sensitive input out of ordinary output because display redaction does not remove a value from state.

:::predict The module call passes `cidr_block`, but validation says the child does not accept it. What files and contract elements should be compared?
Compare the module block argument with the child's variable declarations, then inspect the child outputs referenced by the caller. Parent values cross scope only through declared arguments, and child results through declared outputs. Correct the contract and plan before applying.
:::

:::warning Common pitfalls
- Assuming root variables are visible in children leads to undeclared values. Pass each input through the module block.
- Using a default for an environment-specific network can apply the wrong range quietly. Require the caller to choose it.
- Treating `sensitive` as encryption gives a false security boundary. Protect state and runtime inputs separately.
- Publishing every resource attribute makes a module interface unstable. Export only values callers use.
- Setting a variable description without a type leaves the accepted shape unclear. Declare a suitable type constraint.
:::

:::exam-lens Exam focus
- Identify how root and child variables receive values.
- Choose between required inputs and safe defaults.
- Read a module output reference from a caller.
- Explain the display limits of sensitive variables and outputs.
:::

## Summary

- Variables form explicit typed input contracts.
- A parent passes values into a child module through module arguments.
- Outputs publish chosen values to callers.
- Sensitivity affects presentation, not state encryption.
- Validation can reject bad inputs with actionable messages.
