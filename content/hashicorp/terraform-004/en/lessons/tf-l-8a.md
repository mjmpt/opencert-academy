---
{
  "id": "tf-l-8a",
  "exam": "terraform-004",
  "exam_version": "Terraform 1.12",
  "objective_ids": [
    "tf-8a"
  ],
  "lang": "en",
  "title": "Create infrastructure with HCP Terraform remote runs",
  "summary": "HCP Terraform workspaces hold a scoped run and state context. Cloud configuration maps a CLI directory to an organization and workspace. Remote execution runs Terraform in HCP Terraform, not merely with remote state. Review plan details and final run status. Use protected workspace settings for remote variables and credentials.",
  "origin": "ai-draft",
  "sources": [
    {
      "url": "https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/cli",
      "title": "The CLI-driven remote run workflow for HCP Terraform",
      "checked": "2026-12-12",
      "expect": [
        "The CLI-driven remote run workflow for HCP Terraform"
      ]
    },
    {
      "url": "https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/manage",
      "title": "Manage and view runs in HCP Terraform",
      "checked": "2026-12-12",
      "expect": [
        "Manage and view runs in HCP Terraform"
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
:::brief Scenario
A distributed engineering group wants plans and applies to run in a shared controlled environment instead of on each engineer’s laptop. A workspace already has cloud credentials and variables configured. The team must connect its CLI workflow to that workspace and understand what happens when it submits a run.
:::

## What you need to know


### HCP Terraform provides a remote execution context

HCP Terraform can execute Terraform runs in a shared service context. A workspace connects configuration, variables, state, run history, and execution settings for a particular infrastructure scope. With a remote workflow, the developer uses Terraform CLI commands but HCP Terraform performs the remote plan or apply according to the workspace configuration. This separates the operator’s workstation from the execution environment and centralizes run records. It does not remove the need to review plans, grant least privilege, or manage provider credentials.

### Connect a working directory to the intended organization

A cloud block configures the CLI to use HCP Terraform. The organization identifies the organization that owns the workspace. A workspace block can select a named workspace, while prefix-based configuration can associate CLI workspaces with HCP Terraform workspaces using a common prefix. Choose the mapping deliberately. An accidental organization or workspace selection can send a plan to the wrong state boundary. Initialize the directory after changing backend or cloud configuration so Terraform establishes the remote connection and downloads the required configuration metadata.

### Understand the run lifecycle

A CLI command such as terraform plan can queue a remote run. HCP Terraform prepares the configuration, evaluates variables and credentials in the workspace context, produces a plan, and makes run status and output available. A plan may require confirmation before apply depending on the command and workflow. An apply proceeds in the remote context when authorized and permitted by policies. The CLI can wait for remote execution and show progress, while the HCP Terraform UI provides run details and collaboration records. A successful local command launch is not the same as a successful infrastructure change.

### Keep state and variables aligned with the workspace

The remote workspace is the state boundary for the run. Workspace variables and variable sets can supply values or environment settings, and sensitive values should be stored through the platform’s protected mechanisms rather than committed to configuration. Ensure required variables exist in the selected workspace and that names and types align with configuration. Avoid duplicating a secret in a local tfvars file when the workspace should own it. The plan review must account for the actual variable values used in the remote environment.

### Distinguish remote execution from remote state alone

A remote backend can store state remotely while commands still execute on a local machine. HCP Terraform remote execution goes further by running Terraform in HCP Terraform’s execution environment. This distinction affects access to local files, credentials, provisioners, and network endpoints. A configuration that depends on a local-only file may fail remotely unless that file is included in the run package and supported by the workflow. Verify the execution mode and use the CLI-driven remote workflow documented for the workspace rather than inferring it from the presence of remote state.

### Review the plan before allowing apply

Remote execution centralizes the plan but does not make it automatically correct. Read additions, changes, deletions, replacements, and outputs before approving apply. Confirm the workspace, run source, configuration version, and variable context. If policy checks or approval rules apply, resolve their results through the expected process. Do not approve a run simply because it was created by a trusted CLI. A remote run is still an infrastructure change with a defined scope and impact.

### Use run history to coordinate work

Workspace run history gives team members a shared view of queued, planned, applied, and failed runs. It helps determine whether a colleague already has an active change and provides a place to inspect plan output. When a run is blocked or failed, check its status and messages before starting another run that could conflict. Workspace locking can prevent new runs during maintenance or incident response. Releasing a workspace lock should follow the team’s ownership process because another operator may rely on the lock.

### Diagnose remote-specific failures methodically

Remote runs can fail because of workspace variables, credentials, agent or network configuration, policy checks, missing files, provider initialization, or the infrastructure API itself. Start with the run’s status and logs, then verify the workspace selected by the CLI and the configuration version submitted. Compare local assumptions with the remote environment. Do not print secrets to debug a missing variable. Update the protected workspace configuration and create a new reviewed run. On the exam, identify where Terraform executes and what HCP Terraform contributes to a CLI-triggered workflow.

### Plan connectivity and execution needs

Some organizations need an execution environment with access to private network endpoints or internal package sources. Determine whether the standard hosted execution environment fits those needs or whether the organization has configured an agent-based execution option. This is an execution-context decision, not a change to the meaning of resource configuration. Check which workspaces can use the configured agent pool and ensure the runner can reach the required services. A command that works locally may fail remotely because route, filesystem, or credential assumptions differ.

## How it works in practice

The repository is associated with the platform organization and a production workspace. The engineer initializes, plans remotely, reviews the run in HCP Terraform, and applies only after approval.

```hcl
terraform {
  cloud {
    organization = "platform-team"
    workspaces {
      name = "payments-prod"
    }
  }
}
```

```bash
terraform init
terraform plan
# Review the remote run and its plan before applying.
terraform apply
```

In remote execution mode, HCP Terraform runs the operation in the workspace's remote environment. The CLI can queue a run and stream output, but the remote workspace supplies its configured variables, credentials, state, and execution settings. Confirm organization, project, workspace, and working directory before queuing. Remote state alone is different: local execution can use remote state while Terraform still runs on the operator's machine.

## Comparison

| Workflow | Where Terraform executes | State and collaboration |
|---|---|---|
| Local execution with remote state | Operator machine | Remote state storage; less centralized execution |
| HCP Terraform remote run | HCP Terraform execution environment | Workspace run history and shared controls |
| Local-only workflow | Operator machine | Local state and local process context |

### Worked diagnostic: wait for the remote run's final state

The engineer runs `terraform plan` from a directory connected to `payments-prod`. The CLI queues a remote run and streams a successful plan, but the HCP Terraform run page still shows an approval pending and no apply completion. Do not treat CLI submission or a clean plan as evidence that infrastructure changed. Confirm organization, workspace, working directory, and the plan's targeted account and addresses. Review the plan in the remote run, follow the configured approval path, and verify the final run status after authorization. If no run appears, inspect workspace connection and execution settings before changing credentials. The workspace's variables and credentials are part of the remote execution context; local shell values may not be the values the run uses.

:::predict The CLI streams a clean `payments-prod` plan, while the HCP Terraform run page shows approval pending. Can the engineer report that the apply succeeded?
No. A plan and queued remote run are not a completed apply. Verify the workspace and plan target, follow the configured approval path, and check the final run status before reporting infrastructure changes.
:::

:::warning Common pitfalls
- Confusing remote state storage with remote execution. Confirm the run workflow.
- Using the wrong organization or workspace name. Verify the target before initialization.
- Assuming a successful CLI submission means apply succeeded. Inspect final run status.
- Depending on local files or credentials that are unavailable remotely. Check the execution context.
- Approving a run without reviewing its plan and workspace variables. Treat it as a change.
:::

:::exam-lens Exam focus
- Identify the cloud configuration that connects CLI use to HCP Terraform.
- Describe where remote runs execute and how the workspace is selected.
- Distinguish remote execution from remote state storage.
- Explain how run history and plan review support collaboration.
:::

## Summary

- HCP Terraform can execute runs remotely in a selected workspace.
- Cloud configuration connects a local working directory to an organization and workspace.
- Remote execution and remote state storage are separate capabilities.
- Review run plans, variables, and final status in the workspace context.
- Use run history to connect approval and execution to the intended change.
