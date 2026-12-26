---
id: ccnaauto-l-5.1
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-5.1, ccnaauto-5.2, ccnaauto-5.3, ccnaauto-5.4, ccnaauto-5.5, ccnaauto-5.6, ccnaauto-5.7]
title: "Design infrastructure automation as controlled code"
summary: "An engineering team must roll out a routing policy across several sites."
scenario: "An engineering team must roll out a routing policy across several sites. It needs to choose controller or device management, simulate and test the change, review infrastructure code, and use the right automation tool for each step."
sources:
  - url: https://developer.cisco.com/docs/pyats/introduction/
    title: "Cisco pyATS and Genie"
    checked: 2026-12-19
    expect: ["data-driven and reusable testing", "YAML-driven test runner engine"]
  - url: https://developer.cisco.com/docs/network-automation-delivery-model/cicd/
    title: "CI/CD, Network Automation Delivery Model"
    checked: 2026-12-19
    expect: ["automated test and build system", "version control system"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An engineering team plans a routing policy change across several sites. One group proposes a controller workflow, another plans direct device configuration, and a third wants to run an imperative Python script. The safe design represents intended state as reviewed code, tests the impact, and selects a tool that matches the resource boundary and recovery needs.
:::

## What you need to know
### Model-driven automation separates intent from device commands
Model-driven programmability represents desired configuration and observed state as structured data. YANG can define the schema for network configuration and operational data. A controller or device interface can accept model data and apply it through a supported protocol. This differs from building a sequence of CLI strings and parsing terminal output.

An intent model should describe the desired outcome, such as a prefix policy or interface role, using validated values. The automation layer maps that intent to supported device or controller operations. This separation helps reuse a policy across sites and review its meaning before deployment. It does not remove the need to understand platform differences, model versions, or how the target implements the feature.

Model-driven automation can compare desired and observed state, report drift, and apply a correction. That power creates risk if the model is wrong or if ownership is unclear. Identify the system of record for each resource. Keep manual and automated ownership boundaries explicit. A device-level change may later be overwritten by a controller reconciler. A controller-level change may affect many devices at once.

### Controller-level and device-level management have different scope
A controller manages a domain of devices, maintains inventory, and can coordinate policy or workflows across them. It can provide a consistent API and task tracking. Controller APIs are useful when the request is expressed in a platform object or intent and the controller owns the target configuration.

Device-level management communicates with a switch, router, firewall, or server directly through a supported interface such as NETCONF, RESTCONF, NX-API, SSH, or a device SDK. It can expose device-specific details and work when no controller owns the resource. It also makes the automation responsible for per-device reachability, platform differences, ordering, and partial failures.

Use controller-level management when the controller is the source of truth and coordinates the desired outcome. Use device-level management when the target device is the intended authority and direct access is permitted. Some workflows combine the two, but then define which system owns each property and how reconciliation prevents drift. Never change the same field independently through both layers without an ownership rule.

### Simulate and test before applying a change
Cisco Modeling Labs can model topologies with virtual network devices. It is useful for exploring protocol behavior and testing automation against a controlled topology. A simulation may not reproduce every hardware feature, scale limit, license, or timing behavior of production. Confirm which node images and capabilities the lab uses, and do not treat a successful simulation as proof of production compatibility.

Cisco pyATS and Genie provide test and automation tooling. pyATS supports data-driven and reusable testing, while Genie adds network device libraries and parsers. A test can capture pre-change state, apply or observe a change, and compare post-change state. Use focused assertions for the intended behavior, such as neighbor state, route presence, interface status, or policy output. A test should fail when required state is missing, not just when a command returns text.

Use a test pyramid. Unit tests validate model transformations and decision logic with fixtures. Lab tests exercise device interaction and protocol behavior. A staged production rollout validates a small target set before broad deployment. Preserve the testbed definition, software versions, topology, test inputs, and results so a failure can be reproduced.

### Infrastructure CI/CD applies software delivery controls to network changes
An infrastructure pipeline can validate formatting and schema, run unit tests, build an artifact, deploy to a lab, run network tests, require approval, and apply changes in stages. Version control records the desired state and review history. A pipeline should identify exactly which files and devices are affected. Scope expansion should be visible in the change plan.

Separate plan from apply when the tool supports it. Review a diff or execution plan before a write. Preserve the artifact and input revision. Use a staged rollout with health checks and a stop condition. If a site fails validation, halt later sites and capture evidence. The recovery plan might be a rollback, a corrective change, or a manual intervention. Infrastructure changes can have dependencies that make a blind revert unsafe.

### Infrastructure as code records desired state
Infrastructure as code (IaC) manages infrastructure definitions through machine-readable files and software workflows. It can make changes reviewable, repeatable, testable, and traceable. Declarative IaC describes the desired state and lets a tool determine actions. Imperative automation describes ordered actions to perform. A workflow can use both approaches.

An IaC repository should include variables, module versions, environment boundaries, and documentation for how a change is applied. Separate secrets from code. Avoid storing generated state files or credentials in an unrestricted repository. Use remote state locking and access controls when the tool requires a shared state file. Review a plan for unintended replacement, deletion, or broad scope before applying it.

### Select Ansible, Terraform, NSO, or Python by operation
Ansible commonly executes tasks described in playbooks and can manage systems through modules or network collections. It is useful for configuration workflows and orchestration. A playbook should define hosts, variables, tasks, privilege, and expected outcomes. Idempotent modules help make repeated runs converge, but a raw command task may not be idempotent.

Terraform uses providers and declarative configuration to manage resources and compares configuration with state. It is commonly used for provisioning and lifecycle management of API-backed resources. Review the plan, provider version, state, and resource dependencies before applying. State can contain sensitive attributes and must be protected.

Cisco NSO provides network service orchestration and can translate service intent into device configuration using packages and models. It is useful when service-level changes must be coordinated across network devices. Understand service mapping, device ownership, transaction behavior, and rollback support. NSO does not eliminate the need to validate the resulting device state.

Python scripts using Cisco APIs can automate custom workflows, data transformations, validation, and integrations where an existing tool does not fit. Keep scripts modular and testable. Prefer a supported SDK when it covers the operation. Do not write a custom Python loop for functionality already provided by an approved controller or orchestration platform unless the requirements justify that choice.

| Tool or layer | Typical role | Review before execution |
| --- | --- | --- |
| Controller API | Platform intent and multi-device workflow | Target scope, task state, ownership |
| Device API | Direct model or device operation | Capability, release, per-device result |
| Ansible | Task-oriented configuration and orchestration | Hosts, variables, idempotency, privilege |
| Terraform | Declarative resource provisioning and lifecycle | Plan, provider, state, destructive actions |
| Cisco NSO | Service-level orchestration to network devices | Service model, mapping, transaction, rollback |
| Python with Cisco API | Custom integration and validation | SDK version, schema, errors, tests |

## How it works in practice
The team stores the routing intent and test inputs in version control. CI checks the model, runs Python unit tests, and deploys a topology to CML. pyATS runs pre-change checks, the candidate change, and post-change assertions. The pipeline generates a plan showing affected sites. An operator reviews the diff and approves a canary site. After health checks pass, the pipeline continues in bounded batches and stops on the first failure.

The team chooses the controller API because the controller owns the routing policy and can report task state. If a resource is not represented by the controller, the change plan identifies a separate device-level operation and its ownership. The final report stores revision, target IDs, task references, test results, and rollback guidance without storing credentials.

:::warning Common pitfalls
- Mixing controller and direct-device ownership for the same setting.
- Treating a lab simulation as proof of hardware or scale compatibility.
- Running network tests that only check command success and not expected state.
- Applying infrastructure code without reviewing its plan or affected targets.
- Storing secrets in IaC, Terraform state, or test output without controls.
- Assuming an imperative Ansible command task is idempotent.
- Repeating a custom Python workflow instead of using a supported orchestration tool.
- Rolling back automatically without accounting for dependencies and partial completion.
:::

:::exam-lens Exam focus
- Explain model-driven programmability and infrastructure as code.
- Compare controller-level and device-level management.
- Select CML and pyATS roles in simulation and network testing.
- Identify CI/CD gates for infrastructure changes.
- Compare Ansible, Terraform, NSO, and Python API scripts by their roles.
- Recognize common Cisco API workflows suitable for automation and the checks required.
:::

:::predict A network team proposes a reviewed prefix-policy update for 24 routers. A dry-run report lists 24 intended targets and four model validation errors. The service owner argues to bypass validation because the same text worked on one lab router. A second reviewer notes that the lab uses a newer model revision and a different software release. Which path best controls the rollout, and what evidence should permit progression?
Do not bypass validation based on a single lab result. The model revision and software release differ, so the lab does not establish compatibility for all production targets. Resolve the four validation errors against supported model and platform versions, test representative devices in the target release cohort, review the resulting diff, and proceed in a bounded wave only after prechecks and rollback criteria are agreed.
:::

## Decision lab

```oca-lab
{
  "id": "ccnaauto-5-1-policy-rollout-branch",
  "type": "branch",
  "title": "Stage a model-driven policy rollout",
  "start": "validation",
  "nodes": {
    "validation": {"prompt": "The 24-router dry run reports four model errors. The lab router runs a newer release. What should happen next?", "choices": [
      {"label": "Map the errors to each target model and release, then validate a representative cohort", "verdict": "best", "outcome": "Compatibility evidence gathered", "explain": "The production target versions, not the newer lab alone, define whether the model is supported.", "next": "cohort"},
      {"label": "Disable model validation because one lab device accepted the payload", "verdict": "avoid", "outcome": "Target risk unresolved", "explain": "One newer device cannot establish safe support across the 24 production routers."}
    ]},
    "cohort": {"prompt": "Representative devices pass validation and the proposed diff matches the approved prefix policy. What is the controlled next step?", "choices": [
      {"label": "Apply to all 24 at once and inspect only if users report a problem", "verdict": "avoid", "outcome": "Impact unbounded", "explain": "This skips staged observation and delays detection of release-specific behavior."},
      {"label": "Apply to a bounded first wave, verify operational state, then continue against the approved criteria", "verdict": "best", "outcome": "Staged rollout", "explain": "A measured first wave provides production evidence before broader exposure."}
    ]}
  }
}
```

## Summary
- Model desired infrastructure as reviewed data and keep resource ownership clear.
- Controller and device APIs differ in scope, coordination, and responsibility.
- CML offers a controlled topology; pyATS supports reusable network tests.
- IaC and CI/CD make network changes traceable, testable, and staged.
- Choose Ansible, Terraform, NSO, or Python according to the resource and workflow.
