---
id: tfadv-l-034
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-5b
lang: en
title: Provider sources, constraints, aliases, and upgrades
summary: Declare provider identity and compatibility, configure multiple instances
  with aliases, and make upgrades deliberate and reviewable.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/providers/requirements
  title: Provider Requirements
  checked: '2026-12-13'
  expect:
  - source address
  - version constraints
- url: https://developer.hashicorp.com/terraform/language/providers/configuration
  title: Provider Configuration
  checked: '2026-12-13'
  expect:
  - alias
  - unique identifier for a specific provider configuration
- url: https://developer.hashicorp.com/terraform/cli/commands/init
  title: terraform init command
  checked: '2026-12-13'
  expect:
  - -upgrade
  - dependency lock file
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
A software company is consolidating infrastructure for a primary region and a disaster recovery region. The root module currently has one cloud provider configuration, and a new resource must be created in the recovery region without changing existing resources. The team also wants a provider update to include only in a separate reviewed change, so region selection and dependency selection must be explicit.
:::

## What you need to know

### A requirement establishes provider identity and compatibility

Terraform configuration uses a `required_providers` block to associate a local provider name with a source address and version constraint. A source address identifies which provider package Terraform should install. For the public registry, a source commonly has a hostname, namespace, and provider type, such as `registry.terraform.io/hashicorp/aws`. The shorter form `hashicorp/aws` implies the public registry hostname. Provider source is a supply-chain decision. Review the namespace, publisher, and intended package rather than relying on a familiar local name.

The local name is the configuration label. A requirement can bind `aws` to `hashicorp/aws` or bind an organization-specific label to another source. A resource such as `aws_s3_bucket` normally uses the `aws` configuration. An explicit `provider` meta-argument selects another configuration when needed.

The version constraint describes acceptable provider versions. It does not necessarily mean “install the newest release every run.” Terraform selects a version satisfying the constraints and records the selected package in the dependency lock file. A bounded constraint can allow the team to accept compatible updates while retaining deliberate upgrade control. For example, `~> 5.0` permits versions at least 5.0 while constraining the upper boundary to the next major version according to Terraform's pessimistic constraint rules. Exact upper bounds and minimums should be chosen based on compatibility policy and provider behavior, not copied blindly.

Terraform combines requirements across root and child modules and selects a version satisfying all constraints. The child declares the implementation it needs; the root configures instances and chooses the account or region.

### Provider configurations and aliases

A `provider` block configures a provider instance with settings such as a region or endpoint. Supply credentials through the documented authentication mechanism and approved runtime identity.

An alias names an additional configuration for the same provider source. A default provider configuration has no alias. An aliased configuration uses `alias = "secondary"` and is referenced with a qualified local name such as `aws.secondary`. Resources can select that instance through their `provider` meta-argument. This is how one root module can deliberately manage resources in two regions or accounts using separate provider configurations.

Aliases do not install a second copy of the provider package and do not create an independent state. Terraform uses one provider implementation version selected for that source, while multiple configurations provide different settings to it. Each resource is associated with one provider configuration for its operations. A resource should not be switched to another region just by changing a name casually. Review the plan carefully, because changing provider configuration can alter which remote object Terraform addresses or how it refreshes and manages it.

When a child needs an alias, the child declares its expected local name and the caller passes the configuration in the module block's `providers` map. This connects names inside the child to configurations in the parent.

### Upgrade behavior and the lock file

The lock file `.terraform.lock.hcl` records provider selections and checksums for the working directory. Keep it under version control for root configurations. On ordinary `terraform init`, Terraform reuses the recorded selection when it still satisfies the constraints. If requirements change or the team deliberately refreshes dependencies, `terraform init -upgrade` permits selection of newer versions that satisfy the configured constraints. It updates lock selections, so the resulting diff must be reviewed.

For an upgrade, identify the source and constraint, check release notes, initialize with the upgrade flag, inspect the lock file, validate, and review a plan. Provider releases can change defaults or resource behavior. Successful initialization does not prove production changes are safe.

The lock file is not a substitute for constraints. If the constraint is too broad, a future deliberate upgrade can select a version that has not been evaluated. If the constraint is too narrow, it can block a security fix or a required feature. The constraint communicates policy; the lock file makes one selection reproducible. Teams should understand both when a plan behaves differently on a new branch or a new runner.

## How it works in practice

The company needs the default AWS configuration for its primary region and an alias for recovery. The source is declared once, and one selected provider version is used for both configurations.

```hcl
terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

variable "primary_region" {
  type = string
}

variable "recovery_region" {
  type = string
}

provider "aws" {
  region = var.primary_region
}

provider "aws" {
  alias  = "recovery"
  region = var.recovery_region
}

resource "aws_s3_bucket" "primary_audit" {
  bucket = "company-audit-primary"
}

resource "aws_s3_bucket" "recovery_audit" {
  provider = aws.recovery
  bucket   = "company-audit-recovery"
}
```

The unaliased provider is the default. The recovery bucket selects the alias. Bucket names are illustrative. Supply authentication through the documented environment or workload identity.

The operator initializes the configuration and confirms the lock file is present in the change. To see the required provider relationships across modules, `terraform providers` reports provider requirements. If an upgrade is part of the change, the operator first checks that the constraint admits the intended version. The operator then runs `terraform init -upgrade`, reviews the changed provider selection and checksums, validates, and creates a plan. The plan must show that the primary resource still targets the primary provider configuration and only the intended recovery resource uses the alias.

For a child module, the root can pass the alias explicitly:

```hcl
module "recovery_network" {
  source = "./modules/network"

  providers = {
    aws = aws.recovery
  }

  region = var.recovery_region
}
```

The child declares its AWS requirement and uses its local `aws` configuration. The caller decides which parent configuration satisfies that name. If the child needs both instances, document and pass both mappings.

| Configuration element | Declares or selects | Example | Review question |
|---|---|---|---|
| `required_providers` source | Provider package identity | `hashicorp/aws` | Is this the intended publisher and source? |
| Version constraint | Acceptable provider versions | `~> 5.0` | Does the range match the team's compatibility policy? |
| Lock file | Selected version and checksums | `.terraform.lock.hcl` | Is the selection committed and understood? |
| Default provider block | Default runtime settings | `provider "aws"` | Which account and region does this execution use? |
| Aliased provider block | Additional provider instance | `alias = "recovery"` | Which resources explicitly use this instance? |
| Module `providers` map | Parent to child configuration wiring | `aws = aws.recovery` | Does the mapping match the child's requirements? |

### Keep configuration changes and upgrades reviewable

The team separates the region change from the provider upgrade. One pull request adds the alias and reviews its plan. Another intentionally upgrades the provider and reviews the lock file diff and plan. This makes unexpected behavior easier to attribute.

If the changes must be combined, identify whether plan differences come from new provider code, a changed configuration, or both. Keep the lock file diff and upgrade reason in the review. Do not copy a lock file from another root module.

### Review a provider change with two aliases

A production root uses one provider configuration for the primary region and an alias for a secondary region. A proposed provider upgrade coincides with a resource moving between those regions. The reviewer sees a diff and must distinguish a provider behavior change from an alias wiring mistake. They inspect each resource's `provider` association, the root provider blocks, and any provider configurations passed into child modules. They also compare the lock file and the exact version constraint change. If only resources using the secondary alias show unexpected changes, alias selection is stronger evidence than a global provider defect. If both aliases show the same schema-driven change, the upgrade becomes a more plausible cause.

The change is split so the provider selection can be tested without also moving resources. The team initializes the branch, inspects the selected provider version, and runs a plan for each affected root. A module that declares its own provider requirements still depends on the caller to pass the intended configuration where required; the module call is reviewed alongside the child module's provider references. The acceptance record identifies the intended account and region for each alias and checks plan addresses against that map. The reviewer does not infer a provider's source from its local name alone. Source address, version constraint, and lock selection together identify the dependency. If the plan implies an object will be replaced, the team checks the provider's documented argument behavior and the remote object's intended location before approving that action.

:::predict Only resources assigned to the secondary provider alias show a wrong-region plan after a refactor. The provider version and lock selection are unchanged. What should the reviewer inspect first?
Inspect the secondary alias configuration and the provider mapping passed at the affected module call. The region-specific symptom and unchanged version selection point to wiring or alias configuration more strongly than an upgrade regression. Confirm the intended account and region for each resource, correct the mapping, and run a fresh plan. Do not accept replacement until the plan aligns with the approved region map.
:::

:::warning Common pitfalls
- **Confusing local names with source addresses.** A local name is a configuration label. The source address identifies the provider package.
- **Assuming the constraint automatically upgrades on every init.** A lock file preserves a selected version until requirements change or an intentional upgrade occurs.
- **Using `-upgrade` as routine CI behavior.** It can change provider selections. Use it in a reviewed dependency update.
- **Thinking an alias is a separate provider binary.** Aliases create additional configurations for one selected provider source.
- **Forgetting to map an alias into a child module.** Pass the intended configuration explicitly through the module `providers` map.
- **Changing a resource provider without inspecting the plan.** A different account or region can change the remote object that Terraform observes and manages.
:::

:::exam-lens Exam focus
- Read a provider source address and distinguish it from a local provider name.
- Explain how constraints and the lock file work together during initialization.
- Select a provider alias for resources in a second region or account.
- Identify when a child module needs explicit provider mappings.
- Recognize `terraform init -upgrade` as an intentional dependency refresh that changes lock selections.
:::

## Summary

- Requirements declare provider source identity and acceptable versions.
- Provider configuration blocks supply runtime settings, and aliases name additional instances.
- Resources select an alias through the provider meta-argument; child modules receive configurations through mappings.
- Terraform selects provider versions that satisfy all module constraints and records selections and checksums in the lock file.
- `terraform init -upgrade` can update selections, so inspect its lock file diff and resulting plan.
- Separate source, version, and target configuration decisions clearly during review.
