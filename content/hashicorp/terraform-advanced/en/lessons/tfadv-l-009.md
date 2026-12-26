---
id: tfadv-l-009
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-1e
lang: en
title: Reconcile emergency changes through refresh-only plans
summary: Separate recording an out-of-band change from changing infrastructure back to match configuration.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/plan
  title: terraform plan command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - refresh-only mode
  - update the Terraform state and any root module output values
- url: https://developer.hashicorp.com/terraform/language/state
  title: State (HashiCorp)
  checked: '2026-12-13'
  expect:
  - map real world resources to your configuration
  - one-to-one mapping between configured resource instances and remote objects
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
A regional payment provider has a Terraform-managed firewall rule protecting its production API. During an incident, the network on-call engineer widened the allowlist through the cloud console to restore traffic from a partner. The service is stable, but the next normal Terraform plan proposes removing that emergency address. The platform team needs to record what happened, decide whether to retain the change, and produce a reviewed configuration that will not silently undo the incident response.
:::

## What you need to know

### State binds addresses to real objects

Terraform state is the record that connects an address in configuration, such as `cloud_firewall_rule.partner`, with a particular remote object. It also keeps metadata that helps Terraform determine which operations are needed. It is not simply a cache that can be discarded after a deployment. Terraform relies on its bindings to distinguish an existing object from an object it has never managed. HashiCorp states that Terraform refreshes state from real infrastructure before operations, then uses state to determine changes.

This model explains why configuration and state can disagree after a console edit. The HCL still expresses the prior desired value. The remote service now reports the emergency value. During a normal plan, Terraform compares configuration with refreshed remote information and can propose restoring the configured value. The plan is a proposal, not a judgment that the console edit was wrong. The operator must connect the difference to the ticket and decide whether the change is temporary or has become the new requirement.

State expects a one-to-one relationship between configured resource instances and remote objects. If the team has lost or duplicated a binding, a normal plan may propose creating an object that already exists or managing one object from two addresses. Before changing state, inspect the workspace, backend, and resource address. A correct state operation in the wrong workspace can still affect the wrong environment.

### Refresh-only records observations

Refresh-only planning has a deliberately narrow goal: update Terraform state and root output values to reflect changes already made to remote objects. The command `terraform plan -refresh-only` shows those proposed state updates. Applying the reviewed refresh-only plan records the observed situation. It does not update the HCL configuration, and it does not restore the resource to the value expressed in HCL.

That distinction makes refresh-only useful during incident follow-up. First, the team can record exactly what exists after emergency work. Then it can decide whether to keep that state. If the widened firewall rule is now approved, change the HCL to express it and make a normal plan. If it was only a temporary mitigation, leave the original HCL and prepare a normal plan to restore the narrower rule after the incident owner approves the service impact. The two steps preserve a clear sequence: observe, decide, then reconcile desired configuration.

Refresh-only planning is not a general substitute for normal planning. It cannot answer whether current configuration should create, update, replace, or delete an object. It also depends on the provider being able to read the relevant attributes. If an API does not expose a field, Terraform cannot reliably detect a console edit to that field through refresh. Check provider documentation when a specific attribute appears absent from state or plan output.

### Drift is evidence that needs interpretation

Drift describes a difference between the recorded or configured intent and what the provider observes remotely. Not every difference is an unauthorized change. An operator may have made a documented emergency edit. A service may normalize a value after accepting it. A provider may expose a computed field that was never directly configured. A useful review identifies the affected resource address, the attribute, the source of the edit, and its operational owner.

Do not treat every drift report as a command to overwrite production. Read the plan and the ticket together. Check whether the provider marks the changed field as requiring replacement. A change to a security rule may be in-place, while a different immutable field can cause replacement. The resource-specific provider documentation defines those behaviors. If the proposed action risks connectivity, data retention, or availability, involve the service owner before applying it.

| Operation | Changes state | Changes remote infrastructure | Changes HCL |
|---|---:|---:|---:|
| Normal plan | Refreshes observations while planning | No | No |
| Apply normal plan | Yes | Yes, to follow configuration | No |
| Refresh-only plan | Proposes state and root output updates | No | No |
| Apply refresh-only plan | Yes, records observed remote values | No | No |
| Edit configuration and normal apply | Yes | Yes, to follow revised configuration | Yes, before apply |

## How it works in practice

The incident record says the partner address `203.0.113.64/28` was added to a managed rule. The configuration still contains only the former range. The engineer confirms the active workspace and backend, then creates a refresh-only plan:

```shell
terraform workspace show
terraform plan -refresh-only -out=incident-observed.tfplan
terraform show incident-observed.tfplan
```

The output should be reviewed for the expected firewall resource and the specific observed attribute. The saved plan is a sensitive artifact because plan files can include configuration and values that terminal output may obscure. Store it only in the approved restricted location, and follow the team retention policy. The reviewer checks that no unexpected resources are included and that the run is using the production state expected by the incident ticket.

After approval, the operator applies that exact saved refresh-only plan:

```shell
terraform apply incident-observed.tfplan
```

This records the provider-observed value in state. It leaves the configuration unchanged. Next, the incident owner decides that the partner range is a permanent requirement. The HCL is updated in a reviewed change, and a normal plan verifies that configuration now describes the approved firewall rule. If instead the range should be removed, the configuration remains unchanged and a normal plan can show the planned restoration. Either way, use a fresh normal plan and review its actions before applying.

The team also records the exact resource address, account, workspace, ticket, operator, and plan result. That evidence prevents a later reviewer from confusing an emergency repair with an unexplained configuration change. If the state update reports an unexpected resource difference, stop and investigate before applying. Do not edit the JSON state file by hand. HashiCorp provides the `terraform state` commands to perform supported state operations while insulating operators from internal state format changes.

If the normal plan continues to show no change after an expected HCL edit, verify that the edited directory and workspace are the ones used by the run. Confirm the provider identity and configuration variables as well. If the provider cannot read the changed property, use the provider's documented behavior and the cloud control plane's audit trail to investigate. Do not infer success solely because a plan is empty.

:::predict The normal plan proposes narrowing a firewall rule. The incident ticket documents a temporary widening, and the provider refresh reports the wider value. What operation records the current observation without applying the narrowing?
Use a reviewed refresh-only plan and apply that saved refresh-only plan after confirming the resource, workspace, and observed address range. That updates state to record the provider observation while leaving HCL and remote infrastructure unchanged. The later decision to keep or remove the range needs a separate configuration decision and normal plan.
:::

```oca-lab
{
  "id": "terraform-advanced-009-case-branch",
  "type": "branch",
  "title": "Record emergency drift safely",
  "prompt": "A firewall allowlist was widened during an incident and the configuration still has the old range.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Given the evidence below, what is the best next action?\n• The incident ticket records the emergency address.\n• Provider refresh reports the wider remote value.\n• The service owner has not yet decided whether the change is permanent.",
      "choices": [
        {
          "label": "Create and review a refresh-only plan, then apply that exact plan to record the observed value in state.",
          "next": "result",
          "verdict": "best",
          "outcome": "The review isolates the observed change from infrastructure updates.",
          "explain": "Refresh-only records remote observations without changing HCL or infrastructure. The later disposition remains a separate decision."
        },
        {
          "label": "Apply a normal plan to make the remote rule match the old configuration immediately.",
          "verdict": "avoid",
          "outcome": "The emergency rule may be removed prematurely.",
          "explain": "That would narrow the rule before the service owner decides whether the emergency range is still needed."
        }
      ]
    },
    "result": {
      "prompt": "The refresh-only plan shows the expected wider address and no other drift. What does applying it accomplish?",
      "choices": [
        {
          "label": "It records the provider-observed value in state while leaving configuration and remote infrastructure unchanged.",
          "verdict": "best",
          "outcome": "State records the observed rule while the configuration remains unchanged.",
          "explain": "That is the defined refresh-only purpose. The owner can then decide whether to update configuration or restore the prior value."
        },
        {
          "label": "It updates configuration and permanently approves the emergency address.",
          "verdict": "avoid",
          "outcome": "The next normal plan can still propose reversing the change.",
          "explain": "Refresh-only does not edit HCL or make the business decision that the change is permanent."
        }
      ]
    }
  },
  "trademark": "Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- **Applying refresh-only and assuming configuration changed.** It only records observed values. Make a separate reviewed HCL change when the requirement changes.
- **Using refresh-only to fix unwanted drift.** A refresh-only plan accepts the observed remote value into state. Use normal planning to reconcile toward configuration.
- **Ignoring workspace identity.** Verify the current workspace and backend before reading or writing state.
- **Treating all drift as an attack.** Correlate differences with tickets, audit logs, provider normalization, and computed attributes.
- **Committing a saved plan.** Plan files can contain sensitive values. Handle them like restricted operational artifacts.
- **Editing state JSON directly.** Use Terraform's state commands and preserve a recoverable state backup according to the backend process.
:::

:::exam-lens Exam focus
- Distinguish state refresh from a normal plan that reconciles infrastructure to configuration.
- Explain when refresh-only mode is appropriate after an intentional out-of-band change.
- Identify why remote state and configuration can represent different stages of an incident.
- Review workspace identity and proposed actions before applying state changes.
:::

## Summary

- State binds Terraform resource addresses to remote objects.
- Refresh-only mode records observed remote changes in state and root outputs.
- Refresh-only does not edit HCL or restore remote infrastructure to the configured value.
- Use a separate normal plan to reconcile toward the approved configuration.
- Verify the workspace, resource, plan contents, and sensitive artifact handling before applying.
