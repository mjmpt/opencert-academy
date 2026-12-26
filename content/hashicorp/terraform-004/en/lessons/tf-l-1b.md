---
id: tf-l-1b
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-1b
lang: en
title: Repeatability, collaboration, and controlled change
summary: Use shared configuration and review controls to make infrastructure changes
  repeatable across operators.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/intro
  title: Terraform Overview (HashiCorp)
  checked: '2026-12-12'
  expect:
  - terraform is an infrastructure as code tool
- url: https://developer.hashicorp.com/terraform/tutorials/certification-004/associate-review-004
  title: Terraform Associate review (HashiCorp)
  checked: '2026-12-12'
  expect:
  - terraform associate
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
A finance team has three administrators creating nearly identical test networks by hand. Names drift, required tags are missed, and a cleanup request depends on whoever remembers the original setup. The team wants reusable patterns, visible changes, and a controlled way to make exceptions without turning every environment into a bespoke script.
:::

## What you need to know

### The working model

IaC patterns improve consistency because the desired shape is represented in reviewable files. Reuse can come from modules and input variables, while environment-specific values remain explicit. A version-controlled change creates a history of intent and review decisions. The benefit is not merely fewer keystrokes: reviewers can compare a proposed network change with the current configuration before it reaches an account. Automation also reduces manual transcription errors when the same pattern is deployed repeatedly.

### Operational decision points

For the finance team, standardization works best when the module interface expresses actual policy. A required tag can be assembled from inputs, and a validation condition can reject a malformed environment value. Avoid adding dozens of switches that let each caller defeat the baseline. A reusable module also needs a change process: consumers should know which version they use and when an interface change requires migration. For parallel work, keep environment state boundaries deliberate. Two teams applying to the same state can race even when their files live in separate branches. Use the backend’s supported locking and establish one authoritative apply path. The source repository is a record of proposed and accepted intent, while state records Terraform’s current object mapping. Both are needed to explain an unexpected plan.
### Keeping reuse practical

A module is useful when it captures a stable pattern with meaningful inputs and outputs. A module that merely wraps one resource without adding an interface or repeated policy can make navigation harder. The finance team can start with one network module that consistently applies tags and exposes subnet identifiers. Its callers pass the environment and approved address range. If every caller needs a different low-level toggle, revisit the abstraction. A broad interface transfers complexity to every caller and weakens the baseline the module was meant to enforce.

A code review should answer two separate questions. Does the source change express the intended design? Does the calculated plan match the operational request? A readable diff can still produce an unexpected plan because state or provider behavior changed. Conversely, a small source change can destroy a resource if it modifies an immutable argument. Reviewers should understand planned replacement and deletion effects, identify affected consumers, and confirm the target environment. A branch approval should not be treated as permission to apply to every environment automatically.

Reproducibility means controlling inputs that influence behavior. Record module sources and versions, provider constraints and lock selections, and the variable values used for a deployment. External data sources and API behavior can still change. If a team must reproduce a past result, retain the relevant source revision and deployment inputs under its retention policy. Do not copy secrets into that record. Use references to an approved secret mechanism and restrict access to state and plan artifacts that may capture sensitive values.

### How this pattern affects the team

Version control enables collaboration, but it does not automatically make concurrent applies safe or establish approvals. A team still needs branch review, protected state handling, credentials, and a rule about who can apply. Plans improve change visibility because they show create, update, replace, and destroy actions. Reproducibility also has limits: provider versions, module versions, variable values, remote APIs, and external data all influence results. Pinning and recording these inputs narrows variation.

### Comparison

| Pattern | Useful when | Control to retain |
|---|---|---|
| Shared module | Environments need the same structure | Version and review interface changes |
| Separate variable files | Same design needs different values | Validate and review each environment value |
| Copied configurations | Rarely, during a short migration | Track and remove divergence deliberately |

## How it works in practice

A shared root module may expose a small set of inputs such as region, environment name, and address range. The team can validate those inputs and pass them to reusable child modules. The module defines resources consistently, while separate variable files supply values for development and staging. This division makes shared policy visible in one place. A local exception should be a deliberate input or a separate module choice, not a copied folder that silently diverges.

For a team change, keep shared inputs explicit. A developer may reproduce a plan only when the Terraform version, provider lock file, variable set, backend, and workspace context agree. The lock file selects provider packages; it does not pin arbitrary environment values. When two engineers see different plans, compare those inputs before assuming one plan is stale or incorrect.

A saved plan is a concrete artifact for a particular configuration and planning context. Store it only in the controlled pipeline location, restrict access, and associate it with the reviewed revision. Plans can contain sensitive values. A new commit or changed input calls for a new plan and review, because approval of an earlier artifact does not approve the newly calculated actions.

### Change record checklist

At closeout, record the resulting run identifier or command output and confirm the service outcome through its own health signal. Terraform success means the requested provider operations completed; it does not prove that an application is healthy or that a dependent team accepted the change. Route those checks to named owners and preserve their result with the deployment record.

### Operational review

For example, a reviewer comparing two proposed plans should first confirm that both were generated from the same commit, workspace, and variable inputs. If those match but the actions differ, inspect state freshness and provider selection next. This comparison turns a vague disagreement into a testable cause. Keep the final approval attached to the plan that the deployment job will consume, and verify the applied revision after the run finishes.


### Diagnostic review

### Worked diagnostic: two operators receive different plans

Two administrators report different results for the same pull request. One plan proposes three changes in the staging account. The other shows several resources as new and proposes deletion of an existing address range. Both ran `terraform plan`, but one command used `staging.tfvars` and the staging workspace while the other used a default variable set and a different backend configuration. The source commit is the same; the execution context is not. Comparing the summaries as if they were equivalent would hide the actual cause.

Stop apply and collect each run's commit, Terraform version, provider lock selection, backend and workspace identity, variable-file names, provider identity result, and plan artifact. Keep secret values out of the comparison. Confirm which context is authorized for the requested change. Then rerun from a clean working directory with the intended inputs and lock file, and bind the plan artifact to that run. Compare resource addresses and actions, not just the operation totals. If two plans still differ under the same recorded inputs, inspect state freshness, external data sources, and provider responses before approval.

For collaboration, define a canonical plan command or pipeline interface and make the target context visible in run output. A module version or branch approval alone does not establish which state will be changed. Keep state locking and one authoritative apply path so separate branches cannot race against the same remote record. The team should be able to reproduce the reviewed plan from the recorded revision and nonsecret inputs.
:::predict The same commit produced a staging plan for one operator and a production replacement plan for another; their workspaces and variable files differ. Which result can be reviewed?
Neither plan is interchangeable. Establish the authorized target, rerun with the intended backend, workspace, variables, Terraform version, and locked providers, then review and apply only that plan artifact.
:::

```oca-lab
{
  "id": "tf-l-1b-plan-context-mismatch",
  "type": "branch",
  "title": "Compare plans from matching contexts",
  "prompt": "Resolve a plan disagreement by checking the context that produced each artifact.",
  "start": "contexts",
  "nodes": {
    "contexts": {
      "prompt": "Two plans for one commit differ. One used staging state and `staging.tfvars`; the other used a default workspace and inputs and proposes replacement. What should happen first?",
      "choices": [
        {
          "label": "Use the smaller plan because fewer operations are usually safer.",
          "verdict": "avoid",
          "outcome": "The operation count does not establish the correct target or intent.",
          "explain": "A small plan can still affect the wrong environment or an important resource."
        },
        {
          "label": "Apply the staging plan because the pull request names staging, even if its run context is unverified.",
          "verdict": "avoid",
          "outcome": "The plan artifact may not match the authorized backend and inputs.",
          "explain": "Verify the actual workspace, backend, inputs, and provider identity recorded for the run."
        },
        {
          "label": "Stop both applies, establish the authorized target, and regenerate one plan with matching recorded inputs and state context.",
          "verdict": "best",
          "outcome": "Review proceeds from a single reproducible target.",
          "explain": "Attach approval to the plan produced for the intended environment and exact revision.",
          "next": "repro"
        }
      ]
    },
    "repro": {
      "prompt": "The intended workspace and inputs are confirmed. What should the team compare before approving the regenerated plan?",
      "choices": [
        {
          "label": "Resource addresses, actions, changed attributes, and provider target against the ticket.",
          "verdict": "best",
          "outcome": "The review checks operational scope as well as plan totals.",
          "explain": "Confirm replacements and deletions individually and preserve the artifact and context record."
        },
        {
          "label": "Only the total count of changes.",
          "verdict": "avoid",
          "outcome": "A consequential replacement can be hidden in a small count.",
          "explain": "Review the action and attributes for each important address."
        },
        {
          "label": "Only the HCL diff, because the plan was generated from the same commit.",
          "verdict": "avoid",
          "outcome": "Provider behavior, inputs, and state can change the proposed result.",
          "explain": "The plan is separate evidence and must be inspected in its actual context."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Copying a module for each environment.** That creates drift; use inputs for intended variation.
- **Assuming version control prevents concurrent applies.** Protect state and define an apply policy.
- **Treating a green plan as a guarantee.** Review replacements, dependencies, and external changes.
- **Using broad inputs without validation.** Reject invalid names or ranges near the module boundary.
:::

:::exam-lens Exam focus
- Explain consistency and repeatability benefits of reusable configuration.
- Recognize review history and plans as collaboration controls.
- Identify limits involving drift, state, and concurrent operation.
:::

## Summary

- Shared modules reduce repeated configuration when their inputs and outputs stay deliberate.
- Version control makes proposed infrastructure changes reviewable and traceable.
- Plans improve coordination, but they do not prevent drift or concurrent changes.
- Compare plans from the same commit, workspace, and variable set.
- Confirm the deployed revision after the automation run completes.
