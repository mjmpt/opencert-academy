---
id: tf-l-6d
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-6d
lang: en
title: Reconcile Terraform state and infrastructure drift
summary: Detect out-of-band changes, choose a refresh-only or corrective plan, and
  preserve intentional emergency changes.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/plan
  title: terraform plan command reference
  checked: '2026-12-12'
  expect:
  - Refresh-only mode
- url: https://developer.hashicorp.com/terraform/cli/commands/refresh
  title: terraform refresh command reference
  checked: '2026-12-12'
  expect:
  - Deprecated. Instead, add the -refresh-only flag to terraform apply and terraform
    plan commands.
- url: https://developer.hashicorp.com/terraform/language/state
  title: Terraform State
  checked: '2026-12-12'
  expect:
  - Terraform expects a one-to-one mapping between configured resource instances and
    remote objects.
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
An operations team changes a firewall rule in the cloud console during an incident to restore service. The Terraform configuration still declares the previous rule. At the next release, a normal plan proposes reverting the emergency adjustment. The team must determine whether the console change is temporary or intended, reconcile Terraform state, and update configuration so future plans express the approved policy.
:::

## What you need to know

Terraform state maps resource instances in configuration to remote objects. Drift occurs when the real object changes outside the Terraform workflow or when an object changes through another actor. A plan refreshes information from providers and compares configuration, state, and remote observations to calculate proposed actions. Refresh is observation and state reconciliation; it does not automatically make the configuration match the remote system.

A normal plan generally shows how Terraform would move remote infrastructure toward configuration after refreshing. If a console edit changed an argument, the plan may propose an update or replacement to restore the declared value. This is often the right result when the console change was unauthorized or temporary. If the emergency change is now approved, update configuration to reflect the desired setting before applying. Otherwise a later plan will continue to propose undoing it.

Refresh-only mode creates a plan whose goal is to update state and root module outputs to match remote objects, without changing those objects. It can be useful after a deliberate out-of-band change when the team wants Terraform's recorded view to catch up first. Review the refresh-only plan and apply it intentionally. Refresh-only does not rewrite configuration, so a subsequent normal plan can still propose changes if configuration disagrees with the remote object.

The legacy `terraform refresh` command is deprecated. Current workflows use `terraform plan -refresh-only` or `terraform apply -refresh-only` to inspect and apply state-only updates. Prefer reviewing the plan before applying. A refresh-only apply updates state; it does not remediate remote settings. This distinction is critical during incidents because accepting observations is different from approving the new desired configuration.

Some resources cannot be refreshed if the provider cannot read them or credentials lack permission. A failed refresh is not proof that the object is absent. It may instead indicate an API, authorization, network, or provider issue. Avoid interpreting a missing observation as permission to recreate an object. Resolve the read problem, identify the object's ownership, and inspect state and provider diagnostics first.

Drift may also involve objects deleted outside Terraform. A normal plan can propose creating the missing object again if it remains declared. For an object intentionally retired, remove or change its configuration through an approved process and understand lifecycle effects. Do not use `terraform state rm` as an ordinary drift fix; that removes the binding from state without deleting the remote object and can leave an unmanaged resource. State manipulation commands require a specific ownership and recovery reason.

Not every difference is an actionable drift. Providers normalize values, computed fields may be populated after creation, and plans can show refreshed attributes without proposing changes. Use the plan's action symbols and detailed output to separate observations from proposed mutations. For sensitive or high-impact resources, investigate why a field changed, who changed it, and whether policy permits the new value before updating state or applying a correction.

## How it works in practice

The team first captures the plan while preserving the incident record. It compares the declared rule with the observed remote value and asks the service owner whether the temporary exception should remain.

```sh
terraform plan -refresh-only -out=incident-refresh.tfplan
terraform show incident-refresh.tfplan
```

The reviewer confirms that the plan updates recorded values and outputs without proposing remote object changes. If approved, apply the saved refresh-only plan:

```sh
terraform apply incident-refresh.tfplan
```

That action records the observed state. Next, the owner edits configuration to express the approved rule and runs a normal plan. The normal plan should now converge to the declared intent. If the emergency rule must be removed, configuration retains the prior policy and the reviewed normal plan proposes reverting the console edit. The service owner schedules that action so the incident fix is not undone prematurely.

Do not use the deprecated command in a runbook:

```sh
# Legacy command, deprecated
terraform refresh
```

A modern runbook instead uses plan refresh-only mode, reviews output, and applies deliberately. If a resource disappeared, inspect the provider read error and account ownership. Then decide whether Terraform should recreate it, configuration should retire it, or state recovery is needed. A `terraform state rm` command is not equivalent to deleting the object or adopting a changed value; it only removes Terraform's state binding and should be reserved for specific recovery or ownership-transfer cases.

## Comparison

| Goal | Workflow | Effect on remote objects | Configuration afterward |
|---|---|---|---|
| Inspect proposed convergence | `terraform plan` | Shows actions; does not apply them | Unchanged |
| Record out-of-band observations | `terraform plan -refresh-only`, review, then apply | Refresh-only apply does not modify remote objects | Still unchanged, so normal plan may show differences |
| Correct remote object to declared intent | Normal plan, review, then apply | Applies approved configuration changes | Remains the desired declaration |
| Adopt an approved console change | Update configuration, then plan | Subsequent apply may be a no-op | Matches approved remote intent |
| Forget a state binding | `terraform state rm` | Does not delete remote object | Object may become unmanaged |

The correct path depends on the ownership decision. A refresh-only operation is not a replacement for editing configuration, and a state removal is not a drift reconciliation shortcut.

### Worked diagnostic: preserve an approved emergency change

A planned refresh-only review shows that a security rule differs from configuration after an approved incident response. The service owner confirms the temporary rule must remain until a dependent service recovers. A normal apply from the old configuration could remove that rule. Record the owner's decision and inspect the refresh-only plan to confirm it updates recorded values and outputs without proposing remote changes. If approved, apply that saved refresh-only plan, then update configuration to represent the authorized temporary intent and review a normal plan. When the incident ends, change configuration back through the normal review path and plan the intended correction. Do not use deprecated `terraform refresh` or remove the resource from state to silence the difference; those actions do not encode the ownership decision.

```oca-lab
{
  "id": "tf-l-6d-drift-intent",
  "type": "branch",
  "title": "Reconcile an emergency infrastructure change",
  "prompt": "Preserve approved intent before choosing refresh-only or normal apply.",
  "start": "intent",
  "nodes": {
    "intent": {
      "prompt": "A refresh-only plan shows a security rule changed in the console. The service owner confirms the narrower rule is an approved temporary incident mitigation. What should happen before a normal apply?",
      "choices": [
        {"label": "Run a normal apply from the old configuration to restore Terraform's declared rule immediately.", "verdict": "avoid", "outcome": "Revert an active incident mitigation", "explain": "The owner says the remote rule is intentionally narrower during recovery. Applying the old configuration could remove that mitigation before approval to do so."},
        {"label": "Review and apply the refresh-only plan if approved, then update configuration to represent the temporary rule and plan its later removal.", "next": "closure", "verdict": "best", "outcome": "Record the temporary state and its owner decision", "explain": "Refresh-only records observed values without changing remote objects. Configuration must be updated separately so later plans reflect the approved temporary intent."}
      ]
    },
    "closure": {
      "prompt": "The incident is closed and the owner approves restoring the original rule. Configuration is updated to that approved baseline. Which next action reconciles the object?",
      "choices": [
        {"label": "Create and review a normal plan showing the intended rule change, then apply only after approval.", "verdict": "best", "outcome": "Restore the approved baseline through a reviewed plan", "explain": "The owner has approved ending the temporary mitigation and configuration now expresses the desired baseline. A normal plan shows the proposed remote correction."},
        {"label": "Remove the resource from state so Terraform stops reporting the difference.", "verdict": "avoid", "outcome": "Abandon management instead of restoring intent", "explain": "State removal does not change the remote rule and can leave the object unmanaged. The approved configuration and normal plan should reconcile it."}
      ]
    }
  },
  "trademark": "Illustrative, simulated Terraform drift-reconciliation exercise."
}
```

:::predict A refresh-only plan detects an emergency security-rule change. The service owner says the rule must stay temporarily, but the configuration still declares the old value. Should the operator run a normal apply now?
No. A normal apply could revert the approved emergency rule. Review and, if approved, apply a refresh-only plan to record the observed value, then update configuration to reflect the temporary intent. Plan the eventual restoration separately when the owner approves it.
:::

:::warning Common pitfalls
- Applying a refresh-only plan and assuming configuration changed too. Update configuration separately when the remote value is now desired.
- Using normal apply during an incident before reviewing whether it would revert an emergency change. Confirm intent with the service owner.
- Running deprecated `terraform refresh` in a new procedure. Use refresh-only plan or apply mode.
- Treating a provider read failure as proof that an object is gone. Check permissions, connectivity, and provider diagnostics.
- Removing an address from state to silence a plan. That can leave a live object unmanaged.
- Applying every displayed difference. Distinguish refreshed observations from actions that mutate resources.
:::

:::exam-lens Exam focus
- Explain how Terraform detects drift through refreshed provider data.
- Predict when a normal plan will correct an out-of-band change.
- Select refresh-only mode when the goal is to record remote observations.
- Distinguish refresh-only state updates from configuration changes and remote mutations.
- Recognize deprecated refresh behavior and the risk of unreviewed state surgery.
:::

## Summary

- State provides the mapping Terraform uses to manage remote objects.
- A normal plan compares refreshed objects with declared configuration.
- Refresh-only updates state and outputs without changing remote objects.
- Configuration must be updated separately when an out-of-band value becomes desired.
- Investigate ownership and provider read errors before acting on drift.
