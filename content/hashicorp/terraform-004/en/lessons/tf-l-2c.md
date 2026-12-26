---
id: tf-l-2c
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-2c
lang: en
title: Configure provider aliases for a split cloud estate
summary: Configure provider aliases for a split cloud estate.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/providers/configuration
  title: Provider block reference for the Terraform configuration language
  checked: '2026-12-12'
  expect:
  - provider blocks
  - alias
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

:::brief Scenario
A retail group separates its production account from its security account. The network team owns a shared audit log in the security account, while the application team owns a workload in production. A single Terraform root module must declare both provider configurations and make the cross-account destination explicit. The change review requires the plan to show which account receives each object.
:::

## What you need to know

### A provider configuration is an operational target

A provider is a plugin that Terraform uses to interact with an API. A `provider` block configures one instance of that plugin. Settings such as region, endpoint, or authentication context depend on the provider. A configuration with no `alias` is the default configuration for that provider. Additional configurations use distinct aliases. The alias is a name in the Terraform configuration. It is not a cloud account ID, credential, policy, or security boundary.

A resource or data source can choose a non-default configuration with its `provider` meta-argument. If it omits that argument, Terraform associates it with the default provider configuration for its type. This rule makes short examples concise, but it can conceal intent in a root module spanning accounts or regions. Explicit selection on sensitive resources gives reviewers a direct clue about where Terraform will send requests. Review the referenced provider block too: an alias named `security` does not prove that the configured identity is actually authorized for the security account.

### Root modules own provider configuration

Reusable child modules generally declare provider requirements and receive configurations from the caller. A root module configures the actual providers and controls the mapping at the module call. A child module does not automatically gain every root alias simply because the alias exists. The caller must pass configurations when the child needs non-default instances, and the child must be designed to accept the corresponding provider names. This boundary is useful: a module can remain reusable while the environment-specific root decides which account is used.

When reading a configuration, trace three things separately: the resource address, the provider local name, and the identity mechanism. A provider alias can point at a different region while reusing the same credentials, or use a distinct profile that authenticates elsewhere. Provider-specific authentication rules determine the final identity. IAM policy then determines which actions are allowed. A successful `terraform validate` does not prove that authentication or authorization will work against a live API.

### Make intent inspectable without committing secrets

Provider settings should avoid long-lived secrets in source. Use an approved environment, profile, workload identity, or other provider-supported mechanism. A provider block can name a profile, but that local profile must exist in the execution environment and should not be assumed to exist on another runner. Keep account identity checks in the change procedure. For example, a pipeline can check the authenticated principal before producing a plan, then retain the non-secret identity result alongside the plan record.

Names such as `security` and `production` describe purpose better than `secondary` or `p2`. A name is still only a label, so compare it with the actual configuration values. If provider arguments are expressions, inspect the variable values and workspace context used by the run. The same files can select different targets when inputs differ. That is why a reviewed provider map and a reviewed plan belong to one precise revision and input set.

## How it works in practice

The operator keeps the default AWS configuration for production and declares a second configuration for the security account. These profile names are illustrative local credential profiles; no secrets belong in the file. The resource uses an explicit provider reference. A real team should use its tested provider version constraint and verify the current AWS provider schema for every resource argument.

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
  region  = "us-west-2"
  profile = "retail-production"
}

provider "aws" {
  alias   = "security"
  region  = "us-east-1"
  profile = "retail-security"
}

resource "aws_s3_bucket" "application_logs" {
  bucket = "retail-app-logs-example"
}

resource "aws_s3_bucket" "audit_archive" {
  provider = aws.security
  bucket   = "retail-audit-archive-example"
}
```

The first bucket uses the default provider because it has no `provider` argument. The second explicitly selects `aws.security`. That syntax makes configuration intent visible, but the profile values and account mapping still need runtime verification. An operator can inspect identity using the cloud CLI under each configured profile before Terraform runs, following the organization's approved procedure. Avoid assuming that a profile name by itself proves the account number.

A safe review proceeds in a fixed order. Confirm the working directory and exact commit. Read both provider blocks and determine where their identity values come from. Check that the selected identities correspond to the ticket's accounts. Initialize so Terraform has the declared provider package, then validate the configuration. Produce a plan using the intended backend, workspace, and variables. In the plan, inspect resource actions and target details where available. A plan showing two bucket addresses is not enough if account context is ambiguous. Attach the identity check and plan to the change record, then require the normal approval before apply.

If a reusable module creates the audit destination, move provider selection to the caller's module mapping rather than hard-coding account credentials in the child. Review the module's provider requirements and aliases. The caller should pass the intended root configuration explicitly. Then inspect the plan generated from that root, since a child module's code alone cannot establish the target environment.

| Configuration choice | Useful when | Review question |
|---|---|---|
| Default provider only | One clear account and region are in scope | Which identity supplies the default? |
| Aliased provider plus explicit resource selection | A few resources target another account or region | Does the alias resolve to the expected identity and region? |
| Provider mapping at a module call | A reusable child module must act in a caller-selected account | Does the child declare and receive the expected provider name? |
| Separate root configuration | Environments have distinct lifecycle or access boundaries | Is the backend and workspace also separated as intended? |


### Diagnostic review

### Worked diagnostic: the audit log is sent to the workload account

A plan for the retail group’s cross-account change shows the audit log resource using the default AWS provider. Its configured destination should be in the security account, but the provider alias `aws.security` is not present on that resource. The default configuration points at production. The alias exists elsewhere in the root module, yet an alias name alone does not route a resource unless the resource or child-module call selects it.

Stop before apply. Record the resource address, provider selection, active workspace, nonsecret account identity output, region, variable inputs, and plan destination attributes. Verify the default and aliased provider blocks against authenticated account identity, not only their labels. Compare the intended security account with the plan’s destination and inspect whether the alias configuration is passed into any child module that owns this resource. Then correct provider assignment in the root configuration and regenerate the plan. Require the plan to show the audit object in the intended account and keep the workload resources on the production provider. Never put access keys in the resource block to force the target.

After an approved apply, verify the created object through read-only service inspection in both accounts and retain the nonsecret identity result with the plan. Separate credentials and least-privilege permissions help enforce the boundary, but provider aliases are configuration wiring, not a security control. Reviewers should be able to trace resource address to alias, provider settings, identity, and planned destination without guessing from names.
:::predict The audit-log resource is assigned to the default provider, whose verified identity is the production account; the intended destination is the security account. What should be corrected before applying?
Explicitly assign the resource or child module to the reviewed security provider configuration, verify its actual identity, and regenerate a plan showing the audit destination in that account.
:::

```oca-lab
{
  "id": "tf-l-2c-audit-provider-alias",
  "type": "branch",
  "title": "Verify the provider target for an audit resource",
  "prompt": "Trace the resource through its provider configuration and actual identity.",
  "start": "target",
  "nodes": {
    "target": {
      "prompt": "The audit log is intended for the security account, but its plan uses the default provider whose verified identity is production. What is the first correction?",
      "choices": [
        {
          "label": "Rename the default provider alias in the file to `security` and apply the existing plan.",
          "verdict": "avoid",
          "outcome": "Changing a label does not prove the configured identity or update the reviewed plan.",
          "explain": "Verify provider settings and actual identity, then regenerate the plan."
        },
        {
          "label": "Explicitly wire the audit resource or child module to the reviewed security provider configuration and verify its account identity.",
          "verdict": "best",
          "outcome": "The resource target is made explicit and checked against the real account.",
          "explain": "A provider alias is a configuration name, not an account ID or access boundary.",
          "next": "review"
        },
        {
          "label": "Add production credentials directly to the audit resource block.",
          "verdict": "avoid",
          "outcome": "Credentials are exposed in configuration and do not establish the intended target safely.",
          "explain": "Use the approved provider identity mechanism and keep secrets out of source."
        }
      ]
    },
    "review": {
      "prompt": "The alias is wired and its identity check shows the security account. What must the plan demonstrate?",
      "choices": [
        {
          "label": "The audit object targets the security account while workload resources remain on production, with expected actions only.",
          "verdict": "best",
          "outcome": "The plan demonstrates both destination and scope.",
          "explain": "Review resource addresses, provider selection, account identity, and destination attributes."
        },
        {
          "label": "Only that `terraform validate` succeeds.",
          "verdict": "avoid",
          "outcome": "Validation does not prove provider authentication or remote target.",
          "explain": "Use a plan with the intended credentials and context, then verify after apply."
        },
        {
          "label": "That the plan has fewer operations than the previous one.",
          "verdict": "avoid",
          "outcome": "A smaller plan can still target the wrong account.",
          "explain": "Check the destination and provider assignment, not only the action count."
        }
      ]
    }
  }
}
```
:::warning Common pitfalls
- **Treating an alias as proof of account identity.** Verify the principal and account through the approved identity check, then compare it with the ticket.
- **Leaving a sensitive resource on the implicit default.** Add an explicit provider reference when multiple targets exist, and make the default's purpose clear.
- **Expecting a child module to inherit every root alias.** Inspect its provider requirements and pass the configuration through the module call.
- **Putting credentials in HCL.** Use provider-supported external authentication and keep secret values out of source, plans, and review attachments.
- **Reviewing an alias without its inputs.** Check profile, region, endpoint, variables, and workspace for the exact run.
:::

:::exam-lens Exam focus
- Explain the difference between a provider plugin and a provider configuration.
- Identify the default configuration and distinguish it from configurations named with `alias`.
- Choose an explicit provider reference when a resource must use a non-default configuration.
- Recognize that child modules receive configurations through caller mappings and requirements.
- Separate alias naming from authentication identity and cloud authorization.
:::

## Summary

- A provider block configures how Terraform connects to a platform API.
- An alias names an additional configuration; it does not authenticate or authorize it.
- Resources without an explicit provider use the matching default configuration.
- Cross-account resources should expose the intended provider choice during review.
- Root modules map configurations into reusable children that need them.
- Verify identity, region, inputs, and the resulting plan as one change context.
