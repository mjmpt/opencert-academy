---
id: tfadv-l-031
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-4c
lang: en
title: Version reusable modules without losing change control
summary: Select registry or Git module versions deliberately, then review upgrades as interface and infrastructure
  changes.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/modules/configuration
  title: Use modules in your configuration
  checked: '2026-12-13'
  expect:
  - Install a specific version of the module
  - version argument
- url: https://developer.hashicorp.com/terraform/language/block/module
  title: module block reference
  checked: '2026-12-13'
  expect:
  - only available for modules listed in a registry
  - source argument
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
A regional operations team uses a shared network module in six Terraform roots. A pull request proposes a newer module release that adds a route table option and changes a default tag. The team needs reproducible deployments and a safe way to test the upgrade before all six environments adopt it.
:::

## What you need to know

### A module version is part of the configuration contract

A module packages related resources and their inputs and outputs. A caller chooses a source and, where supported, a version. The source identifies the module location. The version constraint describes which registry releases Terraform may select. A useful constraint allows intentional compatible updates while preventing an accidental jump to an incompatible major interface.

The `version` argument is available for modules from a registry. It is not a general version setting for every module source. Local modules are directories in the configuration tree and are updated by changing those files. Git modules use a Git reference in the `source` URL. Terraform's module source documentation describes Git references such as branches, tags, and commit hashes. A branch can move. A tag is more stable operationally but can still be changed by repository administrators. A commit hash identifies a specific revision more precisely.

Provider versions and module versions are separate controls. `required_providers` constrains provider plugins for a configuration. A module version chooses a version of a child configuration. Updating one does not automatically mean the other changed. During an upgrade review, inspect both the module release and its provider requirements, then inspect the resulting dependency selections and plan.

### Constraints balance repeatability and maintenance

A pinned version such as `3.4.2` limits selection to that release. A constraint such as `~> 3.4` allows compatible patch releases within the 3.4 line under Terraform's version constraint rules. A broader range can accept more releases, which means the exact selected module may depend on when initialization resolves it and on the dependency lock and workflow. Teams should make this behavior explicit in their release process.

Terraform records installed modules in a hidden working directory. Running `terraform init` installs modules. When module source or version configuration changes, initialization updates the installed module. `terraform init -upgrade` asks Terraform to upgrade already-installed modules and providers that match configured constraints. It does not mean “select any version regardless of constraints.” Review the configuration and run the plan after initialization. Do not treat successful initialization as evidence that the infrastructure change is safe.

For registry modules, use a range that matches the module author's compatibility promises and the organization's testing cadence. ### A version change can change infrastructure behavior

A module release may add an input, alter a default, change a resource argument, or fix a defect. The plan reflects the configuration and provider behavior currently installed. Compare the module's release notes and interface with the deployed release. Focus on defaults because an omitted input can inherit a new value when the module changes. For example, a new default route advertisement flag could affect a network even though the root module has no diff in its own files.

Treat changes to module inputs and outputs as API changes. Callers may rely on an output name, value type, or meaning. A removed output can break expressions in the root. A renamed internal resource can affect state addresses unless the module author provides a migration path. When an upgrade changes resource addresses, read the release notes and plan carefully. A planned destroy and create may be legitimate, but it can also indicate a missed state move or an incompatible release.

Keep module upgrades small enough to diagnose. Upgrading several unrelated modules in one change request makes it harder to assign a plan difference to one release. In production, test the candidate in a non-production root that uses the same module inputs and provider constraints. A successful test does not guarantee every environment is identical, but it exposes many interface and plan changes before rollout.

### Source choice affects review and distribution

A registry source offers a discoverable module address and version selection. A local source supports a module maintained alongside its caller. A Git source is useful when the team owns the module repository or needs a specific commit before a registry release. The source syntax is not interchangeable: a registry module can use `version`, while a Git source expresses its revision in the source string.

### Module identity and resource addresses are related but different

A module call label forms part of the resource address. For example, a resource in `module.network` has a different address from a root resource with the same type and name. Merely changing the module's source version does not necessarily change its call label or state address. Refactoring module calls, renaming labels, or restructuring resources can change addresses. Use the module author's documented upgrade guidance and Terraform's refactoring mechanisms when addresses move. Do not assume that a version pin alone protects state from an address change.

## How it works in practice

A platform team consumes a registry module and approves one tested release line. The team first checks the module's input contract and release notes, then changes the constraint in a branch. The version below is illustrative and assumes a compatible release exists in that registry namespace.

```hcl
module "network" {
  source  = "example-org/network/aws"
  version = "~> 3.4"

  name               = "payments-prod"
  vpc_cidr           = "10.42.0.0/16"
  enable_flow_logging = true
}
```

The source is a registry address, so `version` is valid. The team checks the installed module selection and refreshes dependencies under review:

```shell
terraform init
terraform plan -out=upgrade.tfplan
terraform show upgrade.tfplan
```

If the branch already has a selected module in its working directory and the team intends to refresh selections within the declared constraints, it can use `terraform init -upgrade` in that controlled change. The reviewer compares the plan with the prior plan, confirms whether any resources will be replaced, and checks outputs used by downstream resources. After approval, the same source and version constraint are merged so the production run uses the reviewed configuration.

For a Git-hosted module, the source can identify a tag or commit instead:

```hcl
module "network" {
  source = "git::https://git.example.net/platform/network.git?ref=v3.4.2"
  name   = "payments-prod"
}
```

This source form does not use a registry `version` argument. The team records how it will update the `ref`, and automation must have repository access. The exact source string and revision should be reviewed as part of the change, just like a provider constraint or container image reference.

| Source kind | Version selection mechanism | Operational review |
|---|---|---|
| Registry module | `version` constraint in the module block | Check release notes, selected version, inputs, outputs, and plan |
| Git module | `ref` query in the source URL | Prefer a controlled tag or commit when repeatability matters |
| Local module | Relative filesystem path | Review the module code changes with the caller |

### Change review record for the six roots

The module upgrade request should carry evidence that separates an interface change from an infrastructure consequence. In the network team's review, the candidate release adds an optional route-table input and changes a tag default. The first explanation for a proposed route replacement is that the new release changed the default. A competing explanation is that the root input or provider selection changed at the same time. The reviewer compares the old and new module source, the module's documented input defaults, provider constraints, and the saved plan. A focused diff showing only the module constraint change narrows the cause. The plan then shows whether the route table is updated in place or replaced, and which outputs feed dependent resources.

The team tests one staging root with production-shaped inputs, records the selected module version, and compares plan actions with the baseline. A clean initialization is not a pass because it only establishes that dependencies can be installed. If the candidate changes a default that production must retain, the root should set that input explicitly after confirming the supported input name and meaning from the module documentation. If an address changes, the reviewer pauses and checks the module's migration guidance before interpreting destroy and create actions as ordinary drift. The approval packet names the six roots, tested versions, expected plan differences, and rollout order. Each root adopts the same reviewed selection in a separate run so a failure remains attributable to one environment. Rollback means restoring the prior source constraint and reviewing a fresh plan, not assuming state can be reversed by changing a version string.

```oca-lab
{
  "id": "terraform-advanced-l-031-case-branch",
  "type": "branch",
  "title": "Review the module upgrade",
  "prompt": "Evidence: a registry module update changes a route default; staging has the only replacement in its plan; the module call label and provider selection are unchanged.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Evidence: a registry module update changes a route default; staging has the only replacement in its plan; the module call label and provider selection are unchanged.",
      "choices": [
        {
          "label": "Compare the documented default and route replacement reason, then test the explicit supported input in staging.",
          "next": "resolve",
          "verdict": "best",
          "outcome": "Default change isolated and tested",
          "explain": "This uses the changed default and plan evidence while containing the test in staging."
        },
        {
          "label": "Approve because initialization succeeded and the call label did not change.",
          "verdict": "avoid",
          "outcome": "Infrastructure effect remains unexplained",
          "explain": "Initialization and a stable call label do not explain or authorize the route replacement."
        }
      ]
    },
    "resolve": {
      "prompt": "Evidence: staging plan confirms the default change is the only replacement; the documented input can preserve the required route behavior. What is the release decision?",
      "choices": [
        {
          "label": "Merge the upgrade to all six roots without individual plans.",
          "verdict": "avoid",
          "outcome": "Environment differences are hidden",
          "explain": "Separate root plans expose differences and keep failures attributable."
        },
        {
          "label": "Set the documented input, review the new staging plan, and approve production only after route effects are understood.",
          "verdict": "best",
          "outcome": "Production remains gated on reviewed behavior",
          "explain": "An explicit supported value can preserve intended behavior, but production still needs its own plan review."
        }
      ]
    }
  },
  "trademark": "Illustrative Terraform administration exercise. Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::predict The candidate registry release changes a route default, and the plan proposes replacing one route table. The root's module call label is unchanged, and no provider constraint changed. Which evidence should decide whether this is an expected default change or an unsafe migration?
Compare the candidate module's documented default and release notes with the prior release, then inspect the planned route arguments and replacement reason. The unchanged call label and provider constraint make an address refactor or provider upgrade less likely, but do not prove the replacement is safe. If the new default accounts for the changed argument, set the intended value explicitly only when the module documents that input, test a new plan in staging, and keep production blocked until its route effects are reviewed.
:::

:::warning Common pitfalls
- Adding `version` to a Git or local module source is invalid. Use the source mechanism that belongs to that source type.
- Using a mutable branch for a production Git source makes it harder to reproduce the exact module code later. Pin a reviewed tag or commit when repeatability is required.
- Running `terraform init -upgrade` and applying immediately skips review of changed defaults and resource actions. Inspect the plan first.
- Treating module and provider constraints as the same setting hides which dependency changed. Review each independently.
- Assuming a compatible version range guarantees harmless behavior overlooks changed defaults and implementation defects. Read release notes and compare plans.
- Reverting a version without a plan can introduce another configuration change. Reinitialize and inspect the rollback plan before applying.
:::

:::exam-lens Exam focus
- Select the valid version mechanism for registry, Git, and local module sources.
- Explain how a version constraint limits registry module selection.
- Distinguish module upgrades from provider upgrades.
- Review a changed plan and identify when an upgrade needs migration guidance.
:::

## Summary

- Registry modules support a `version` constraint in the module block.
- Git module revisions are expressed through the source URL, and local modules use filesystem paths.
- `terraform init` installs modules, while `-upgrade` refreshes selections within configured constraints.
- Module upgrades can change defaults, interfaces, provider requirements, and planned resource actions.
- A tested version and reviewed plan form part of a repeatable production change.
