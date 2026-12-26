---
id: pcd-l-1.1f
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.1]
lang: en
title: "Orchestrate multi-step services with Workflows"
summary: "Use a managed workflow for explicit service calls, branching, retries, and long-running business processes."
origin: ai-draft
sources:
  - url: https://cloud.google.com/workflows/docs/overview
    title: "Workflows overview"
    checked: 2026-12-19
    expect: ["fully managed orchestration platform", "a series of steps"]
  - url: https://cloud.google.com/workflows/docs/http-requests
    title: "Make HTTP requests from Workflows"
    checked: 2026-12-19
    expect: ["HTTP request", "authentication"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A commercial property service processes a signed lease through several systems. It writes the document to storage, requests a fraud review, updates a tenant record, and sends a confirmation. A single Cloud Run handler makes every call synchronously, so a temporary failure forces the user to retry the whole workflow. The architecture team wants each step, retry policy, and execution state to be visible.
:::

## What you need to know

### Workflows coordinates service calls as a stateful execution

Google Cloud Workflows is a managed orchestration service that executes a series of steps. A workflow can call Google Cloud services and HTTP endpoints, branch based on results, and handle errors. The workflow definition records control flow so operators can inspect the execution rather than infer it from a long-running application process.

Use Workflows when a business process has clear steps and needs coordination across services. It is not a replacement for a high-throughput message bus or a compute runtime for heavy data processing. Keep large files in object storage and pass references between steps. Keep intensive processing in a service or job and let the workflow coordinate it.

Each step should have a defined input, output, timeout, and failure behavior. A retry should match the operation's idempotency. A read may be safe to repeat, while a payment or record creation needs an idempotency key or a status check. Catching an error and continuing should be an explicit business decision, not a way to make the workflow appear successful.

### Use an event or schedule to start the process

Workflows can be started by a direct API call, Cloud Scheduler, Eventarc, or another supported trigger integration. Choose the trigger from the event contract. A user-facing synchronous request may be better served by an API that returns an execution ID quickly. A recurring reconciliation can start from Cloud Scheduler. An object change or message may start an event-driven flow.

Cloud Scheduler is a managed scheduler for recurring jobs. It can invoke a supported target on a schedule. Workflows handles orchestration after the start. Scheduler is not a substitute for a multi-step workflow, and a workflow is not a cron expression manager for many unrelated recurring jobs. Use each service for its boundary.

### Workflow identity and service identity need least privilege

The identity that executes a workflow needs permissions to call its target services. For HTTP calls to Google Cloud services, configure authentication according to the target API and grant only the needed roles. The target Cloud Run service may require an invoker identity. The runtime identity used by the target service accesses its own datastore and secrets.

Do not pass secret values through workflow arguments or logs. Use Secret Manager or another approved mechanism. Workflow execution inputs and outputs may be visible to authorized operators, so avoid including personal data beyond what the process needs. Use execution logs and status to diagnose failures while keeping sensitive payloads protected.

| Need | Workflows | Cloud Scheduler | Pub/Sub |
|---|---|---|---|
| Coordinate ordered steps and branches | Primary fit | Not its role | Consumer code required |
| Start work on recurring time | Can be target | Primary fit | Not a timer service |
| Buffer independent events | Not a message queue | Not a message queue | Primary fit |
| Persist execution state | Workflow execution history | Job invocation status | Subscription delivery state |

## How it works in practice

The lease process begins when the API records a new signed lease and starts a workflow execution with the lease ID. The workflow calls the fraud review service, checks its result, updates the tenant record, and sends a confirmation. The document remains in Cloud Storage and the workflow passes only its object reference. The workflow identity can invoke the review and tenant services but cannot administer the project.

```yaml
main:
  params: [input]
  steps:
    - review:
        call: http.post
        args:
          url: ${input.review_url}
          auth:
            type: OIDC
          body:
            lease_id: ${input.lease_id}
        result: review_result
    - decide:
        switch:
          - condition: ${review_result.body.approved == true}
            next: update_tenant
        next: stop_for_review
    - update_tenant:
        return: "approved"
    - stop_for_review:
        return: "manual_review"
```

The YAML illustrates orchestration structure only. The actual workflow uses the correct service URLs, authentication audience, error handling, and idempotency keys. The team tests each branch with controlled responses and verifies that a duplicate start does not create duplicate lease effects.

If the fraud service times out, the workflow uses a bounded retry for an idempotent review request. If the tenant update commits but the response is lost, the workflow checks status using the lease ID before repeating. The operator can inspect the execution step that failed and resume or restart according to the business process.

Workflows also provides an execution history that helps an operator identify the step and response that failed. This history is useful only when steps have understandable names and inputs are traceable to a business record. Avoid passing an entire customer object through every step. Prefer an identifier and retrieve the minimum authorized fields when needed. This reduces payload size and limits sensitive data in execution records. Set timeouts deliberately so an external endpoint cannot leave a workflow waiting longer than the business process allows.

The team defines a compensation action for each step with a side effect. If a confirmation message is sent after the tenant record is updated, the workflow should not send it again when a later analytics call fails. Some processes are naturally forward-only and require a manual review instead of automatic rollback. Document those choices in the workflow definition and runbook. A process should report an incomplete state clearly rather than returning success after a failed critical action.

:::warning Common pitfalls
- **Putting heavy compute in a workflow step.** Call a service or job and orchestrate its result.
- **Retrying every operation without considering side effects.** Use idempotency or status checks.
- **Using Scheduler to express a multi-step process.** Schedule a workflow, then coordinate steps in Workflows.
- **Giving the workflow project-wide permissions.** Scope its identity to target operations.
- **Logging sensitive data in execution arguments.** Pass identifiers and protected references.
- **Treating a failed step as a successful business outcome.** Define explicit compensation and manual review paths.
:::

:::exam-lens Exam focus
- Select Workflows for managed multi-step orchestration.
- Distinguish Workflows from Scheduler and Pub/Sub.
- Configure authenticated HTTP calls and least-privilege workflow identity.
- Make retries safe for operations with side effects.
- Use execution history to diagnose and resume business processes.
:::

:::predict The incident ticket reports: A nightly provisioning flow creates a project, applies a policy, and sends an approval request. The run failed after the policy call timed out, but the target system shows the policy may have been applied. Which evidence-led interpretation and next administrative action best separates the competing causes while limiting operational risk?
The timeout leaves the policy outcome uncertain, so inspect the workflow step, request ID, audit record, and actual target state before replaying it. Add a state check and supported stable operation key, then test partial failure and retry in nonproduction; classify the run as applied, not started, or uncertain.
:::

## Case evidence and resolution

Workflows provides an execution record for a defined sequence, but a timeout does not prove that the called service made no change. The operator inspects the execution step, request identifier, target resource state, and retry behavior before replaying. If the operation is safe to repeat, a retry can recover. If it is not, the workflow should query or reconcile state before issuing the action again.

A competing explanation is that the workflow identity lost permission. The team checks the actual error class and audit record rather than inferring authorization failure from a timeout. It verifies that the workflow service account has only the required permissions on the target APIs. The resolution adds an explicit state check and a stable operation key where the target API supports it, then tests both success and partial failure in a nonproduction environment. The schedule or event trigger starts work; it does not replace execution-state handling. The runbook records how an operator distinguishes not-started, applied, and uncertain outcomes.

## Summary

- Workflows executes a visible series of steps across services.
- Scheduler starts recurring work, while Workflows coordinates process logic.
- Pub/Sub buffers and distributes events rather than managing business branches.
- Workflow calls need scoped identity, deadlines, and safe retry behavior.
- Pass stable identifiers and object references instead of large or sensitive payloads.
