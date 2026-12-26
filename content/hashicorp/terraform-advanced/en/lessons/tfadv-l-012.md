---
id: tfadv-l-012
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-2a
lang: en
title: Enforce configuration assumptions with conditions
summary: Place validation rules at variable, precondition, postcondition, or check
  scope according to when they can be evaluated and whether failure should block progress.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/validate
  title: Validate your infrastructure in Terraform's configuration language (HashiCorp)
  checked: '2026-12-13'
  expect:
  - input variable validations immediately
  - check blocks do not block operations
  - precondition
  - postcondition
- url: https://developer.hashicorp.com/terraform/language/block/variable
  title: variable block reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - condition
  - error_message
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
A platform group maintains a module for internal database instances. Consumers must select an approved environment, a subnet lookup must return a network tagged for database use, and an endpoint health probe should report service trouble without stopping unrelated deployment work. The module author needs to put each assertion at the right evaluation point and communicate failures with useful messages.
:::

## What you need to know

### Variable validation protects the module interface

An input variable declaration can combine a type constraint with one or more `validation` blocks. Type constraints describe shape, such as a string or a map of objects. A validation condition narrows the allowed values to the requirements of this module. For an environment variable, a condition can restrict values to `dev`, `stage`, or `prod`. Terraform evaluates variable validations before it proceeds with a plan, so a failed assertion stops the operation with its `error_message`.

Use this layer when the rule concerns what a caller supplied. A clear message should name the accepted values or the violated requirement. Avoid encoding organizational rules that change often in many child modules. A reusable module should validate the assumptions that make its own behavior correct; a central policy system may enforce broader organization-wide standards.

### Preconditions and postconditions guard relationships

A precondition expresses an assumption that must hold before Terraform creates or uses a particular resource, data source, or output. It can refer to values available in that context, including a resource argument or a data source result. If it fails, Terraform blocks the associated operation. A precondition is useful when a value has the right type but the selected object is not suitable for this specific use.

A postcondition checks a result after Terraform has planned or applied the associated object. For example, a data source can resolve an image, then a postcondition can require a particular owner or tag. A failed postcondition prevents dependent downstream actions from proceeding, but Terraform does not roll back actions that already completed. That makes postconditions appropriate for validating returned properties, not as a substitute for transactional rollback.

Terraform evaluates a condition as early as its values allow. A condition whose inputs are known during planning can fail before apply. One depending on an identifier created by a provider may only become known after apply. Do not promise that every failure occurs before any infrastructure change. Read the references in the expression and identify when those values become available.

### Checks report broader health without blocking

A `check` block validates broader behavior, such as an endpoint response. Terraform runs checks at the end of plan or apply. A failed assertion produces a warning and Terraform continues the current operation. This is intentionally different from a variable validation or resource precondition. Use checks for monitoring and informative assertions where the current operation should continue. Do not use a check for a mandatory security invariant that must prevent resource creation.

Every condition form requires an `error_message`. Write a sentence that tells the operator what failed and how to investigate or correct it. Messages should avoid exposing secrets. If a condition includes sensitive data, make the message describe the requirement without interpolating the secret itself.

| Condition type | Typical subject | Evaluation point | Failure behavior |
|---|---|---|---|
| Variable validation | Caller input | Before plan proceeds | Error stops operation |
| Preconditions | Assumption about an object or output | Before associated action when values are known | Error blocks associated operation |
| Postconditions | Returned or created object property | After planning or apply as needed | Error blocks dependent work, completed actions remain |
| Check assertion | Broader infrastructure health | End of plan or apply | Warning, operation continues |

## How it works in practice

The database module takes a string environment and looks up a subnet selected by the caller. The variable rule catches a typo at the module boundary. The data source precondition checks whether the selected subnet advertises the expected role before the database resource depends on it. The postcondition checks a property returned for the database. Names and attributes vary by provider, so treat this as an illustrative provider-specific schema pattern and verify exact resource fields against the provider documentation used by a real module.

```hcl
variable "environment" {
  type        = string
  description = "Deployment environment for the database."

  validation {
    condition     = contains(["dev", "stage", "prod"], var.environment)
    error_message = "environment must be dev, stage, or prod."
  }
}

variable "subnet_id" {
  type        = string
  description = "Identifier of the subnet selected for the database."
}

variable "backup_enabled" {
  type        = bool
  description = "Whether database backups are enabled."
}

data "example_subnet" "selected" {
  id = var.subnet_id

  lifecycle {
    postcondition {
      condition     = self.tags["Role"] == "database"
      error_message = "The selected subnet must have the database role tag."
    }
  }
}

resource "example_database" "primary" {
  environment = var.environment
  subnet_id   = data.example_subnet.selected.id

  lifecycle {
    precondition {
      condition     = var.environment != "prod" || var.backup_enabled
      error_message = "Production databases require backups to be enabled."
    }
  }
}
```

The data source postcondition checks the result of the lookup. If the selected subnet has a different role tag, Terraform reports the failure and does not proceed as if the lookup were suitable. The database precondition expresses a relationship between the requested environment and backup setting. If those values are known during planning and the condition is false, Terraform can stop before creating the database. A resource precondition should capture a requirement that is specific to the resource being guarded.

For health reporting, a separate check can query an endpoint using an available provider data source. The key behavior is that a failing check does not block the operation:

```hcl
check "service_health" {
  data "http" "service" {
    url = var.health_url
  }

  assert {
    condition     = data.http.service.status_code == 200
    error_message = "The service health endpoint did not return HTTP 200."
  }
}
```

Before relying on this pattern, confirm that the HTTP provider is declared and that its data source is suitable for the network path used by the runner. A check at the end of a run can tell the team that service behavior is degraded, but the infrastructure operation may still finish. If an unhealthy endpoint must prevent a deployment, use a blocking precondition with a value available at the proper stage, or enforce the rule in a deployment gate that has the necessary health evidence.

The author should test representative valid and invalid inputs. Use `terraform plan` with a disposable test configuration and values that exercise each branch. Confirm the diagnostic names the intended condition and that a failed postcondition does not mislead operators into expecting rollback. Review the plan and state in an isolated environment before applying changes to production.

### Change ticket: where should a failing assumption live?

A service module accepts a requested instance size, reads an image identifier from a data source, and exports the selected image for a downstream deployment. In a review of change CHG-4910, a variable validation rejects the caller's unsupported size before any provider lookup. A postcondition then rejects an image whose returned architecture does not match the module's declared target. A separate check reports that the image is older than the team's preferred baseline, but the plan remains reviewable. The team had first put all three rules in one check block. The check emitted warnings and allowed an unsupported size to reach resource planning, which was not the intended contract.

The first explanation offered was that the check block was broken because the pipeline continued. The actual distinction is operational: check assertions report conditions and do not block operations. The size is an input contract and belongs in variable validation. The architecture requirement concerns a value returned after evaluation and belongs near the resource or output whose correctness depends on it. The age threshold is useful monitoring information, but the team has explicitly chosen not to block a plan over age alone. Keeping these meanings separate makes a failure understandable to the next operator.

Before adding a condition, state what evidence it can inspect and what should happen when the condition is false. If the required value is available at input time, validate the input. If it becomes available only after a resource or data source is evaluated, use a precondition or postcondition at the relevant boundary. A check block suits an assertion that should be visible without blocking the operation. Write an error message that names the rejected value category and the corrective action, without printing sensitive input. Then test the condition with a known failing case and confirm the resulting behavior matches the ticket's policy.

:::predict CHG-4910 requires an unsupported instance size to stop before resource planning, while an old but usable image should only be reported. Which condition placement matches both outcomes?
Put the allowed-size rule in variable validation so an invalid caller value blocks progress early. Put the age observation in a check block because the team wants a report without blocking. The architecture guarantee belongs at the resource or output boundary where the returned image value is available and must satisfy the module promise.
:::

:::warning Common pitfalls
- **Using variable validation for a property known only after lookup.** Validate caller input at the variable; validate a looked-up object's returned attributes with a postcondition.
- **Using a check for a mandatory gate.** A failed check warns and continues. Put blocking requirements in an appropriate validation or precondition.
- **Assuming a failed postcondition rolls back resources.** It can stop dependent work, but already completed provider actions are not undone.
- **Writing messages that expose secret values.** Describe the failed requirement without interpolating credentials or tokens.
- **Assuming every condition runs before apply.** Unknown values can defer evaluation until Terraform has obtained them.
:::

:::exam-lens Exam focus
- Match variable validation to constraints on caller-supplied values.
- Distinguish preconditions from checks by whether failure must block progress.
- Use postconditions to assert properties of computed or returned objects.
- Predict when a condition can run based on value availability.
- Explain why a failed postcondition is not an automatic rollback.
:::

## Summary

- Variable validation checks module inputs before the plan proceeds.
- Preconditions guard assumptions needed by a particular object or operation.
- Postconditions test results and can prevent dependent work, without undoing completed changes.
- Check failures are warnings and do not block the current operation.
- Terraform evaluates conditions when their required values become available.
- Useful error messages state the failed requirement without revealing secrets.
