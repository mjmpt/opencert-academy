---
id: tfadv-l-003
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-1b
lang: en
title: Build and review a Terraform execution plan
summary: Select plan options that produce a reviewable proposal for the intended workspace
  and change.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/plan
  title: terraform plan command reference
  checked: '2026-12-13'
  expect:
  - The plan command alone does not actually carry out the proposed changes
  - -refresh-only
- url: https://developer.hashicorp.com/terraform/cli/commands/show
  title: terraform show command reference
  checked: '2026-12-13'
  expect:
  - human-readable output from a state or plan file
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
A hosting team receives a request to add a subnet to a production network during Friday's change window. The pull request is approved, but the operator must confirm which resources Terraform proposes to change and whether the plan targets the production state. A previous change was reviewed against staging by mistake, so this time the operator needs a repeatable planning command and a saved artifact for the apply job.
:::

## What you need to know

### What a plan represents

`terraform plan` compares the configuration with Terraform's recorded state and, by default, refreshes observations of managed objects through the provider. It calculates actions that would move the real infrastructure toward the configuration. The command does not itself perform those proposed actions. This separation lets an operator inspect consequences before a change window begins.

A plan is contextual. Its result depends on the configuration directory, selected workspace or backend state, variable values, provider versions and what the provider reports during refresh. A useful review therefore starts by establishing the working directory and state context, not by reading action symbols in isolation. If a team has multiple environments, write down the intended workspace and variable source in the change record.

The usual plan displays proposed actions in the terminal. Terraform marks new resources, updates, replacements and destructions. A replacement can involve destroying and recreating an object when an argument cannot be changed in place. Inspect the resource address, attributes, dependencies and reason for replacement. A concise summary is not enough when an infrastructure object has production traffic or durable data.

### Refresh behavior and planning modes

In a normal plan, Terraform asks providers to observe remote objects and updates its in-memory view of state for comparison. This can reveal drift, such as a security rule changed outside Terraform. The normal plan still evaluates configuration changes as well. If the task is specifically to reconcile Terraform's records with reality without proposing configuration changes, `-refresh-only` creates a refresh-only plan. Review it and apply it only when the team intends to record observed remote values in state.

A refresh-only plan does not repair the remote object to match configuration. It updates Terraform's recorded view of the object when applied. The next normal plan can then propose configuration changes to restore the desired settings. This distinction matters during incident response. If an operator sees an emergency console change, first decide whether the configuration should adopt it or whether Terraform should later reverse it.

A normal plan can also use `-refresh=false`, but that skips the provider refresh step. The result can miss out-of-band changes and is suitable only when the operator understands the stale-state risk and has a reason to avoid refresh. It is not a routine speed switch for production review. If the current remote condition matters, use the normal refresh behavior.

### Variables, targets, and scope

Variables are part of the planned intent. Use the same variable inputs for planning and the later apply. `-var-file=prod.tfvars` supplies values from a file, while `-var` can set an individual value. Avoid putting credentials or sensitive values in a command that becomes shell history. Terraform can mark values sensitive in output, but plan and state data can still contain sensitive information.

`-target` narrows planning to selected objects and their dependencies. HashiCorp documents targeting as an exceptional recovery tool, not as the ordinary way to divide a configuration into deployment stages. A targeted plan may leave other configuration changes unapplied and produce an incomplete picture. For routine work, structure the configuration and state boundaries to match operational ownership instead.

`-replace=ADDRESS` asks Terraform to replace a specified resource during planning. This is more explicit than editing an unrelated attribute to force recreation. It still requires a careful review of dependencies and data impact. The option does not mean the replacement is safe simply because it was intentional.

### Saved plans and review boundaries

Use `-out=FILE` to write a plan file. A saved plan is intended to be consumed later by `terraform apply FILE`. It preserves the planned decisions for that operation, rather than asking Terraform to create a fresh plan at apply time. That makes it useful in a reviewed automation pipeline, where a reviewer approves the exact proposal that the apply job uses.

The file is sensitive operational material. It can contain configuration and values that should not be broadly accessible. Store it only in a controlled pipeline artifact location, restrict readers, set a short retention period, and remove it when the run finishes. Do not commit it to source control or attach it to a public ticket. The plan is also tied to the context in which it was produced. If configuration, relevant state, or inputs change, generate and review a new plan rather than assuming an old approval still applies.

| Planning choice | Best fit | Main review concern |
|---|---|---|
| Normal plan | Review a proposed configuration change | Confirm refresh results and target state |
| Refresh-only plan | Record remote drift in state | It does not change remote infrastructure |
| Saved plan with `-out` | Approve one proposal for later apply | Protect artifact and use the exact approved file |
| Targeted plan | Exceptional recovery of selected objects | It can omit unrelated configuration changes |

## How it works in practice

The operator enters the root module and confirms the workspace before planning. For a CLI workspace workflow, a compact sequence is:

```sh
terraform workspace show
terraform plan -var-file=prod.tfvars -out=prod.tfplan
terraform show prod.tfplan
```

The workspace command is a context check. In a backend that does not use CLI workspaces, the team must verify the backend's state selection using its documented workflow instead. The operator should also confirm the intended variable file and that the provider lock file is present. The plan command refreshes remote objects by default, calculates the proposal and saves it to `prod.tfplan`.

The third command renders the saved plan in a human-readable form for review. Review the full resource changes, not only the final count. Look for an unexpected destroy, replacement, public exposure, address change or change to a persistent disk. Confirm that resources with dependencies are updated in a safe order. If a value is marked sensitive, ensure the people and systems that can read the artifact are authorized.

For automation, the review stage should pass the saved plan artifact from the plan job to the apply job without modifying it. The apply job should use the exact artifact approved by the reviewer. Re-running `terraform plan` in the apply job would calculate a different proposal and break that link between approval and action. When the saved plan cannot be used because the operational context changed, stop and produce a replacement plan for review.

A refresh-only review has a different purpose. Suppose a network operator temporarily changed a route in the provider console during an outage. Run `terraform plan -refresh-only`, inspect the remote value that Terraform proposes to record, and decide whether the change is accepted. If accepted, applying the refresh-only plan updates state. Then make the corresponding decision in configuration. A subsequent normal plan can show whether Terraform will preserve the route or restore the declared configuration.

:::predict The saved plan shows one in-place update to the intended service, but its output also shows a replacement for a separately managed database. The ticket only authorizes the service update. Should the operator apply the saved plan?
No. The database replacement is outside the ticket and has a material impact. Stop, verify workspace and configuration inputs, and identify why the database action appears. Prepare a plan whose complete action set matches the approved change, then obtain review of that exact plan.
:::

```oca-lab
{
  "id": "terraform-advanced-003-case-branch",
  "type": "branch",
  "title": "Review a mixed execution plan",
  "prompt": "A saved plan contains a requested service update and an unrelated replacement. Decide how to handle it.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Given the evidence below, what is the best next action?\n• The plan updates the service named in the ticket.\n• The plan replaces a database outside the ticket scope.\n• The saved plan was created for the intended workspace.",
      "choices": [
        {
          "label": "Stop and investigate the database replacement, then create and review a plan matching the approved scope.",
          "next": "result",
          "verdict": "best",
          "outcome": "The database replacement blocks the release.",
          "explain": "A plan is reviewed as a whole. The out-of-scope replacement must be explained and removed or separately approved before applying."
        },
        {
          "label": "Apply the saved plan because the intended service update is present.",
          "verdict": "avoid",
          "outcome": "The database would be replaced along with the intended service update.",
          "explain": "The saved plan also carries a database replacement. Applying it would exceed the ticket scope."
        }
      ]
    },
    "result": {
      "prompt": "The database replacement is traced to an unrelated variable change in the saved plan inputs. How should the team proceed?",
      "choices": [
        {
          "label": "Use the same saved plan because its service update was already reviewed.",
          "verdict": "avoid",
          "outcome": "The saved plan still contains the original replacement.",
          "explain": "The plan still contains the unrelated replacement and must not be applied."
        },
        {
          "label": "Correct the input source, create a fresh plan, and review its entire action set against the service ticket.",
          "verdict": "best",
          "outcome": "The new plan reflects the corrected input.",
          "explain": "A fresh plan with corrected inputs provides evidence that the unrelated replacement is gone and the requested service change remains."
        }
      ]
    }
  },
  "trademark": "Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- **Planning from the wrong root directory.** Confirm the configuration directory and backend before trusting resource addresses.
- **Assuming a successful plan means a safe change.** Review replacements, deletion effects and data-bearing resources individually.
- **Using `-refresh=false` to hide drift.** Keep normal refresh for ordinary review unless stale observations are an explicit constraint.
- **Treating refresh-only as a repair.** It records observed reality in state; it does not edit the remote object.
- **Applying a newly recalculated plan after approving an earlier file.** Apply the approved saved plan or stop for a new review.
- **Sharing plan artifacts broadly.** Restrict access because plans may expose sensitive values and infrastructure details.
:::

:::exam-lens Exam focus
- Choose normal planning or refresh-only planning based on whether the task evaluates configuration or records remote drift.
- Explain why a plan is a proposal and why `terraform plan` alone does not apply its actions.
- Select `-out` and `terraform show` when a reviewed plan must be carried into a later apply step.
- Identify the risks of targeting and skipping refresh in routine operations.
- Verify workspace, variable and backend context before interpreting the proposed actions.
:::

## Summary

- A plan compares configuration, state and provider observations to calculate proposed actions.
- Normal planning refreshes managed objects unless refresh is explicitly disabled.
- Refresh-only planning records remote observations when applied and does not change remote infrastructure.
- A saved plan supports approval of the exact proposal later applied.
- Protect plan artifacts and repeat planning when the relevant context changes.
