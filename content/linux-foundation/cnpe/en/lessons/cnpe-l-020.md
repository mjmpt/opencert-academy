---
id: cnpe-l-020
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-3.2
lang: en
title: Connect a developer portal to a governed provisioning workflow
summary: Use a catalog and software template to collect inputs, review output, and hand provisioning to an authorized
  system.
origin: ai-draft
sources:
- url: https://backstage.io/docs/features/software-templates/
  title: Backstage Software Templates
  checked: '2026-12-13'
  expect:
  - summary page where you can verify the inputs
  - Each execution of a template is treated as a unique task
- url: https://backstage.io/docs/features/software-catalog/descriptor-format/
  title: Descriptor Format of Catalog Entities (Backstage)
  checked: '2026-12-13'
  expect:
  - descriptor files that the software catalog can ingest natively
  - apiVersion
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
A health services company has a developer portal, but new application teams still open infrastructure tickets. The platform team wants a portal template that creates a repository, records ownership in the service catalog, and requests a Kubernetes environment. The change must preserve a review step, use the caller's authorized identity, and make failures visible to both the requester and platform support.
:::

## What you need to know

### The portal has separate responsibilities

A developer portal helps users discover approved paths and assemble requests with less friction. In Backstage, the software catalog describes entities such as components, APIs, teams, and resources. A catalog descriptor is YAML with an entity envelope including `apiVersion`, `kind`, `metadata`, and `spec`. The catalog can ingest descriptors, and the same entity structure is represented through its API. This gives the organization a place to record a component's owner, lifecycle, and relationships.

A software template scaffolds a component from a repository skeleton, substitutes user-provided values, and can publish the result to a source control host. The template is a workflow entry point, not an infrastructure control plane by itself. A portal can collect a project name and owner, but Kubernetes authorization must still be enforced by Kubernetes or the provisioning service. Hiding a dangerous field in the user interface is not a security boundary.

### Design a request with ownership and review

A template should ask only for inputs that the consumer can reasonably choose. Examples include a repository name, a short description, a system affiliation, and a workload tier from an approved list. Avoid asking a developer to type a namespace or cloud account if the platform should derive those values from identity and policy. Validate names and enumerations before performing side effects. Keep secrets out of form fields and repository metadata unless a dedicated secret-management workflow handles them.

Before execution, the template review page lets a user inspect submitted values. This is a useful human check, but it is not necessarily a change approval. If production resources require approval, add a distinct approval mechanism that records the approver and exact request revision. A requester reviewing their own inputs cannot substitute for an independent approval rule.

The catalog and provisioning API should have a clear relationship. The catalog describes ownership and discoverability. A provisioning workflow creates or configures resources. Once a repository is published, a descriptor can be committed with it so the catalog learns the component through its configured ingestion path. For infrastructure, the template can create a pull request, submit a request object, or call a narrowly scoped service. The handoff should preserve an audit trail and a correlation identifier so support can connect portal task, source change, API request, and resulting resources.

### Keep credentials and permissions at the boundary

A portal backend may have credentials that are more privileged than the user. If it uses those credentials for every request without checking the caller, a compromised or misconfigured template can become a privilege escalation path. Prefer delegated identity or a provisioning API that validates the user's identity and policy. Where a service account is required, scope it to a specific operation and resource boundary. Separate repository publishing permissions from cluster provisioning permissions when their responsibilities differ.

A template author should also account for partial failure. Repository creation may succeed while a later provisioning step fails. A useful workflow reports the completed step, preserves logs, and gives support a safe retry or compensation path. Blindly rerunning a template can create duplicate repositories or duplicate cloud resources. Each run should have a unique task identity, and actions should be idempotent or check for existing results before creating new ones.

### Decide which system owns each record

Use source control for changes that benefit from diff review and rollback. Use a Kubernetes API object for a persistent desired state that a controller reconciles. Use the catalog for ownership and discovery. Use the portal task record for execution status. These records can link to each other without collapsing into one system. Clear ownership prevents a portal task from being mistaken for the current desired state after the task completes.

| Record or component | Primary purpose | Example owner |
|---|---|---|
| Catalog descriptor | Component identity and ownership | Application team, validated by catalog policy |
| Software template | Reusable scaffolding workflow | Platform engineering |
| Pull request | Reviewable source change | Repository maintainers |
| Provisioning API object | Desired infrastructure request | Requester with controller-managed status |
| Portal task | Run log and user-visible result | Portal service |

## How it works in practice

For the health company, a template asks for a component name, owner group, and service tier. It uses a fixed repository skeleton containing a `catalog-info.yaml` descriptor. The descriptor identifies the entity kind and metadata, including a stable name, while its specification records the owner and component type. The template publishes the repository and returns its URL. The portal then provides a separate environment request action that submits a `WorkspaceRequest` to the platform API.

A safe sequence is as follows. The user selects an approved template. The portal verifies that the user's identity is associated with the submitted owner group. The user reviews the normalized values. The workflow creates the repository or a pull request, depending on organizational policy. It submits a request to the provisioning service using a token limited to that action. The service checks identity, quota, and environment policy before writing a Kubernetes request object. A controller reconciles that object and updates its status. The portal task links to the repository, API request, and final status.

Do not put a long-lived cluster administrator credential in a template definition. The template may contain action definitions, but the backend should apply a permission policy to parameters, steps, and actions. Validate values again at the provisioning boundary because a direct API caller can bypass the portal. Likewise, a Git repository may be edited outside the portal, so catalog ingestion and policy checks must handle changes from their actual source.

During a rollout, test a failed run deliberately in a nonproduction environment. Confirm that the user sees which step failed, the logs omit secrets, and the next step did not run if it depends on the failed action. Confirm that cancellation is handled only where the current action supports it. Then retry with the same request identity and verify that the workflow detects prior output rather than creating duplicate resources. Retain the task identifier in the support ticket or change record.

For production, add an approval gate before the provisioning API accepts a high-impact request. Bind approval to the exact normalized inputs, not merely to a mutable form session. If values change, require a new review. When an API request is accepted, return an identifier and an explicit pending state. The portal should display that state rather than claiming success before the controller reports readiness. Timeouts should produce an actionable “still processing” or failure result, not an assumed successful environment.

### Diagnostic follow-up: report the actual workflow state

The portal task creates a repository, submits a `WorkspaceRequest`, and then times out while the controller is still reconciling. The API returned an identifier and Pending state. The portal should display that state and link the repository and request record, not claim that the environment is ready. Support can use the identifier to inspect controller status and the latest condition. If the task failed before submission, inspect the failed action and its dependencies; do not assume the API request exists.

If the controller reports Failed, capture the reason without exposing credentials. Verify the owner group, quota, environment policy, and exact normalized request inputs that were approved. If the user changed values after approval, repeat validation and approval. Retry only after determining whether prior output exists, so the workflow does not create duplicate resources. Confirm that the retry uses the same request identity or a documented new revision and that the controller recognizes existing output.

Test cancellation and failure in nonproduction. Confirm that dependent actions stop when an earlier action fails, logs omit secrets, and cancellation is attempted only for actions that support it. Record task ID, request ID, repository URL, source revision, status, and owner in the support ticket. A timeout means the result is unknown until state is checked; it does not mean success or failure by itself.

:::predict The portal times out after the API returns a request ID and Pending state. What should it show, and what should support inspect before retrying?
Show an explicit pending or still-processing state with the request ID. Support should inspect the controller condition, prior output, exact approved inputs, and task status before retrying to avoid duplicate resources or an unapproved changed request.
:::

:::warning Common pitfalls
- **Treating the portal review page as approval.** Add a separate authorization or approval control for consequential changes.
- **Trusting UI validation alone.** Enforce the same constraints at the provisioning API and Kubernetes boundaries.
- **Reusing one broad credential.** Scope credentials by action and separate repository and cluster responsibilities.
- **Calling a completed task the source of truth.** Link it to the persistent desired-state object and its current status.
- **Ignoring partial completion.** Record completed steps and make retry behavior safe.
- **Putting secrets in catalog metadata.** Store references to managed secrets only when necessary, not secret values.
:::

:::exam-lens Exam focus
- Distinguish catalog metadata, template execution, source review, and infrastructure desired state.
- Choose an appropriate system for ownership discovery versus resource reconciliation.
- Identify where caller identity and authorization must be enforced.
- Explain how review, task status, and idempotent retry improve self-service operations.
:::

## Summary

- A developer portal makes approved workflows discoverable and collects bounded inputs.
- Catalog descriptors describe software entities and ownership; they do not provision infrastructure alone.
- A template can scaffold and publish code, then hand provisioning to an authorized API.
- Enforce identity, validation, and permissions beyond the browser form.
- Link task records, source changes, API requests, and resulting status for support and audit.
