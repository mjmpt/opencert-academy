---
id: tf-l-3c
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-3c
lang: en
title: Validate configuration structure before planning
summary: Validate configuration structure before planning.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/validate
  title: terraform validate command reference
  checked: '2026-12-12'
  expect:
  - syntactically valid and internally consistent
  - terraform validate command
- url: https://developer.hashicorp.com/terraform/intro/core-workflow
  title: Overview of the core Terraform workflow
  checked: '2026-12-12'
  expect:
  - core Terraform workflow
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A financial services team accepts infrastructure pull requests from several service owners. A typo in a nested block survives code review and fails only after a costly plan job starts. The platform team adds a fast validation gate, while clarifying that structural validation cannot prove the target account, permissions, quotas, or runtime behaviour are correct.

## What you need to know

### Validation checks structure and internal consistency

`terraform validate` checks Terraform configuration files in a directory for syntactic validity and internal consistency. It can identify malformed expressions, invalid references, and arguments that do not match the provider schema Terraform has available. It is most useful after initialization, because provider and module packages help Terraform interpret the configuration. Validation is local to the configuration and its dependencies. It does not need to successfully change remote infrastructure.

Validation does not calculate the full set of actions for current remote objects. It does not replace planning. It cannot prove that credentials can create a resource, that a region supports the requested feature, that a quota is available, or that a naming choice satisfies company policy. A structurally valid resource can still be operationally impossible or inappropriate. Treat a passing result as evidence about configuration structure, not a general health certificate.

### Formatting, validation, and planning answer different questions

`terraform fmt` formats Terraform files into a consistent style. It can change whitespace and layout, but it does not assess whether an argument is supported or whether the chosen value is correct. Validation checks structure after required dependencies are prepared. Planning evaluates the configuration with variables, state, and provider access to calculate proposed actions. A team may run all three in CI, but should label their results separately so an author can see which kind of check failed.

A pull request workflow commonly initializes a clean checkout, checks formatting, validates the configuration, and then plans in a controlled environment. The plan stage may require backend access, input variables, and an authenticated provider identity. Keep those permissions as narrow as practical. A successful static validation should not require production credentials merely to catch a misspelled argument.

### Read failures at the layer that produced them

A parser error points to syntax or expression structure. An unsupported argument often indicates a mismatch with the installed provider schema, which may arise from using a provider version different from the one the configuration expects. A missing provider or module suggests initialization did not complete or dependency declarations are wrong. Fix the earliest failing layer and repeat the appropriate gate. Skipping validation to see whether a later command succeeds only delays feedback and makes failures harder to diagnose.

Validation also cannot infer organizational intent. A syntactically valid CIDR may overlap another network. A region can be supported by a provider and still violate data residency requirements. A name can pass schema checks and breach an internal naming convention. Policy checks, human review, and plan inspection cover those separate concerns. In a regulated process, retain validation output and plan evidence with the same revision, while making clear what each artifact establishes.

## How it works in practice

A service owner adds a bucket for monthly exports. The illustrative configuration includes a required provider and one resource. The selected provider version and resource arguments must be checked against the team's dependency lock file and the matching AWS provider documentation. The sample bucket name is a teaching value and should not be copied into an account.

```hcl
terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = "us-west-2"
}

resource "aws_s3_bucket" "monthly_exports" {
  bucket = "finance-monthly-exports-example"

  tags = {
    Service = "billing"
    Data    = "monthly-exports"
  }
}
```

The pull request job starts from a clean checkout and runs:

```sh
terraform init -backend=false
terraform fmt -check -recursive
terraform validate
```

Using `-backend=false` during initialization is appropriate for validation when the job does not need a backend connection; it does not prepare state for a production plan. Teams should follow the Terraform CLI guidance for their automation setup. If validation reports an unsupported argument, compare the code with the installed provider schema and the lock file. If it passes, a separate plan job still needs the intended backend, workspace, variables, and provider identity.

In this review, validation passes but the plan identifies an unexpected replacement because a lifecycle-relevant argument changed. The reviewer does not dismiss the replacement on the strength of the green validation check. They compare the action with the ticket and ask whether existing data would be lost or interrupted. Separately, a policy scanner checks the naming and region rules. Approval follows only when the change owner understands the plan and all required controls pass. After apply, the service owner verifies access and retention behavior.

| Tool or stage | Main question answered | Typical gap that remains |
|---|---|---|
| `terraform fmt` | Is source formatted consistently? | Syntax, schema, and remote effects |
| `terraform validate` | Is configuration syntactically valid and internally consistent? | Remote state, permissions, quotas, and intent |
| `terraform plan` | What actions follow from this configuration and context? | Approval and post-change service health |
| Policy check | Does configuration satisfy encoded organizational rules? | Rules not represented in the policy set |
| Operational test | Does the deployed service behave as expected? | Future drift or untested failure modes |

## Common pitfalls

- **Treating formatting as correctness.** Run validation after formatting because layout and structural validity are separate properties.
- **Running validation before dependencies are initialized.** Prepare the working directory so provider and module schemas can be loaded.
- **Reading a valid result as proof of remote feasibility.** Use a plan with the proper backend and identity to evaluate remote context.
- **Ignoring provider version differences.** Compare arguments with the schema selected by the lock file, not a remembered version.
- **Using an old validation result after editing the pull request.** Run the gate against the exact revision under review.
- **Assuming policy intent is encoded in the provider schema.** Use separate policy checks and reviewer judgment for organizational requirements.

## Exam focus

- Describe what `terraform validate` checks and when initialized dependencies are needed.
- Distinguish formatting, validation, and planning by the evidence each provides.
- Recognize provider schema mismatch as one cause of unsupported-argument errors.
- Identify account permissions, quotas, remote differences, and organizational policy as outside validation's guarantee.
- Choose the next check based on the type of validation result and operational question.

When an error names a line inside a module, inspect that module version and its inputs before changing the root resource. A root-level validation result applies only to the initialized dependency set used by that invocation. Preserve the command output with the commit identifier so a later reviewer can reproduce the gate.

## Summary

- Validation checks configuration syntax and internal consistency against available schemas.
- Initialization supplies providers and modules needed to interpret the configuration.
- Formatting improves consistency but does not establish validity.
- Planning evaluates proposed actions against state and remote provider information.
- Policy and service checks answer questions outside structural validation.
- Run each gate on the revision that will actually be reviewed and planned.
