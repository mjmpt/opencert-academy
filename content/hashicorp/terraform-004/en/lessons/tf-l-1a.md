---
id: tf-l-1a
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-1a
lang: en
title: Infrastructure as code as a managed change record
summary: Treat infrastructure as code as the reviewed record of desired state and
  change intent.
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
A regional services firm manages virtual networks, DNS zones, and monitoring across two cloud accounts. An engineer changed a console setting during an outage, but the next deployment removed it because the repository never recorded the change. The platform lead wants a reviewable description of the desired infrastructure and a repeatable path from proposal to approved change.
:::

## What you need to know

### The working model

Infrastructure as code (IaC) stores infrastructure intent as machine-readable configuration. Terraform reads configuration, compares it with recorded state and provider observations, then proposes actions to reach the declared result. The configuration is a durable artifact: it can be reviewed, versioned, tested, and applied again. The same file can describe a virtual network, a DNS record, and a monitoring object when providers expose those resource types. IaC does not mean every operation is automatically safe. A plan can still replace a critical object, and an operator must inspect that consequence before applying.

### Operational decision points

For the audit, compare repository history with remote values and identify changes made outside Terraform. A plan refreshes provider-visible attributes before proposing actions, but it is not a full inventory of every property in the service. Some APIs omit fields, normalize values, or expose computed values that configuration cannot set. Treat a difference as a question to investigate: was it an intentional console repair, a provider normalization, or an unapproved change? Record the resolution in code so the next run does not restore an obsolete value. Keep state protected because it maps Terraform addresses to remote identifiers and may contain sensitive attributes. An IaC workflow is only dependable when configuration, state, credentials, and review procedures all have clear owners.
### Reading a proposed change

Suppose the network ticket asks for a smaller subnet. First identify every consumer of the current range. A route table, peering connection, firewall rule, or private endpoint may encode assumptions about that range. Terraform can order resources when one references another, but it does not understand an organization’s undocumented network plan. The reviewer must compare the requested value with the surrounding architecture. Read the plan’s action symbols and inspect attributes on replacement actions. A replacement can be more disruptive than an in-place update even when the new value appears harmless. If an address range cannot change safely, the correct decision may be to reject the request and propose a migration with staged resources.

Do not treat the plan as a permanent guarantee about remote state. A saved plan is tied to the configuration and state snapshot used to create it. Another operator can change an object after review, or a provider can return different information on a later refresh. Apply through the expected workflow and pay attention to errors. If the run reports a stale plan, regenerate it and obtain review for the new actions. A useful audit record links the request, source change, plan approval, and apply result. This lets a later operator distinguish a deliberate configuration update from an emergency console repair.

The state file deserves protection because it can contain values that are not suitable for broad repository access. Use a backend and access policy appropriate to the team. Avoid sending state through tickets or storing it beside example configuration. A developer can learn the HCL pattern without receiving production state. Separate environments where access boundaries or lifecycle ownership differ, and verify that the directory points to the intended workspace or backend before any operation.

### How this pattern affects the team

A declarative description says what should exist. An imperative script often lists commands to run. Terraform configuration is declarative, while its providers perform API operations in the order needed to satisfy dependencies. Teams can use scripts around Terraform for tasks such as packaging, but scripts alone usually need custom logic for retries, current values, partial failure, and detecting prior creation. Terraform handles many of these lifecycle concerns through its graph and state model.

### Comparison

| Approach | What it records | Main operational effect |
|---|---|---|
| Console-only change | Often only remote state | Difficult to review and reproduce |
| Imperative script | Ordered commands | Script must manage retries and prior results |
| Terraform configuration | Desired objects and relationships | Plan can expose differences before apply |

## How it works in practice

The team models the network as a resource and publishes selected values as outputs. A code review can see the desired CIDR, tags, and environment input before any API call. A saved plan then records the proposed actions for approval. After apply, state associates configuration addresses with real objects. Later plans compare declared intent with state and refresh information from the provider. This makes an out-of-band console change visible as drift, though detection depends on the provider exposing the changed field.

Treat the repository revision as part of the change evidence. For an update to a shared network, compare the proposed address and security-rule changes with the ticket, then inspect every dependent resource in the plan. A clean diff only establishes what changed in source; it does not establish what the provider will do. If the plan proposes replacement, identify the affected service window and data-retention consequence before approval. The decision record should point to the exact commit and plan reviewed.

When reconciling an emergency edit, use refresh-only planning to record the observed remote change, then make the intended configuration change separately. Do not treat refresh-only as a way to restore desired configuration: it updates state and root outputs to match external changes. A later normal plan reveals whether source now describes that reality. Keep the incident record tied to both plans so the reviewer can distinguish observation from remediation.

### Change record checklist

A useful handoff names the specific drift, the resource address, and the planned action. For a resource that changed outside Terraform, compare its refreshed attributes with the HCL and decide whether the edit was intentional. If retained, codify it; if temporary, plan a deliberate reversal. This avoids silently accepting console state or having a later run undo an emergency fix.


### Diagnostic review

### Worked diagnostic: a reviewed subnet plan no longer matches the request

A network change ticket asks to add a subnet for a test workload. The saved plan created yesterday proposes replacing the shared production subnet instead. The configuration diff is small, but the plan includes a replacement and a route-table update. The ticket mentions neither action. The plan was generated against a workspace and state snapshot, so its actions must be compared with the current request and target before anyone approves it. A small HCL diff does not establish a small provider change.

Pause the apply and record the commit, workspace, backend identity, variable inputs, plan timestamp, resource addresses, and replacement attributes. Confirm the selected CIDR against the network allocation record and inspect references to the existing subnet. Determine whether the replacement is a genuine consequence of the requested value, an input mismatch, or a stale state/plan context. If the context is wrong, correct it and produce a new plan. If the requested address cannot change in place, treat it as a migration request and identify dependent routes, peers, and service windows. Do not use a targeted apply to conceal unrelated operations.

The reviewer should approve only a plan that corresponds to the intended environment and shows the agreed action. After the approved apply, verify the subnet and its dependent routing through provider read-only inspection, then record the resulting plan or state evidence with the ticket. This creates a link from intent to effect and makes a later console edit distinguishable from the approved change.
:::predict A test-subnet ticket is paired with a plan that replaces a shared production subnet and changes a route table. What should the reviewer verify before any apply?
Hold approval. Confirm workspace, backend, inputs, CIDR allocation, resource references, and why replacement is proposed. Regenerate and review a plan that matches the requested target and scope.
:::

:::warning Common pitfalls
- **Treating a plan as approval.** A plan is evidence for review, not an approval policy by itself.
- **Assuming every remote field is observable.** Confirm provider refresh behavior for the field in question.
- **Editing production only in a console.** Record the intended value in configuration and review the resulting plan.
- **Committing credentials with HCL.** Use the provider’s documented external credential mechanism.
:::

:::exam-lens Exam focus
- Explain how configuration, state, and provider observations relate.
- Identify the declarative intent in an HCL resource block.
- Describe why plans expose proposed changes before apply.
:::

## Summary

- Terraform configuration records desired infrastructure and relationships in reviewable files.
- A plan shows proposed differences before Terraform sends changes to providers.
- State links configuration addresses to remote objects and must be protected.
- Review ownership, inputs, and provider behavior before approving an apply.
