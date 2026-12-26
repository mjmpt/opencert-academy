---
id: tf-l-5d
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-5d
lang: en
title: Pin and upgrade reusable module versions
summary: Select module releases deliberately so repeated deployments use a reviewed
  interface and predictable implementation.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/modules/sources
  title: Module Sources
  checked: '2026-12-12'
  expect:
  - Add a module block to your configuration and configure the source, version, and
    required inputs.
- url: https://developer.hashicorp.com/terraform/language/modules/syntax
  title: Module Block Reference
  checked: '2026-12-12'
  expect:
  - version expression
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
A platform team publishes a network module used by development, staging, and production. A new release adds optional endpoints and changes a default route. Development should evaluate it this week, while production must keep reproducing its last reviewed network. The team needs version constraints that express allowed updates without confusing module releases with provider locks or Terraform CLI compatibility.
:::

## What you need to know

A child module is a reusable collection of Terraform configuration. A module call names its source and supplies input values. Registry modules can publish versions, and a module block can set a version constraint for a registry source. The constraint is part of the caller's configuration: it says which releases are acceptable when Terraform selects a module. It does not publish a version, alter the upstream module, or guarantee that every environment has already upgraded.

Use a constraint that communicates the upgrade policy. An exact constraint such as `version = "1.4.2"` keeps the selected release fixed. A bounded constraint such as `version = "~> 1.4.0"` permits compatible patch releases within the selected minor line under Terraform's version constraint semantics. A broader constraint such as `">= 1.4.0, < 2.0.0"` expresses a deliberate allowed range. Avoid a bare open-ended lower bound when a future major release may change input or output contracts. The exact policy depends on the module's release discipline and the caller's risk tolerance.

The `version` argument applies to registry modules. A Git source instead selects a repository and reference through its source address, such as a tag or commit reference. A local path points at a directory in the same configuration tree. Do not expect a registry-style `version` argument to version a local path. For Git, a named tag is readable during review; a commit hash gives a more immutable reference, but teams must still manage upgrades intentionally.

Terraform records installed modules in `.terraform/modules` after initialization and tracks module selection in the dependency lock file where applicable. Provider selections and checksums are the primary purpose of `.terraform.lock.hcl`; it is not a general lockfile for registry module versions. Commit the dependency lock file for provider reproducibility, and use explicit module constraints plus reviewed source references for modules. The distinction matters in a code review: seeing a provider version pinned does not establish which module source revision was installed.

A module release has an interface and implementation. Inputs and outputs are its caller-facing contract. A patch release may fix internals, but never assume semantic versioning alone proves that a release is safe for every caller. Read release notes, inspect the source diff when available, and run plans in representative environments. A module can expose a new required input or alter a resource argument even if the caller's constraint permits the release. A successful `terraform init` proves source retrieval and selection, not that the resulting infrastructure change is acceptable.

Selection also depends on the source address. Two module blocks that point to different registry namespaces or submodules are different packages even if the visible names are similar. A private registry hostname is part of the source identity. Keep source and version together in review so a change cannot silently redirect callers to a different publisher. For Git sources, ref syntax belongs in the source URL, and an unavailable ref fails retrieval during initialization.

The safe upgrade loop separates selection from deployment. First change the allowed version or reference in a branch. Run `terraform init -upgrade` when intentionally asking Terraform to consider newer compatible selections, then inspect the resulting initialization and plan. Review the module's changelog and input/output changes, run validation, and use a representative plan to identify resource replacements or deletions. Promote the reviewed commit through environments. A production run should use the same reviewed configuration and lock decisions as the tested run, not a fresh unreviewed upgrade command.

## How it works in practice

The team creates a root module for each environment and calls one shared registry module. Development gets a branch that tests 1.5.x; production remains constrained to the reviewed 1.4 line until the change request is approved.

```hcl
module "network" {
  source  = "example-org/network/aws"
  version = "~> 1.4.0"

  name       = "prod-core"
  cidr_block = "10.40.0.0/16"
}
```

The maintainers review the release notes and compare the module interface. They test the candidate in development by updating its constraint, running `terraform init -upgrade`, and inspecting the plan. The flag asks Terraform to consider newer selections that satisfy constraints; it is not a deployment command. The reviewer checks whether subnet or route resources will be replaced, then applies only after approval. Staging and production receive the accepted change through the normal promotion process.

For a Git source, a pinned ref is expressed in the source address rather than as a registry `version`:

```hcl
module "policy" {
  source = "git::https://example.invalid/platform/policy.git?ref=v2.3.1"
}
```

That example illustrates source syntax only. A real team uses its verified repository URL. A local module such as `source = "../modules/network"` is useful while developing together in one repository, but it does not offer a registry release selector. After changing a local module, the caller should still plan and review its effects.

## Comparison

| Selection method | Where it is expressed | Appropriate control | Review question |
|---|---|---|---|
| Registry module constraint | `version` in the module block | Allow a deliberate range of published releases | Which releases may Terraform select? |
| Git module reference | `ref` query in the source address | Select a tag or commit from a repository | Is this the intended repository and revision? |
| Local module path | `source` path | Develop a nearby module with the caller | Will the path exist in every runner's checkout? |
| Provider lock entry | `.terraform.lock.hcl` | Reproduce provider selections and checksums | Are provider versions and hashes reviewed? |

These controls solve different problems. A module version constraint is not a provider lock entry. A local path has no independent registry version, and a Git ref belongs to source selection. A team may use all three patterns in one configuration, but should explain the policy for each.

### Diagnostic follow-up

Development's module source is pinned to a Git tag, while production has a registry `~> 1.4.0` constraint and an older provider lock file. A reviewer must keep these controls distinct. Verify the Git ref and repository, the production registry releases allowed by its constraint, and the provider versions and checksums in the lock file. Run initialization with upgrade only in the intended environment, then inspect the selected module code and plan. Do not treat `init -upgrade` as deployment or assume a provider lock pins a registry module. Promote the reviewed module change explicitly after its resource actions are understood.

:::predict Development pins a Git tag, production allows a registry range, and the provider lock file is unchanged. Which selections should be checked before promotion?
Verify the Git ref and repository, registry constraint and selected module release, and provider lock entries separately. Initialize only the intended environment and inspect its plan. Module selection, provider locking, and applying infrastructure are distinct steps.
:::

:::warning Common pitfalls
- Treating `.terraform.lock.hcl` as if it pinned every module release. Review module source and constraint separately.
- Using `version` with a local path or Git source. Put the intended selection in the source form supported by that source.
- Setting only `>= 1.0.0`, then assuming the latest release is safe. Bound a range when major changes require review.
- Running `init -upgrade` in production as a routine deployment step. Upgrade in a branch, inspect selections, and promote the reviewed result.
- Assuming initialization is an infrastructure test. It retrieves modules and providers; validation and plan review assess configuration and changes.
- Approving a module bump based only on a version number. Read release notes and inspect planned replacements, deletions, and changed defaults.
:::

:::exam-lens Exam focus
- Identify which module source forms support a registry version constraint.
- Distinguish module release selection from provider dependency locking.
- Choose a narrow or broad constraint based on the intended upgrade policy.
- Explain what `terraform init -upgrade` changes and what it does not do.
- Review a candidate module upgrade through its interface, release notes, and plan.
:::

## Summary

- Registry constraints state acceptable module releases.
- Git refs and local paths use source selection rather than registry `version` constraints.
- The provider lock file does not replace module version policy.
- Test and review upgrades before promoting them.
- Initialization retrieves dependencies; it does not apply infrastructure.
