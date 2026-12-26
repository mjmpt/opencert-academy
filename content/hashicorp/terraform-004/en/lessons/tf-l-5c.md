---
id: tf-l-5c
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-5c
lang: en
title: Calling modules to compose infrastructure
summary: Compose reusable child modules with stable keys so each environment receives
  its matching network and application configuration.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/modules/configuration
  title: Use modules in your configuration
  checked: '2026-12-12'
  expect:
  - public or a private terraform registry
  - git repositories
- url: https://developer.hashicorp.com/terraform/language/modules
  title: Modules overview
  checked: '2026-12-12'
  expect:
  - root module
  - child modules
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
A regional platform team has repeated the same private network and application stack in development, staging, and production. Small hand-edited differences have accumulated, and reviewers cannot tell which values are intentional. The team wants reusable child modules, stable environment keys, and a root module that composes each network with its matching application while keeping separate plans understandable.
:::

## What you need to know

### A module block creates a reusable child configuration

Terraform configuration in a directory is a module. The top-level directory where a command runs is the root module. A `module` block calls another module and gives that call a local label. The label becomes part of addresses for resources created through that module, such as `module.network.aws_subnet.private["app"]`.

A module block requires a `source`. It can also set arguments that correspond to the child's input variables, `count` or `for_each` for repeated instances, provider mappings, and dependency metadata. Keep calls readable: group related arguments, use meaningful labels, and avoid passing values the child does not need.

### Root modules compose child modules

A root module can call multiple child modules and pass outputs from one into another. This creates a graph of dependencies based on references. For example, a network module can export subnet IDs that an application module consumes. Terraform can then order operations based on the referenced values. Modules do not need to be deeply nested to be reusable; a few focused modules are easier to inspect than a large hierarchy with unclear ownership.

Module composition is not a separate execution engine. The normal workflow still applies: initialize to install modules, validate configuration, plan to review proposed actions, and apply only after approval. The plan shows resource addresses with module labels, which helps identify which abstraction owns a change.

### Use inputs and outputs as the module interface

A child module's inputs define what callers can configure. Its outputs define which results callers can use. The root should not depend on internal resource names. This allows module implementation changes while retaining a stable interface. Add an output only when it serves a real consumer, and document non-obvious inputs with types and descriptions.

When a module is called with `for_each`, each instance has a key, and its outputs are addressed by that key. When using `count`, instances use numeric indices. Choose `for_each` when stable, meaningful keys identify environments or components. Choose `count` when the instances are interchangeable and count is the actual input. Changing keys or instance counts can change resource addresses and therefore requires careful plan review.

### Installation and updates are explicit

Terraform downloads remote module sources during `terraform init`. A local source points to code already present in the working tree. Changing a module source requires reinitialization. For a registry module, `version` constrains the selected release. `terraform init -upgrade` refreshes installed modules to the latest versions permitted by constraints and updates provider selections when appropriate. Treat that command as dependency maintenance, then review the plan.

A module's source and version are part of the infrastructure supply chain. Use trusted sources, choose constraints that match your release policy, and review updates. A syntactically valid module call can still use an unsuitable module or expose a surprising default. Check the module interface and provider requirements before adopting it.

### Module boundaries improve ownership when kept narrow

A network module should own network resources and expose identifiers or network facts that other modules need. An application module should own application resources. Passing a whole configuration object can be reasonable when it is a cohesive typed interface, but a catch-all object can obscure which settings actually matter. The goal is to make the calling configuration readable enough that an operator can trace an environment decision to the resource it affects.

Avoid using a module simply to hide a short resource block. A module adds an interface and another scope to maintain. Reuse, ownership, and independent testing are good reasons to make one. If a module is copied once and has no separate lifecycle or conceptual boundary, a local resource block may be clearer.

## How it works in practice

The platform team composes a network and service module for each named environment. `for_each` keeps environment keys visible in addresses, and the application receives the network module's output. The sample assumes both local modules declare the shown inputs and outputs.

```hcl
variable "environments" {
  type = map(object({
    region = string
    cidr   = string
  }))
}

module "network" {
  source   = "./modules/network"
  for_each = var.environments

  region = each.value.region
  cidr   = each.value.cidr
}

module "service" {
  source   = "./modules/service"
  for_each = var.environments

  region    = each.value.region
  subnet_id = module.network[each.key].private_subnet_id
}
```

For a key named `production`, Terraform addresses the child instances as `module.network["production"]` and `module.service["production"]`. The service receives the matching network output because both modules iterate over the same map keys. A missing or renamed key changes the instance set. Review such a plan for destroys and creates before approval; changing an instance key can change addresses even if the underlying intent appears similar.

The authoring sequence is straightforward. Define module interfaces first, call them from the root, run `terraform init`, and then `terraform validate`. Run a plan with representative environment values and examine each module-prefixed action. Check that only intended instances change. If a new source or version is selected, record it in the change review and test its inputs and outputs before applying.

| Design choice | Use when | Review question |
|---|---|---|
| One module call | One reusable component | Are inputs and outputs explicit? |
| `for_each` | Instances have stable names or keys | Do keys remain stable across runs? |
| `count` | Instances are interchangeable | Can an index shift affect addresses? |
| Local source | Developing modules in one repository | Does CI check out the same layout? |
| Registry source | Consuming a published release | Is the namespace and version trusted? |

### Diagnostic follow-up

The plan proposes destroying `module.service["staging"]` and creating a new service instance after the network map gained a `preprod` key. Compare the keys and values of both module `for_each` maps. The service instance set should reflect the intended environments, and each service should consume the network output with the matching key. A missing or renamed key can change addresses or leave a module instance without a corresponding network. Correct the input map or module composition, then inspect every module-prefixed action. Do not apply a plan that accidentally pairs staging with production subnet IDs.

:::predict A module plan replaces the staging service after environment keys changed, and the service consumes network outputs by key. What should be compared before approval?
Compare both module `for_each` key sets, the network output lookup for each key, and all changed module addresses. Ensure each service maps to its matching network. Review any key migration and reject cross-environment pairings before apply.
:::

```oca-lab
{
  "id": "tf-l-5c-keep-paired-module-insta",
  "type": "branch",
  "title": "Keep paired module instances aligned",
  "prompt": "Review keyed module addresses and outputs before approving environment changes.",
  "trademark": "Illustrative Terraform administration exercise based on Terraform documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Network and service modules both use for_each, but the service plan replaces staging after keys changed. What should be compared?",
      "choices": [
        {
          "label": "Replace for_each with count so both modules use the same numeric positions.",
          "verdict": "avoid",
          "outcome": "Index identity can shift and obscure environment matching.",
          "explain": "Stable environment keys make intended pairing visible."
        },
        {
          "label": "Compare key sets, module addresses, and each service lookup of module.network[each.key].private_subnet_id.",
          "verdict": "best",
          "outcome": "The check follows identity and matching output across both modules.",
          "explain": "A renamed or missing key can create a different instance address.",
          "next": "second"
        },
        {
          "label": "Pass the first network output to every service instance.",
          "verdict": "avoid",
          "outcome": "The change can connect environments to the wrong network.",
          "explain": "Use the matching key for each environment."
        }
      ]
    },
    "second": {
      "prompt": "The `preprod` network key is new and no service environment is approved for it yet. What should be changed before the plan is applied?",
      "choices": [
        {
          "label": "Apply the network-only change and let Terraform infer service intent.",
          "verdict": "avoid",
          "outcome": "Terraform cannot infer business approval from a map key.",
          "explain": "Make the intended service instance set explicit."
        },
        {
          "label": "Ignore the destroy because the input values appear similar.",
          "verdict": "avoid",
          "outcome": "Address changes can affect managed objects even when values look similar.",
          "explain": "Review state identity and migration needs."
        },
        {
          "label": "Align the service and network key sets with the approved environments, then review the resulting module-prefixed plan for creates, destroys, and correct output pairings.",
          "verdict": "best",
          "outcome": "The plan matches only approved environments and makes each dependency visible.",
          "explain": "Do not apply until staging and production keep their intended network IDs."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Forgetting to initialize after adding a remote module.** Run `terraform init` so Terraform downloads the source.
- **Assuming module calls apply independently.** They are part of the same Terraform graph and plan unless separated into configurations.
- **Passing internal resource names across modules.** Export a value through an output and consume it through the module address.
- **Using unstable `for_each` keys.** Key changes can alter resource addresses. Choose keys that represent durable identities.
- **Running `-upgrade` without reviewing changes.** New module code can change planned actions. Inspect the plan before applying.
- **Creating a module for every small block.** A module adds interface and maintenance work. Use it where reuse or ownership justifies the boundary.
:::

:::exam-lens Exam focus
- Read a module block and identify its source, label, and inputs.
- Explain how output references connect child modules in the dependency graph.
- Distinguish repeated module instances created with `count` and `for_each`.
- Describe initialization and plan review after changing a module source.
:::

## Summary

- A module block calls reusable Terraform configuration through a source.
- The root module composes child modules using explicit inputs and outputs.
- Module labels appear in resource addresses and make ownership visible.
- `for_each` supports keyed instances; key changes can affect addresses.
- Initialize after source changes and inspect the plan before applying.
- A module is most useful when it establishes reuse or a clear ownership boundary.
