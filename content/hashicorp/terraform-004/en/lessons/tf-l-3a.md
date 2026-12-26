---
id: tf-l-3a
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-3a
lang: en
title: Follow the Terraform core workflow from change to review
summary: Follow the Terraform core workflow from change to review.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/intro/core-workflow
  title: Overview of the core Terraform workflow
  checked: '2026-12-12'
  expect:
  - core Terraform workflow
- url: https://developer.hashicorp.com/terraform/cli/init
  title: Initialize the Terraform working directory
  checked: '2026-12-12'
  expect:
  - downloading and installing provider plugins
  - downloading modules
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
A network operations team must add a private subnet for a service migration. The ticket requires a peer-reviewed preview and a recorded apply result. The operator needs to distinguish authoring, initialization, validation, planning, and applying so that a successful command is not mistaken for proof that the change is safe or complete.
:::

## What you need to know

### The workflow moves from intent to controlled action

Terraform's core workflow begins when an operator writes or changes configuration describing the desired infrastructure. The configuration is declarative: it describes resources and relationships, while Terraform determines the operations needed to move managed objects toward that description. The code review asks whether that intent matches the ticket, policy, and environment. A syntactically valid edit can still request the wrong CIDR, region, account, or lifecycle behavior.

Initialization prepares the working directory. Terraform reads required provider and module declarations, installs dependencies, and configures the backend connection. It does not create the subnet. Validation checks whether configuration is syntactically valid and internally consistent using the available provider and module schemas. It does not compare the desired subnet with current cloud resources. Those commands address different questions and are not substitutes for one another.

Planning is the stage that evaluates configuration against the selected state and provider information to produce proposed actions. The plan can show additions, updates, replacements, or deletions. Reviewers compare those actions with the requested migration and look for indirect consequences, including route table changes or replacement of a shared network object. Applying carries out an approved set of changes. Afterward, operators verify the service outcome because a successful Terraform operation does not guarantee application connectivity or correct traffic flow.

### Inputs and execution context affect every conclusion

The same configuration may lead to different results with different variable values, workspace, backend, provider identity, or Terraform version. Record the revision and relevant inputs with the plan. A plan generated for a test account or a prior commit is not evidence for the current production change. Backend selection matters because it determines which state is compared with the configuration. Provider identity matters because the API view and permissions depend on it.

The command sequence is therefore a reasoning sequence, not merely a list of shell commands. Each step should answer a question before the operator proceeds. If initialization fails, do not interpret a later validation attempt as meaningful. If validation fails, repair the configuration or dependency mismatch. If planning proposes unexpected replacement, pause to understand why. The ability to stop between stages is a safety control, especially when shared networks support multiple teams.

### Apply and verification are separate responsibilities

A plan is a proposal, not authorization. Human review, policy controls, or an approved automation gate supply authorization. For high-impact environments, teams may save a plan artifact and apply that exact artifact after approval, following their workflow's safeguards. If configuration or inputs change after review, generate a new plan. A stale approval cannot cover materially different actions.

After apply, check both Terraform's result and the service-level objective. For a subnet migration, inspect the resulting network object, route associations, security controls, and connectivity tests that the team uses. When apply reports partial failure, do not assume nothing happened or rerun blindly. Compare the latest state and cloud reality, then build a fresh plan. Record which actions completed and which require remediation.

## How it works in practice

The network engineer defines a new subnet within the existing virtual network. The following HCL uses AWS resources as an example; a real change must satisfy the team's address plan and the installed provider schema. The chosen CIDR must not overlap existing allocations. The example uses a variable for the network ID so the review can verify the exact environment-specific value.

```hcl
variable "vpc_id" {
  type = string
}

resource "aws_subnet" "service_private" {
  vpc_id                  = var.vpc_id
  cidr_block              = "10.42.16.0/24"
  availability_zone       = "us-west-2a"
  map_public_ip_on_launch = false

  tags = {
    Name        = "service-private"
    Environment = "production"
  }
}
```

The operator checks the ticket's requested range against the network allocation record and confirms that the selected availability zone is available for this account. The team initializes the directory and reviews any provider lock file changes. It runs formatting checks and validation, then creates a plan with the intended backend, workspace, and variable values. The plan reviewer checks that Terraform will add the intended subnet and does not replace the VPC or alter unrelated routes. The owner records the plan artifact or output with the commit and input context.

After approval, the authorized operator applies according to the team's standard process. The operator reads the result carefully and checks the subnet in the target account. A connectivity check then verifies that the application path behaves as expected. If the apply exits unexpectedly, the team checks state and remote inventory before retrying. This sequence closes the ticket with evidence of intent, proposed actions, authorization, execution, and outcome rather than a single green command.

| Stage | Primary question | Useful evidence | Does not establish |
|---|---|---|---|
| Edit and review | Does the code express the ticket accurately? | Diff, objective, policy review | That dependencies are available |
| Initialize | Are providers, modules, and backend prepared? | Initialization output and lock file | That configuration is valid |
| Validate | Is configuration structurally consistent? | Validation result | Remote feasibility or action list |
| Plan | What would Terraform change in this context? | Plan with revision and inputs | Approval to make those changes |
| Apply and verify | Did the approved operation complete and meet service needs? | Apply result plus operational checks | Permanent health after the change |


### Diagnostic review

### Worked diagnostic: a plan was reviewed but a different revision was applied

A change record contains an approved plan for commit `6c8120a`. The deployment log shows that `terraform apply` ran from commit `6c8120b`, which includes an additional variable change. The apply completed, but the service now has a larger instance count than the approved request. The workflow crossed the review boundary: the executed configuration and inputs do not match the evidence that received approval. Success status does not retroactively approve that difference.

Preserve both commits, the reviewed plan artifact and its digest, the run log, workspace, backend, variable-file identity, and resulting state attributes. Check whether the apply was an interactive fresh plan or a saved-plan operation. Identify exactly which operations completed and verify the remote instance count using read-only tooling. Do not rerun apply or manually reduce capacity until the actual state and approved intent are reconciled. The change owner should decide whether a corrective plan is needed; generate it from the current state and the intended revision, then obtain review for the new actions.

Repair the pipeline so the plan and apply jobs use the same immutable revision and variable inputs, and the apply job consumes the exact approved plan artifact when that is the workflow. Make the commit and artifact identifiers visible in logs. A new source commit requires a new plan and review. Keep initialization, formatting, validation, planning, and applying as distinct steps so a successful earlier gate is not mistaken for authorization of later operations.
:::predict Evidence: approval is for commit `6c8120a`, but the completed apply ran from `6c8120b` with an extra variable change. What should be verified before any corrective action?
Preserve both revisions, the approved plan, run context, and resulting state. Determine which operations completed, compare them with approved intent, then create and review a fresh corrective plan from current state.
:::
:::warning Common pitfalls
- **Treating a successful validation as deployment approval.** Generate and review a plan in the correct backend and identity context.
- **Planning with different inputs from the approved change.** Record revision, variables, workspace, and provider identity alongside review evidence.
- **Ignoring deletions or replacements in a mostly additive plan.** Inspect every action, including dependencies outside the resource named in the ticket.
- **Applying after the source changed.** Re-plan and obtain fresh review when configuration or material inputs differ.
- **Assuming successful apply means the service works.** Check the resulting network and application connectivity using operational tests.
:::

:::exam-lens Exam focus
- Order authoring, initialization, validation, planning, review, and apply by their purpose.
- Distinguish structural checks from proposed remote actions.
- Read plan actions for additions, changes, replacements, and deletions.
- Identify workspace, backend, variables, and provider identity as plan context.
- Explain why post-apply operational verification remains necessary.

The operator also records the exact variable source and workspace in the ticket. Reviewers can then distinguish a change to the network design from a run that accidentally selected another environment.
:::

## Summary

- Configuration expresses desired infrastructure and must match the change request.
- Initialization prepares dependencies and backend access before later work.
- Validation checks structure; planning evaluates proposed changes against state.
- A plan provides review evidence but does not itself authorize apply.
- Apply can have partial effects, so diagnose before retrying.
- Verify service behavior after Terraform reports its operation complete.
