---
{
  "id": "tf-l-7b",
  "exam": "terraform-004",
  "exam_version": "Terraform 1.12",
  "objective_ids": [
    "tf-7b"
  ],
  "lang": "en",
  "title": "Inspect Terraform state from the CLI",
  "summary": "State commands inspect the currently selected state. List finds addresses; show displays one instance’s recorded attributes. Module paths and instance keys are part of resource addresses. State output can contain sensitive values and needs careful handling. Use a plan when the question concerns proposed reconciliation.",
  "origin": "ai-draft",
  "sources": [
    {
      "url": "https://developer.hashicorp.com/terraform/cli/commands/state/list",
      "title": "terraform state list command reference",
      "checked": "2026-12-12",
      "expect": [
        "terraform state list command reference"
      ]
    },
    {
      "url": "https://developer.hashicorp.com/terraform/cli/state/inspect",
      "title": "Inspect Terraform state overview",
      "checked": "2026-12-12",
      "expect": [
        "terraform state show command displays detailed state data about one resource"
      ]
    }
  ],
  "review": {
    "expert": {
      "by": "",
      "date": ""
    },
    "second": {
      "by": "",
      "date": ""
    }
  },
  "status": "draft"
}
---
## Scenario

A platform engineer receives a drift alert for a database instance, but the console name differs from the name used in Terraform. Before opening a change, the engineer must identify the managed address, inspect the recorded attributes, and avoid exposing sensitive state in the ticket.

## What you need to know


### State is Terraform’s recorded binding

Terraform state maps resource instances in configuration to remote objects and stores attributes needed for future operations. It is not a complete live inventory of an account. An object absent from a particular state may still exist and may be managed by another workspace or tool. State inspection answers what this working directory and selected workspace currently track. It does not prove that the remote object has not changed since the last refresh. A plan performs the comparison process that can refresh provider data and propose reconciliation.

### List addresses before selecting an object

terraform state list prints resource instance addresses in the current state. The list is useful when the operator knows a service or module but not the exact Terraform address. A resource may appear under a module path or with an instance key. Use a narrow address filter when the state is large, then verify the exact address before using a command that expects one resource. Listing addresses does not show all attributes, and it does not modify state. It is a useful first step in an incident because it limits unnecessary disclosure.

### Show one instance and interpret its fields

terraform state show displays attributes recorded for a single resource instance. It can reveal provider identifiers, names, computed values, and configuration-derived attributes. The output is useful for understanding Terraform’s current binding, but it can contain sensitive data. Treat terminal output, shell history, CI logs, and copied diagnostics as information that may be retained. Use it locally or in an approved restricted session. For a machine-readable workflow, Terraform also has state inspection options, but scripts should be designed against documented output formats rather than parsing human-formatted output casually.

### Understand workspace and backend context

State commands operate against the state selected by the initialized working directory and current workspace. A shared repository can have several environments or workspace names, so the same resource address may refer to different remote objects in different states. Before inspection, confirm the directory, backend, and workspace. Do not assume the cloud CLI account or console region determines the Terraform state selection. Conversely, do not switch workspaces casually during an incident: commands after the switch will inspect another state. Use the documented workspace listing and selection commands when you need to verify context.

### Inspect without confusing state with live truth

State show is a view of stored state. A remote operator may have changed an object since Terraform last refreshed it. A plan refreshes state information as part of planning unless refresh behavior is altered, then compares it with configuration. If the question is “what does Terraform currently remember?”, use state inspection. If the question is “what would Terraform do now?”, create and review a plan. If the question is “what is the provider reporting live?”, use an appropriate provider or cloud read operation as well. Each view serves a different diagnostic purpose.

### Use state commands carefully

State commands include read-only inspection and commands that modify the state. State list and state show are inspection tools. State mv, state rm, and state push can alter Terraform’s recorded bindings or state itself. Before running any modifying command, understand its effect, verify the backend and workspace, and follow the team’s change procedure. A mistaken state rm does not delete the cloud object, but Terraform may later consider the object unmanaged and propose a new resource. A mistaken move can cause confusing address mappings. Never use a state mutation command simply to make a plan look clean.

### Handle sensitive output as an operational risk

Marking a Terraform output sensitive changes how Terraform presents it in normal output, but it does not remove sensitive values from state. State files and plan files require access controls. When troubleshooting, capture only the minimum useful evidence and redact identifiers or values according to policy. Avoid attaching full state output to a ticket if one address and a few non-sensitive fields explain the issue. If logs are required, restrict their destination and retention. The safest inspection is one that answers the question without creating another copy of sensitive data.

### Build a repeatable investigation record

For the database alert, record the repository revision, selected workspace, exact address, command run, time, and relevant output fields. Then compare state with the live provider view and a reviewed plan. This makes the diagnosis reproducible and helps separate stale state from actual remote drift. The record should not include credentials, full state JSON, or unrelated resource values. If an address is missing, verify the workspace and backend before concluding the object is unmanaged. On the exam, match each CLI command to the information it returns and distinguish inspection from mutation.

## How it works in practice

The team knows the object is probably inside the production module but does not know its full address. It narrows the address list, inspects exactly one instance, then builds a plan for live reconciliation.

```bash
terraform workspace show
terraform state list | grep database
terraform state show 'module.data.aws_db_instance.primary["main"]'
terraform plan
```

Use `terraform state list` to discover addresses in the currently selected state, then `terraform state show 'module.network.aws_vpc.main'` to inspect one instance. Quote addresses containing brackets so the shell does not interpret them. State show displays Terraform's recorded attributes, not a fresh guarantee of the remote object's current values; use a plan or provider-native read when current remote truth is the question.

## Comparison

| Command | Primary result | State mutation |
|---|---|---|
| terraform state list | Addresses of tracked instances | No |
| terraform state show | Recorded attributes for one instance | No |
| terraform plan | Proposed actions after comparison | May refresh state data |
| terraform state rm | Removes a binding from state | Yes |

## Common pitfalls

- Assuming state list is a live cloud inventory. It lists instances in the selected state.
- Forgetting module paths or instance keys. Copy the full address exactly.
- Treating state show output as current remote truth. Compare with a plan or provider read.
- Pasting sensitive attributes into a broad-access ticket. Share only necessary evidence.
- Running state rm to silence drift. It changes Terraform ownership records, not the remote object.

## Exam focus

- Select state list or state show based on the information needed.
- Confirm backend and workspace before interpreting an address.
- Distinguish stored state from refreshed provider data and a plan.
- Recognize which state commands are read-only and which mutate bindings.

## Summary

- terraform state list identifies addresses in the selected state.
- terraform state show displays recorded attributes for one address.
- Backend, workspace, module path, and instance key shape the selected context.
- State output may contain sensitive values and needs careful handling.
- Use a plan or provider read when the question concerns current remote behavior.
