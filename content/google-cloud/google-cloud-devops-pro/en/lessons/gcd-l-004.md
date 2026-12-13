---
id: gcd-l-004
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.2
lang: en
title: Review infrastructure changes as code
summary: Use versioned configuration, state, and plans to make cloud infrastructure changes traceable and repeatable.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/docs/terraform/iac-overview?hl=en
  title: Infrastructure as Code on Google Cloud
  checked: '2026-12-13'
  expect:
  - IaC lets you define your infrastructure with configuration files
  - single source of truth for your cloud infrastructure
- url: https://docs.cloud.google.com/architecture/framework/operational-excellence/automate-and-manage-change
  title: Automate and manage change
  checked: '2026-12-13'
  expect:
  - Implementing infrastructure as code (IaC)
  - track changes, and identify when changes were made and by whom
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A regional health analytics provider runs a patient scheduling service in three Google Cloud projects. A production firewall rule was changed in the console during an incident, and the staging environment no longer matches production. The platform lead wants infrastructure changes reviewed, repeatable, and traceable to a ticket before a change reaches production.

## What you need to know

### Desired state and managed change

Infrastructure as code (IaC) describes cloud resources in files that can be reviewed and versioned. A declarative configuration describes the intended end state. A tool such as Terraform compares that intent with its managed state and the provider's view of remote resources, then proposes operations. This is different from a runbook that lists imperative commands. The configuration becomes part of the change record, while execution still requires suitable identity, review, and validation.

The key operational benefit is repeatability. If the same reviewed configuration and inputs are used in equivalent environments, the team can provision a consistent baseline. It does not mean every environment should be identical. Region, project, data residency, or workload size may differ through explicit inputs. Keep those differences visible and validated. Avoid hidden console-only settings because a later deployment can overwrite a value that the repository does not express.

Version control adds history and collaboration. A pull request can show which resource properties changed, who proposed them, and which reviewers approved the revision. Automated checks can validate syntax, policy, and tests before an operator applies a change. These controls reduce accidental edits, but they do not prove a plan is safe. Reviewers still need to understand replacement behavior, dependencies, access scope, and service impact.

### State, drift, and ownership

Terraform state maps configuration addresses to remote resources and stores observed attributes needed for future operations. Treat it as operational data with access controls. Do not copy production state into a broad source repository or a ticket. A refreshed plan can surface differences between configuration and what the provider reports, but provider coverage varies. An absent difference does not prove that no console edit occurred.

Set one clear owner for each resource lifecycle. If Terraform, a Kubernetes controller, a console operator, and a second IaC tool all try to manage the same field, they can continually undo each other's work. Choose a single authority for a resource or split ownership at a well-defined boundary. Record exceptions and emergency changes in the normal source of truth as soon as the incident allows.

### Separate validation from approval

A safe pipeline can run formatting, initialization, validation, policy checks, and a plan on a proposed revision. The plan is evidence for an approval decision. It is not approval by itself, and an approval should apply to the exact configuration, input values, target project, and plan that were reviewed. If any of those change, regenerate the evidence and review again.

Use a low-risk project for tests that create or modify resources. Make test identities least-privileged and keep production credentials out of build logs. For production, require explicit environment selection and a human or policy gate for changes with broad impact. The goal is to automate predictable work while preserving a deliberate decision point for consequential change.

### Choosing a management approach

Google Cloud documents several IaC and automation choices. Terraform is a common option for describing and managing Google Cloud resources. Infrastructure Manager automates Terraform deployments as a managed service. Other tools fit different workflows, such as Kubernetes-oriented resource management or configuration management. Select based on ownership model, supported resources, state handling, and required change controls. Do not select solely because a tool can issue API calls.

| Approach | What it provides | Useful when | Operational check |
|---|---|---|---|
| Console changes | Direct interactive edits | Investigation or a tightly controlled one-off | Record and reconcile the change into code |
| Scripts | Ordered commands and custom logic | A narrow task with explicit preconditions | Handle retries, partial failure, and idempotency |
| Terraform configuration | Declarative resources and a plan workflow | Shared infrastructure lifecycle | Protect state and review proposed actions |
| Infrastructure Manager | Managed execution of Terraform configurations | Repeatable Google Cloud deployments | Inspect revisions, inputs, and preview output |

## How it works in practice

A team receives a ticket to add a private subnet for a reporting service. The engineer changes a reusable Terraform module and supplies project and region inputs through the environment configuration. A simplified resource might look like this:

```hcl
resource "google_compute_subnetwork" "reports" {
  name          = "reports-private"
  ip_cidr_range = var.reports_cidr
  region        = var.region
  network       = google_compute_network.shared.id
  private_ip_google_access = true
}
```

The pull request includes a description of the address range, affected project, dependent routes, and rollback plan. Continuous integration runs static checks and creates a plan using a read-capable identity. The reviewer checks that the plan adds the intended subnet and does not replace the shared network or broaden unrelated firewall rules. A separate protected deployment identity performs the approved change.

For an emergency console edit, the operator records the resource, field, reason, and time in the incident ticket. After service is stable, the team compares the remote value with the declared configuration. If the emergency value is now the desired standard, the engineer updates code and reviews the resulting plan. If it was temporary, the team plans a controlled restoration. Leaving unexplained drift creates uncertainty for the next incident and for future automation.

A useful change record ties together the original ticket, source revision, automated checks, exact plan, approval, execution identity, and outcome. Keep secrets out of the source diff and logs. Inputs that vary between environments should be explicit, reviewed, and constrained to approved values. A reviewer should be able to answer what changes, where it changes, and which authority is making it happen without relying on an engineer's local shell history. Keep a documented threshold for changes that need additional review, such as organization-wide IAM, shared network routes, or deletion of durable storage. The threshold should reflect service impact and blast radius, not just the number of lines in a diff. Small changes can have a large effect when they alter a shared default.

## Common pitfalls

- **Treating a clean source diff as proof of safety.** Read the planned actions and affected dependencies as well as the code.
- **Applying a plan after its inputs changed.** Recreate and review the plan for the exact revision and target.
- **Allowing two controllers to own the same field.** Assign an authoritative owner or split resource boundaries.
- **Putting credentials in variables committed to Git.** Use an approved secret and identity mechanism, and keep logs from exposing values.
- **Accepting emergency drift indefinitely.** Reconcile the intended outcome into code after incident response.

## Exam focus

- Explain how declarative configuration records desired infrastructure state.
- Choose version control and automated validation to make changes traceable.
- Distinguish a generated plan from an approval or guarantee of safety.
- Identify state, drift, and resource ownership as operational concerns.

## Summary

- IaC describes infrastructure in reviewable, reusable configuration.
- State and provider observations support planning, but may not expose every remote field.
- A plan informs a decision and must match the reviewed revision and inputs.
- Assign one clear lifecycle owner to each managed resource boundary.
- Reconcile emergency changes into the maintained source of truth.
