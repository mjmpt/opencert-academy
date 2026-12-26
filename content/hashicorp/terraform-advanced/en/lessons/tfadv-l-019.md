---
id: tfadv-l-019
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-2e
lang: en
title: Define reliable module input contracts
summary: Use typed input variables, defaults, validation, and nullability to make
  module configuration predictable.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/block/variable
  title: Variable block reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Input variables let you customize Terraform modules without altering their source
    code.
  - If nullable is false in a variable block, then that variable must have a value
    that is not null.
- url: https://developer.hashicorp.com/terraform/language/expressions/type-constraints
  title: Type Constraints (HashiCorp)
  checked: '2026-12-13'
  expect:
  - a collection of named attributes that each have their own type
  - a sequence of values identified by consecutive whole numbers starting with zero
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
A media company is extracting its production network into a reusable Terraform module. Three application teams pass environment names, subnet ranges, and node settings in different forms. The platform team needs invalid inputs to fail before a provider can make a change.
:::

## What you need to know

### Variables form a module interface

An input variable is a named value supplied by a caller or by the root module's execution environment. A child module declares variables as its public arguments. Its caller assigns expressions in the `module` block. In a root module, values can also come from variable files and command-line options. The variable block is therefore a contract: it should say what shape is accepted, which values have defaults, and which constraints represent actual business rules.

Declare a type even when Terraform could infer one from a default. A `string` is not interchangeable with a `number` merely because both can be printed as text. Collection and structural types are especially useful for stable module interfaces. `list(string)` represents an ordered sequence with string elements. `map(string)` associates string keys with string values. An `object` describes named fields that can have different types. A `set(string)` represents unique strings where order is not meaningful. These distinctions help the caller understand how to construct the value and help Terraform reject incompatible shapes.

### Defaults, null, and validation

A variable with a `default` can be omitted by its caller. A variable without one is required unless the calling context supplies a value another way. Defaults should represent a safe, broadly valid choice. Do not provide a default merely to silence a missing-input prompt when the value determines a production location, network boundary, or identity.

Terraform variables are nullable by default. If a caller explicitly supplies `null`, that can override a declared default. Set `nullable = false` when the module requires a real value. For collection or object types, a non-null outer value does not prohibit null nested attributes. Validate nested fields separately when the module needs them to be present.

Type constraints check shape and convert compatible values where Terraform permits. They do not enforce every domain rule. A string type accepts many strings, including an environment name that the organization does not use. Add a `validation` block for a meaningful restriction such as an allowed environment set or a subnet prefix range. Keep the condition readable and make `error_message` explain how a caller can correct the value. Validation runs during planning, before Terraform applies resource changes.

Use validation for rules that belong to the module's input contract. Do not duplicate every downstream provider constraint. Provider-side errors may be more precise for provider-specific fields, and a copied rule can become stale. The module should validate what it owns, such as a required naming convention or a mutually constrained input pair.

### Complex type design

Choose collection types based on semantics. Use a list when order or positional selection matters. Use a set when duplicates and ordering do not matter. Use a map when callers need labels and all values share one type. Use an object when each named property has a distinct role or type. For example, a node pool can be an object with a machine class, a count, and a list of zones.

Type conversion is convenient but can conceal errors. Terraform can convert some tuple/list and object/map values. Conversion between a larger object and a narrower object can discard extra attributes. A set converted to a list has no general ordering guarantee. Do not write module logic that relies on an accidental order or on extra object fields surviving a conversion. Specify the actual shape the module consumes and document the expected keys.

### Variable sensitivity

Mark passwords, tokens, and other secret inputs with `sensitive = true`. This flag marks references as sensitive and redacts their values in many CLI displays. It is not encryption and does not by itself remove a value from state or plan files. Protect state access and avoid exposing secret values through outputs, logs, or generated files. For temporary values that must not be persisted, Terraform has ephemeral mechanisms with additional restrictions. Treat those as a separate storage decision, not as a substitute for marking a sensitive value.

## How it works in practice

The network module accepts an environment and a map of application subnet definitions. Each entry has a CIDR string and an availability-zone label. Keep the interface small, then validate the organization-specific environment and CIDR shape.

```hcl
variable "environment" {
  description = "Deployment environment"
  type        = string
  nullable    = false

  validation {
    condition     = contains(["staging", "production"], var.environment)
    error_message = "environment must be staging or production."
  }
}

variable "subnets" {
  description = "Subnet settings keyed by application"
  type = map(object({
    cidr = string
    zone = string
  }))
  nullable = false

  validation {
    condition     = length(var.subnets) > 0
    error_message = "At least one application subnet is required."
  }
}
```

A caller supplies values with clear keys rather than positional elements:

```hcl
module "network" {
  source      = "./modules/network"
  environment = "production"
  subnets = {
    api = {
      cidr = "10.40.8.0/24"
      zone = "zone-a"
    }
    media = {
      cidr = "10.40.9.0/24"
      zone = "zone-b"
    }
  }
}
```

The `map(object(...))` type ensures each application entry has a string CIDR and zone. The validation condition rejects an empty map. It does not prove that the CIDR is unused in the company network. That requires an authoritative allocation process or another explicit validation source. The distinction matters: a syntactically valid value can still conflict with a route or an existing subnet.

For deployment inputs, keep environment-specific values in a variable file that is access-controlled if it contains sensitive material. Use a non-secret checked-in example file to document the expected shape. A production invocation might use `terraform plan -var-file=production.tfvars`; the reviewer should confirm the selected workspace and file before interpreting the plan. Avoid putting a password in a command-line argument, since command histories and process listings can expose it.

| Interface choice | Appropriate when | Watch for |
|---|---|---|
| `list(string)` | Values have meaningful sequence | Index-based meaning can be fragile when items move |
| `set(string)` | Unique values with no ordering requirement | Iteration order must not carry business meaning |
| `map(string)` | Named keys share one value type | Keys still need an explicit naming rule |
| `object({...})` | A record has named fields with distinct types | Extra attributes may be discarded in conversion |
| `default` | Omission is safe and predictable | An unsafe default can silently target the wrong environment |

### Change ticket: reject a null production boundary

A module accepts an environment and a map of subnet objects. In change CHG-5328, the production caller passes `environment = null` to avoid selecting a default. The plan then reports an unclear downstream failure when a naming expression uses the value. The module declared a default of `staging`, and the author assumed the default would also cover explicit null. The variable documentation and the caller's exact input settle the issue: a default applies when a value is omitted, while explicit null can be accepted unless the variable contract forbids it.

The team declares the environment non-nullable and keeps the allowed values validation for `staging` and `production`. It also validates that at least one subnet is present. The map object type ensures each application entry has a CIDR string and zone string, but it does not prove that the CIDR is unused in the enterprise network. That claim requires an authoritative allocation process. Reviewers inspect the variable error messages and test both an omitted value and an explicit null in a safe validation run. Omission selects the documented safe default; explicit null is rejected at the module boundary.

Good input contracts distinguish shape, presence, and organizational policy. A type constraint describes shape. `nullable = false` addresses the outer value's nullability. A `validation` block captures module-owned rules such as allowed environment names or a required nonempty map. Do not claim that a syntactically valid CIDR is available unless the module has authoritative evidence. Keep defaults conservative, especially when values select a production account, network, or identity. A failure at the boundary is easier to explain than a later provider error with less context.

:::predict CHG-5328 passes an explicit null environment despite a staging default, then fails in a name expression. What input contract change directly rejects this caller value?
Set `nullable = false` on the environment variable and retain validation for the allowed environment names. The default handles omission, while non-nullability rejects the explicit null shown in the ticket before downstream expressions use it.
:::

:::warning Common pitfalls
- **Leaving a variable untyped.** Add a concrete type so malformed caller values fail at the interface.
- **Assuming a default prevents null.** Use `nullable = false` when explicit null must be rejected.
- **Using one broad object without documenting fields.** Declare the fields and their types in the object schema.
- **Relying on collection order accidentally.** Choose list, set, or map according to the actual semantics.
- **Overvalidating provider rules.** Validate module-owned requirements and let the provider report its own detailed constraints.
- **Treating a sensitive flag as state encryption.** Restrict state access and avoid copying secrets into outputs or logs.
:::

:::exam-lens Exam focus
- Select a variable type that matches the caller's data shape and semantics.
- Distinguish Terraform type checking from custom variable validation.
- Predict how a default interacts with a nullable variable.
- Recognize that sensitive marking redacts displays but does not automatically remove values from state.
:::

## Summary

- Input variables define the values a module accepts from its caller.
- Explicit type constraints make simple and complex interfaces easier to validate.
- Defaults make omission possible, while `nullable = false` rejects explicit null.
- Validation expresses additional module rules and reports actionable errors during planning.
- Collection choice communicates ordering, uniqueness, and key semantics.
- Sensitive values still require careful state and output handling.

```oca-lab
{
  "id": "terraform-advanced-019-null-input-branch",
  "type": "branch",
  "title": "Enforce the environment input contract",
  "prompt": "Use the caller value and declared variable behavior to decide.",
  "start": "input",
  "nodes": {
    "input": {
      "prompt": "CHG-5328 explicitly passes null for environment although the variable has a staging default. What should the module change?",
      "choices": [
        {
          "label": "Set nullable to false and keep validation for staging or production.",
          "next": "confirm",
          "verdict": "best",
          "outcome": "Null is rejected at the interface",
          "explain": "The default applies to omission. Non-nullability directly rejects the explicit null in the caller input."
        },
        {
          "label": "Change the default to production so null resolves to the production value.",
          "verdict": "avoid",
          "outcome": "An unsafe environment choice is introduced",
          "explain": "A default does not define explicit null behavior, and production is not a safe fallback for a missing boundary."
        }
      ]
    },
    "confirm": {
      "prompt": "The revised contract rejects null. What does this prove about the subnet values?",
      "choices": [
        {
          "label": "It proves every supplied CIDR is unused and safe to deploy.",
          "verdict": "avoid",
          "outcome": "The module claims evidence it does not have",
          "explain": "A type and local validation can check shape and stated rules, but availability requires authoritative network allocation data."
        },
        {
          "label": "It proves the environment boundary, while subnet availability still needs authoritative allocation evidence.",
          "verdict": "best",
          "outcome": "Input guarantees are not overstated",
          "explain": "Non-nullability and type validation cannot establish that a syntactically valid CIDR is unused in the enterprise network."
        }
      ]
    }
  },
  "trademark": "Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```
