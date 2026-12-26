---
id: tfadv-l-024
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-3a
lang: en
title: Control module versions across configuration releases
summary: Constrain registry modules, understand source-specific version behavior,
  and deliberately update downloaded modules.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/expressions/version-constraints
  title: Version constraints
  checked: '2026-12-13'
  expect:
  - Terraform consults version constraints to determine whether it has acceptable
    versions
  - Require specific versions to ensure that updates only happen when convenient to
    you
- url: https://developer.hashicorp.com/terraform/language/files/dependency-lock
  title: Dependency lock file
  checked: '2026-12-13'
  expect:
  - At present, the dependency lock file tracks only provider dependencies
  - Terraform will always select the newest available module version
- url: https://developer.hashicorp.com/terraform/language/modules/configuration
  title: Use modules in your configuration
  checked: '2026-12-13'
  expect:
  - you must rerun terraform init
  - include the -upgrade flag to upgrade the module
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
A finance operations group deploys a shared network module from a public registry. A release changed the module's defaults, and the next clean runner downloaded that release even though nobody intended to change the network design. The team needs an explicit module version policy and a safe process for changing the selected release.
:::

## What you need to know

### Module source and version work together

A module block names a source and can specify a version constraint for a registry module. The source identifies where Terraform obtains the module. For a public registry module, the source typically includes its namespace, module name, and provider. A private registry source also includes its hostname. The version argument narrows the registry releases Terraform may use.

A registry module version is not a Terraform CLI version and is not a provider version. Module releases package reusable Terraform configuration. Provider releases supply plugins that interact with external systems. The CLI interprets configuration and coordinates providers and modules. A production root module can depend on all three categories, each with a separate compatibility policy.

A version constraint can be exact or a range. An exact module version is useful when the team wants a change to occur only through a planned edit. A range can support regular compatible releases when the module publisher follows a disciplined semantic versioning process. Constraints are evaluated against the releases available from the source. If no version satisfies the rule, initialization cannot obtain an acceptable module and later operations cannot proceed.

For remote registry modules, Terraform downloads the newest version that satisfies the configured range when it needs to install or upgrade the module. The provider dependency lock file does not record module selections. That is a key difference from provider version handling. A committed `.terraform.lock.hcl` does not by itself guarantee that every future initialization will retrieve an identical remote module release when the range allows newer releases.

### Source type changes version behavior

The module `version` argument is for registry modules. A local module source points to a directory in the same repository or filesystem. Terraform uses the files at that path. The registry version mechanism does not select a release of those local files, and Terraform ignores `version` for a local source. Source type must therefore be part of any dependency review.

Git and other remote sources use source syntax that identifies a repository or location. Do not assume the registry `version` argument controls those sources. The team should follow the source's supported reference mechanism and make that reference deliberate. For example, a Git source can identify a ref in its source address. Review the actual Terraform module source documentation before adopting a repository-specific pattern.

Module source changes have operational consequences. Terraform init retrieves module content and updates its local module cache. A change to a source or registry version requires initialization again. Existing installed modules may remain in place until an upgrade operation requests the latest version allowed by the constraint. Therefore, a code review should identify whether a diff changes source identity, a version range, or only input values.

### Design a module release policy

Choose module constraints based on who owns compatibility decisions. For a production root module that consumes a third-party module, an exact tested release or a controlled range can prevent unreviewed behavior changes. For an internally maintained module used by many root configurations, a range can be appropriate if releases are tested and breaking changes are handled consistently. The constraint should match the publisher's actual release practice rather than an assumption that all version numbers carry the same guarantees.

A broad range can improve flexibility, but it transfers more selection behavior to initialization and the module release process. A narrow or exact version improves reproducibility but requires a deliberate update when the team wants fixes or features. Neither policy removes the need to inspect module changes. Read release notes, compare source code when available, test the consuming configuration, and review the plan in the target environment.

Registry modules can have provider requirements of their own. Those provider constraints participate in the overall provider selection together with root requirements, and the provider lock file records the selected provider. A module version update can therefore introduce a new provider dependency or tighten a provider minimum. Review both module content and any resulting provider lock file changes after initialization.

## How it works in practice

A network team wants to keep its shared VPC module at a tested release while it reviews the next release in a staging branch. The root module uses a registry source and an exact version for the production baseline:

```hcl
module "network" {
  source  = "acme/network/aws"
  version = "3.2.1"

  name       = "ledger-prod"
  cidr_block = "10.80.0.0/16"
}
```

The team runs `terraform init` from the root module. On a clean directory, Terraform downloads the specified module. The owner records the source and version in the change review and checks the module's inputs and outputs against the team's design. Provider installation may also create or update `.terraform.lock.hcl`; that file records providers, not the selected module version.

When release 3.3.0 is proposed, the maintainer checks its documented changes and tests a staging configuration. The root module changes its version to 3.3.0 in a separate commit. The team runs `terraform init` again to install the changed module, reviews the module files and provider lock changes, then generates and reviews a plan. The plan is evaluated in the right backend and workspace. Module source selection alone is not evidence that the remote infrastructure change is safe.

A team might instead use a bounded range if its release process warrants it:

```hcl
module "network" {
  source  = "acme/network/aws"
  version = "~> 3.2.0"

  name       = "ledger-prod"
  cidr_block = "10.80.0.0/16"
}
```

This accepts patch releases in the 3.2 line, subject to versions available and Terraform's constraint rules. Because module selections are not retained in the provider lock file, the team should decide when initialization is allowed to refresh modules and how the resulting code and plan are reviewed. If the intent is to upgrade already-installed modules to the newest allowed version, use `terraform init -upgrade` as a planned dependency operation, then inspect the resulting behavior.

For a local module, the source can instead be a relative directory such as `../modules/network`. The consuming configuration gets the current files from that directory. A `version` argument does not pin that local directory to a published release. Review its source changes through the same repository commit and ensure CI checks the complete configuration.

| Module source | How source is identified | How version is selected | Review concern |
|---|---|---|---|
| Public registry | Namespace, module, and provider in `source` | `version` constraint in the module block | Registry release and compatible input/output changes |
| Private registry | Hostname, namespace, module, and provider | Registry `version` constraint | Access, hostname, publisher, and release policy |
| Local directory | Relative or absolute filesystem path | Current directory contents; registry version selection does not apply | Repository diff and path correctness |
| Git repository | Repository address and source reference | Use the source's documented reference syntax | Ref identity, access, and immutable review evidence |

:::predict The registry module constraint allows releases 3.2 and later. A clean runner downloads 3.8, while a developer with an existing initialized directory continues to use 3.4. The Terraform provider lock file is unchanged. Which mechanism accounts for the different module versions?
The module version constraint and initialization history account for the difference. Terraform selects an acceptable module version during initialization, and the dependency lock file currently tracks provider dependencies rather than pinning registry module selections. The existing directory can retain its previously downloaded module until initialization updates it, while a clean directory selects the newest version that meets the constraint. Narrow the module constraint to the intended release when deterministic module selection is required, then run initialization and review the resulting configuration behavior. Do not treat an unchanged provider lock file as proof that the module code is unchanged. The evidence points to module selection, not provider drift, because the differing component is the registry module and its source declaration.
:::

```oca-lab
{
  "id": "terraform-advanced-024-branch",
  "type": "branch",
  "title": "Review module selection evidence",
  "prompt": "A clean runner selects registry module 3.8 under a constraint permitting 3.2 and later. The existing initialized directory has 3.4, and the provider lock file has not changed. What should the team do for a reproducible release?",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "A clean runner selects registry module 3.8 under a constraint permitting 3.2 and later. The existing initialized directory has 3.4, and the provider lock file has not changed. What should the team do for a reproducible release?",
      "choices": [
        {
          "label": "Constrain the registry module to the intended release and initialize the working directory deliberately.",
          "verdict": "best",
          "outcome": "Evidence-based response selected",
          "explain": "The lock file tracks provider selections, and the broad module range permits a newer acceptable module.",
          "next": "followup"
        },
        {
          "label": "Delete the provider lock file and assume it pins the module release.",
          "verdict": "avoid",
          "outcome": "The operational risk remains",
          "explain": "The provider lock file does not pin the registry module selection."
        }
      ]
    },
    "followup": {
      "prompt": "The approved module release is 3.4. What evidence should the reviewer check after updating the constraint?",
      "choices": [
        {
          "label": "Accept the plan because the provider lock file is unchanged.",
          "verdict": "avoid",
          "outcome": "The operational risk remains",
          "explain": "Provider lock state is not evidence of the selected module version."
        },
        {
          "label": "Review the module source and version constraint, then confirm the initialized module code and resulting plan match the release decision.",
          "verdict": "best",
          "outcome": "The review must verify module selection separately from provider selection.",
          "explain": "An unchanged provider lock file does not establish which registry module version was selected."
        }
      ]
    }
  },
  "trademark": "Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- **Assuming the provider lock file pins modules.** It records provider selections; declare and review registry module versions separately.
- **Using a registry version as though it selected local files.** Local sources resolve to directory contents, so review the repository changes.
- **Changing a module source without reinitializing.** Run `terraform init` again after source or registry version changes.
- **Allowing a broad range without an upgrade process.** Define how new releases are tested, reviewed, and introduced.
- **Using `-upgrade` as a routine deployment flag.** Treat it as a dependency refresh and review module and provider changes.
- **Reviewing only the module version string.** Check new requirements, interfaces, provider constraints, and the resulting plan.
:::

:::exam-lens Exam focus
- Distinguish module versions from Terraform CLI and provider versions.
- Identify when a registry module uses a `version` constraint and when source type changes that behavior.
- Explain why `.terraform.lock.hcl` does not pin remote module selections.
- Decide whether an exact version or a range suits the stated release process.
- Recognize when to reinitialize and when `-upgrade` refreshes installed module content.
:::

## Summary

- A module source identifies where the reusable configuration comes from.
- Registry module `version` constraints control acceptable registry releases.
- Local module sources use directory contents and do not use registry version selection.
- The dependency lock file tracks providers, not remote module selections.
- Source and version changes require initialization, followed by review and planning.
- Use dependency upgrades as deliberate, tested changes.
