---
id: tfadv-l-011
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-2a
lang: en
title: Validate Terraform configuration before planning
summary: Use formatting, initialization, validation, and planning to catch distinct
  classes of configuration defects before an infrastructure change.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/validate
  title: terraform validate command (HashiCorp)
  checked: '2026-12-13'
  expect:
  - validates the configuration files in a directory
  - does not validate remote services
- url: https://developer.hashicorp.com/terraform/cli/code
  title: Format and validate Terraform configuration (HashiCorp)
  checked: '2026-12-13'
  expect:
  - validates the syntax and arguments of the Terraform configuration files in a directory
  - terraform fmt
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
A regional operations team adds a module that creates a private service network. The pull request passes a text review, but its first plan fails because a resource argument is misspelled. The team needs a repeatable local and CI sequence that catches language and module wiring errors before anyone reviews proposed infrastructure actions.
:::

## What you need to know

### Validation answers a bounded question

`terraform validate` checks whether configuration in the current directory is syntactically valid and internally consistent. It can detect invalid HCL, unsupported arguments, incorrect attribute names, and type mismatches Terraform can determine from the installed schemas. It is useful for module authors because it does not require the module's production input values or existing state. It is not a remote health check. It does not prove that a cloud API accepts a value, that credentials work, that a resource is reachable, or that a plan is safe.

Validation requires an initialized working directory. Terraform must have the referenced providers and modules installed so it can understand their schemas. A normal `terraform init` can configure and access a backend. For a reusable module check where remote backend access is unnecessary, `terraform init -backend=false` initializes the directory without accessing the configured backend. That distinction lets CI validate code without granting it state access.

### Separate formatting, validation, and planning

`terraform fmt` applies Terraform's canonical formatting rules. Formatting improves consistency but does not check whether a name exists in a provider schema. `terraform validate` checks structure and internal consistency. `terraform plan` evaluates a concrete configuration in the context of input values, state, and provider refresh behavior. A plan includes validation, but it answers a broader operational question and may need credentials and access to remote systems.

These commands have different failure meanings. A formatting diff calls for a source cleanup. A validation error is often a language, type, provider schema, or module interface defect. A plan error can involve supplied values, permissions, remote API behavior, state, or an attempted change. Treating every failure as “Terraform is broken” wastes time. First classify the stage and then inspect the diagnostic location and detail.

### What validation does not establish

Validation is intentionally independent of variable values and existing state in ordinary use. It cannot determine whether a selected subnet belongs to the intended network if that relationship depends on runtime values. It cannot tell whether a provider will accept a region-specific image identifier. It also does not contact remote services to prove they are healthy. Use validation early, then plan in the intended workspace with reviewed inputs. Use policy, tests, provider-specific checks, and operational review for guarantees that static configuration checks cannot provide.

JSON output can help automation consume results. `terraform validate -json` returns a machine-readable object with a validity summary, error and warning counts, and diagnostics. A CI integration should still handle failures that occur before Terraform begins producing JSON. Preserve diagnostic details in logs so the author can identify the file and expression. Do not treat warnings as errors unless the repository deliberately defines that policy.

| Check | Main question | Usually needs remote credentials? | Best place |
|---|---|---:|---|
| `terraform fmt -check` | Is formatting canonical? | No | Editor or CI |
| `terraform validate` | Is configuration internally consistent? | No, with backend disabled | Module CI |
| `terraform plan` | What would this input and state combination do? | Often | Reviewed deployment workflow |

## How it works in practice

The network module author adds a `terraform` block, provider requirement, and a resource. The following example intentionally makes the validation boundary visible. It uses a provider schema supplied by the initialized provider package; it does not prove a real address range is approved by the network team.

```hcl
terraform {
  required_providers {
    example = {
      source  = "hashicorp/example"
      version = "~> 1.0"
    }
  }
}

variable "network_name" {
  type        = string
  description = "Name assigned to the private network."
}

resource "example_network" "private" {
  name = var.network_name
}
```

In the module directory, CI can execute:

```sh
terraform fmt -check -recursive
terraform init -backend=false
terraform validate
```

Formatting checks every nested module without rewriting the checkout. Initialization downloads or selects dependencies and creates the local working metadata. The `-backend=false` flag avoids initializing remote state. Validation then checks syntax and provider/module schemas. Pinning and committing the provider lock file makes the selected provider package reviewable and repeatable, while the version constraint communicates which versions the configuration permits.

Suppose validation reports an unsupported argument at `example_network.private`. Inspect the provider documentation for that resource and compare the schema version Terraform installed. Do not try an apply to see whether the typo works. Correct the name, rerun formatting and validation, and review the diff. If the diagnostic instead says a string was supplied where a list is required, fix the value's type or the module interface rather than suppressing the message.

After static checks pass, a deployment pipeline can create a plan with the intended variable file and workspace. For example:

```sh
terraform plan -var-file=staging.tfvars -out=staging.tfplan
terraform show staging.tfplan
```

The plan step supplies run context and may refresh remote objects through the provider. Review the selected workspace, variable source, resource actions, replacements, and any sensitive values before approval. A successful validation step does not authorize applying a plan. It only removes one class of defects before the more context-dependent review.

When a provider or module cannot be downloaded, validation may stop during initialization. That is a dependency or network problem, not evidence that the HCL is invalid. CI can use an approved provider mirror and cached module sources, while retaining the same configuration validation step. Avoid silently deleting the lock file during an incident because dependency selection can change. Restore network access or repair the approved mirror, then repeat initialization and validation.

For editor feedback, run formatting and validation after a focused edit. In CI, keep the module check separate from plan and apply jobs. The validation job can run with limited permissions, while a later planning job receives only the credentials necessary for its target environment. This separation narrows the impact of a compromised validation runner and makes logs easier to interpret.

### Change ticket: a clean validation is not a safe change

A network team opened change CHG-4821 to add a subnet to a shared module. The pull request shows a clean `terraform fmt` diff and `terraform validate` succeeds after initialization. The plan nevertheless proposes replacing a route table association. Reviewers initially disagree: one suspects a provider defect, another suspects an accidental edit to the module call. The evidence resolves the disagreement. The configuration diff changes only the subnet input, while the plan identifies an old association key that no longer appears in the configuration. Validation confirms that the configuration is internally well formed. It does not compare the desired infrastructure with remote objects or prove that the proposed replacement is acceptable.

The reviewer asks the author to confirm the selected workspace and variable file, then inspect the planned address and values. The author finds that the intended subnet map key was renamed in a separate commit. Because instance identity is tied to the key, Terraform treats the old address as removed and the new address as added. The plan is therefore consistent with the configuration, even though the ticket expected an additive change. The team restores the established key and regenerates the plan. The revised plan adds the intended subnet and contains no association replacement. This sequence separates syntax and configuration checks from change review. A green validation result is useful evidence, but it answers a narrower question than a plan review.

Use the output as evidence rather than as a ceremonial pass. A formatting change should be explainable in the diff. Initialization should select the intended providers and modules for the working directory. Validation should be run after initialization and against the same directory that will be planned. The plan should be saved or reviewed under the same inputs that the apply process will use. If a plan contains an unexpected replacement, identify its address and the configuration or state relationship before proceeding. Re-running a command without changing evidence does not explain the replacement.

:::predict CHG-4821 has a clean format diff and validation passes, but the plan replaces a route table association after a subnet map key changed. What evidence should decide whether the change is ready?
The changed map key and the planned old and new instance addresses explain the replacement. Restore the stable key if the ticket requires an additive subnet change, then regenerate and review the plan. Validation cannot approve the remote effect because it checks configuration structure, not whether the infrastructure change matches the ticket.
:::

:::warning Common pitfalls
- **Treating `validate` as a cloud API test.** It does not contact remote services. Follow it with a plan or service-specific test when remote behavior matters.
- **Running validation before initialization.** Provider and module schemas may be missing. Initialize dependencies first, and disable backend access when the check does not need state.
- **Assuming successful validation means a safe change.** Validation does not evaluate the production plan. Review the plan in the correct workspace with intended inputs.
- **Using `fmt` as a semantic check.** Formatting only changes layout. Keep validation as a separate gate.
- **Giving every CI stage broad credentials.** Static checks usually do not need production state access. Reserve access for context-dependent jobs.
:::

:::exam-lens Exam focus
- Identify what syntax and internal consistency checks can establish.
- Distinguish formatting, validation, and plan behavior.
- Explain why initialization is needed before validation.
- Select `init -backend=false` when validation should avoid backend access.
- Recognize that provider API behavior and remote state are outside ordinary validation.
:::

## Summary

- `terraform validate` checks configuration structure and internal consistency.
- Validation needs provider and module dependencies initialized.
- `terraform init -backend=false` prepares dependencies without accessing a configured backend.
- Formatting, validation, and planning answer different questions.
- A successful validation does not prove remote APIs, credentials, or a proposed change are safe.
- Keep static checks low privilege and review a contextual plan separately.

```oca-lab
{
  "id": "terraform-advanced-011-validation-review-branch",
  "type": "branch",
  "title": "Review the subnet change evidence",
  "prompt": "Use the ticket and plan evidence before choosing each action.",
  "start": "plan",
  "nodes": {
    "plan": {
      "prompt": "CHG-4821 changes only the subnet input, but the plan replaces an association after its map key changed. What should the reviewer do?",
      "choices": [
        {
          "label": "Restore the established key and regenerate the plan, then confirm the association replacement disappears.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The plan matches the additive ticket intent",
          "explain": "The changed key explains the old and new instance addresses. A regenerated plan tests whether the replacement was caused by the identity change."
        },
        {
          "label": "Approve because format and validation passed.",
          "verdict": "avoid",
          "outcome": "Remote effects remain unexplained",
          "explain": "Formatting and validation do not establish that the plan matches the ticket. The replacement needs address-level review."
        }
      ]
    },
    "verify": {
      "prompt": "After restoring the key, the new plan adds the subnet and shows no association replacement. What is the right disposition?",
      "choices": [
        {
          "label": "Apply the earlier plan because it was generated first.",
          "verdict": "avoid",
          "outcome": "The known replacement is retained",
          "explain": "The earlier plan contains the unexplained replacement. The corrected configuration requires reviewing its newly generated plan."
        },
        {
          "label": "Approve the reviewed plan only after confirming its workspace and variable file match the change record.",
          "verdict": "best",
          "outcome": "The exact planned inputs are traceable",
          "explain": "The revised actions fit the ticket, and confirming execution context ensures the reviewed evidence applies to the intended environment."
        }
      ]
    }
  },
  "trademark": "Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```
