---
id: tf-l-4g
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-4g
lang: en
title: Validating configuration with custom conditions
summary: Place each validation rule at the point where Terraform has the values needed
  to enforce the organization’s network and availability requirements.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/validate
  title: Validate your infrastructure in Terraform’s configuration language
  checked: '2026-12-12'
  expect:
  - Validation helps you verify that your Terraform configuration works as you intend
  - preconditions
- url: https://developer.hashicorp.com/terraform/language/values/variables
  title: Use input variables to add module arguments
  checked: '2026-12-12'
  expect:
  - input variables
  - optional validation block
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
A change request proposes a database subnet at 0.0.0.0/0 and sets the production application tier to one node to reduce cost. The configuration parses, and the cloud provider accepts both values. During review, the platform engineer asks how to make the team's network and availability requirements executable before the deployment window. The change needs checks attached to the right inputs and resources, with clear failure behavior for the approver.
:::

## What you need to know

### Validation is attached to the decision it protects

Terraform has several condition mechanisms with different timing and consequences. A variable validation checks an input value before Terraform generates a plan. It is the right place for a caller-facing contract such as an allowed environment name or a minimum node count. A `precondition` checks an assumption attached to a resource, data source, or output. A `postcondition` checks a guarantee about a result. A `check` block monitors an assertion after planning or applying and reports a warning when it fails. Choosing the nearest mechanism makes failures easier to explain and avoids treating a monitor as a gate.

Each condition has a Boolean `condition` expression and an `error_message`. The expression can use values available in its evaluation context. The message should tell the operator which input or assumption needs attention. Avoid putting credentials or customer data in a message because diagnostics are often copied into tickets and CI logs.

### Variable validation rejects bad requests early

A module can declare `variable "environment"` as a string and use a validation block to accept only `dev`, `stage`, or `prod`. Terraform evaluates that rule before planning, so a typo fails before a provider proposes changes. Use variable validation for a property of the supplied value itself. It is not a substitute for checking a remote resource attribute that is only known after provider evaluation.

Validation rules make a reusable module's interface explicit. A child module should validate constraints it owns, such as a DNS label format or a supported deployment tier. A root module can enforce organization-specific policy around how that child is used. Duplicating the same rule at every call site creates drift and inconsistent messages.

### Preconditions and postconditions mark assumptions and guarantees

A resource precondition states what must be true before that resource can be created or changed. For example, an application subnet resource can assert that the selected CIDR is inside the approved private range. A data source precondition can reject a lookup result that violates a required property. Terraform evaluates these when it creates a plan if the inputs are known. If an expression depends on a value that is unknown until apply, evaluation can be delayed.

A postcondition checks what a resource or data source actually returned. Suppose a lookup selects a database image, and the module requires encrypted storage. The postcondition can inspect the resulting attribute and stop downstream operations if the guarantee is absent. A postcondition failure does not roll back actions that Terraform has already completed. Plan and apply order matters, so design dependencies to avoid creating avoidable side effects before a critical guarantee is checked.

### Checks report drift in assumptions without blocking the run

A `check` block is suitable for ongoing assertions such as verifying that a service endpoint responds. Terraform runs checks at the end of plan or apply. A failed check emits a warning and continues the operation. That behavior distinguishes checks from preconditions and postconditions, which block the associated operation when their conditions fail. HCP Terraform can also run continuous validation for configured checks when workspace health checks are enabled.

Use a check when the operator should receive a signal and decide what to do next. Do not use it to enforce a security boundary or prevent a known invalid resource from being created. A warning-only assertion cannot provide that guarantee.

### Plan-time knowledge controls when a rule can run

Terraform evaluates conditions as early as the required values are available. Variable validation runs before planning. Preconditions generally run after Terraform has built a plan but before the associated object is created. Postconditions run after the result is available. Checks run at the end of plan or apply. Unknown values can defer a condition until apply. This timing explains why two conditions in the same configuration may fail at different stages.

A failed condition should be interpreted with its stage. A variable error means the request did not satisfy the module contract. A precondition means an assumption for one object was false. A postcondition means the observed result failed a guarantee. A check warning means the assertion failed but Terraform continued. These are different operator actions, not interchangeable wording for “validation failed.”

## How it works in practice

The change request supplies a database subnet and application size. The module validates caller inputs, then attaches a precondition to the subnet resource. This example uses a value known from configuration and requires an approved private CIDR prefix. The expression is deliberately simple enough to review; production network policy should use a tested CIDR function or an explicit approved range set.

```hcl
variable "environment" {
  type = string
  validation {
    condition     = contains(["dev", "stage", "prod"], var.environment)
    error_message = "environment must be dev, stage, or prod."
  }
}

variable "app_nodes" {
  type = number
  validation {
    condition     = var.app_nodes >= 2 && var.app_nodes <= 12
    error_message = "app_nodes must be between 2 and 12."
  }
}

resource "terraform_data" "network_policy" {
  input = var.database_cidr
  lifecycle {
    precondition {
      condition     = can(cidrnetmask(var.database_cidr)) && startswith(var.database_cidr, "10.")
      error_message = "database_cidr must be a valid CIDR in the approved 10.0.0.0/8 range."
    }
  }
}

output "database_cidr" {
  value = terraform_data.network_policy.output
  precondition {
    condition     = var.environment != "prod" || var.app_nodes >= 3
    error_message = "production requires at least three application nodes."
  }
}
```

The `terraform_data` resource gives the configuration a resource lifecycle for the policy example without provisioning a cloud object. In a real module, place the precondition on the network resource whose creation depends on the CIDR. The `can` expression converts invalid CIDR parsing into a false result, allowing the custom message to explain the accepted input. A plan with `environment = "production"` stops at variable validation. A valid environment with one production node fails the output precondition. Do not assume that one failed rule means all later rules have run; Terraform stops relevant operations when blocked.

Review the plan as a change artifact after conditions pass. `terraform validate` checks configuration structure and internal consistency, but it does not evaluate every condition against a particular workspace's variable values. `terraform plan` evaluates rules with the values and provider data available for that run. Preserve both the source rule and its resulting diagnostic in the change record.

| Mechanism | Typical target | Failure behavior | Best timing |
|---|---|---|---|
| Variable validation | Caller-supplied value | Stops before planning | Input contract |
| Preconditions | Assumption for an object | Blocks associated operation | Before object action |
| Postconditions | Result property | Blocks dependent work | After result is known |
| Check block | Ongoing assertion | Warning, operation continues | End of plan or apply |

### Diagnostic follow-up

The production input `app_nodes = 1` passes variable validation, while the output precondition reports that production requires at least three nodes. Check the diagnostic stage and the rule attached to each decision. The variable rule only permits a broad numeric range, while the precondition encodes the production relationship. If the requirement is a caller input contract, move or add a suitable validation that can evaluate the environment and node count together. If it is a resource-specific assumption, keep a precondition on the relevant resource. Do not replace a blocking rule with a `check` block: a failed check warns and continues.

:::predict A production plan accepts `app_nodes = 1` at variable validation but fails a precondition requiring three nodes. Which contract and rule should be reviewed, and why is a check block not equivalent?
Compare the environment and node-count input validation with the object precondition and decide where the requirement belongs. A `check` failure only warns and lets the operation continue, so it cannot replace a blocking input rule or precondition.
:::

```oca-lab
{
  "id": "tf-l-4g-choose-a-blocking-terraf",
  "type": "branch",
  "title": "Choose a blocking Terraform condition",
  "prompt": "Distinguish a warning check from a condition that protects a required input.",
  "trademark": "Illustrative Terraform administration exercise based on Terraform documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Production with one node passes input validation but fails a precondition. What should be checked?",
      "choices": [
        {
          "label": "Replace the precondition with a check because both contain condition expressions.",
          "verdict": "avoid",
          "outcome": "A failed check warns and the operation continues.",
          "explain": "Keep a blocking mechanism for a required constraint."
        },
        {
          "label": "Remove the rule because the provider accepted the configuration.",
          "verdict": "avoid",
          "outcome": "Provider acceptance does not satisfy the team's availability requirement.",
          "explain": "Make the requirement executable at the appropriate stage."
        },
        {
          "label": "Review the combined environment and node contract and decide whether validation or a resource precondition owns the blocking rule.",
          "verdict": "best",
          "outcome": "The reviewer attaches the requirement to the right decision boundary.",
          "explain": "A check block is warning-only and cannot enforce this requirement.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The rule is a caller contract requiring at least three nodes in production. What should the module do?",
      "choices": [
        {
          "label": "Validate the environment and node count as caller inputs with a clear error, and retain separate resource conditions only for resource-specific assumptions.",
          "verdict": "best",
          "outcome": "The failure occurs at the interface where the caller supplied invalid values.",
          "explain": "Plan again and confirm the blocking diagnostic occurs before provider changes."
        },
        {
          "label": "Move it to a warning-only check and rely on the approver to notice.",
          "verdict": "avoid",
          "outcome": "The infrastructure can proceed with an explicitly invalid request.",
          "explain": "Use variable validation for a blocking input contract."
        },
        {
          "label": "Hard-code three nodes in every resource without validating input.",
          "verdict": "avoid",
          "outcome": "The caller contract stays unclear and may be bypassed elsewhere.",
          "explain": "Validate the provided configuration explicitly."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Putting a resource result rule in variable validation.** Variables may not contain the remote result. Attach a postcondition to the resource or data source that produces it.
- **Treating a check warning as an enforcement control.** Checks do not stop the operation. Use a precondition or postcondition when a failed assertion must block work.
- **Assuming every rule runs during plan.** Unknown values can postpone evaluation. Read the diagnostic stage and determine which attributes were available.
- **Writing vague error messages.** “Invalid configuration” does not help the caller. Name the violated contract without including sensitive values.
- **Expecting postconditions to undo prior changes.** They can stop downstream work, but already completed provider actions are not automatically reversed.
- **Using `terraform validate` as a substitute for a plan.** Validation checks syntax and internal consistency. A plan evaluates configuration in a particular run context.
:::

:::exam-lens Exam focus
- Match variable validation, preconditions, postconditions, and checks to their evaluation target.
- Distinguish blocking failures from warning-only check failures.
- Identify why an unknown value can defer a rule until apply.
- Select a condition mechanism that enforces the intended assumption or guarantee.
:::

## Summary

- Variable validations define contracts for input values and run before planning.
- Preconditions guard assumptions for resources, data sources, and outputs.
- Postconditions inspect results and can block dependent operations.
- Check blocks report failed assertions as warnings and allow the operation to continue.
- A condition runs when its required values become available.
- `terraform validate` and `terraform plan` answer different questions.
