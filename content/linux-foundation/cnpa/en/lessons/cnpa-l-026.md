---
id: cnpa-l-026
exam: cnpa
objective_ids:
- cnpa-5.4
lang: en
title: Guardrails for AI and ML in platform automation
summary: Apply AI and ML where they assist platform work, while preserving scoped access, deterministic policy gates,
  traceability, and human review for consequential changes.
origin: ai-draft
sources:
- url: https://backstage.io/docs/ai/
  title: AI in Backstage (Backstage)
  checked: '2026-12-13'
  expect:
  - AI coding assistants
  - Software Catalog can model AI-related resources
  - MCP Actions Backend
- url: https://kubernetes.io/docs/concepts/architecture/controller/
  title: Controllers (Kubernetes)
  checked: '2026-12-13'
  expect:
  - controllers are control loops
  - desired state
- url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-service-account/
  title: Configure Service Accounts for Pods (Kubernetes)
  checked: '2026-12-13'
  expect:
  - level of access depends on the authorization plugin and policy
  - 'automountServiceAccountToken: False'
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPA curriculum, unversioned
---

:::brief Scenario
A software company uses a developer portal to create preview environments and inspect service health. The platform team is evaluating an AI assistant that can summarize alerts and prepare environment requests. A pilot assistant also proposes changes to production configuration, so the security lead asks how the team will limit its authority and make every action reviewable.
:::

## What you need to know

### Separate assistance from execution

AI and machine learning can support platform work in several ways. A model can summarize a long incident timeline, classify a request, suggest a template, or draft a configuration change. A workflow engine or controller can perform repeatable actions against defined inputs. These are different capabilities. A generated suggestion is not proof that the suggestion is correct, and a model's confidence does not establish that an operation is authorized.

Use AI where language or pattern recognition helps a person navigate information. Use deterministic automation where the task has explicit inputs, policy, and expected results. A model may help a developer find the correct platform service, but a policy engine should decide whether the requester may create a production namespace. A model may draft a pull request, but the normal checks and approval process should still evaluate the change.

This separation makes failures easier to investigate. Operators can distinguish a poor recommendation from bad input or an authorization failure.

### Give each actor an identity and bounded access

An AI assistant acting through tools becomes an operational actor. Attribute requests to a distinct machine identity and, where possible, record the person or workload that initiated the task. Avoid sharing a broad human credential with an assistant. Scope permissions to the specific task and resource set, use short-lived credentials when supported, and remove access when the task ends.

Kubernetes workloads use ServiceAccounts as identities when they contact the API server. A Pod's access depends on the authorization policy applied to that identity. The default ServiceAccount exists in each namespace and is assigned when a Pod does not specify another one. That convenience does not mean every automation Pod should inherit broad permissions. Create a purpose-specific identity and grant only the actions it needs. If a workload does not call the Kubernetes API, disable automatic token mounting at the Pod or ServiceAccount level.

Keep identity separate from the model. Available tools and permissions should follow the authenticated caller and task boundary. A prompt must not change authorization. Tool access should be explicit and limited to expected operations.

### Preserve deterministic controls and human decisions

A controller continuously compares observed state with declared desired state and acts to move the system closer to that target. This control-loop model is suitable for repetitive reconciliation because the target and permitted operations are represented in structured resources and code. AI can assist in authoring or interpreting that intent, but a controller should still act only under configured rules.

For changes with meaningful impact, keep validation and approval gates outside the model's free-form response. Examples include production releases, access changes, deletion of persistent data, or modifications to shared network policy. A model can prepare a change request and explain its reasoning. Tests, admission controls, policy checks, and an authorized human reviewer can decide whether it proceeds. The correct gate depends on impact and reversibility.

Build a trace that answers who initiated an action, which identity executed it, which tools were called, what inputs were used, what policy allowed it, and what changed. Logs should avoid storing secrets or unnecessary user content. Define limits for request volume, resource creation, and spending when an automation loop could repeat quickly. Provide an operator with a way to suspend the integration and revoke its credentials.

### Handle uncertain inputs safely

Language models can produce plausible but unsupported statements. Retrieval can supply relevant documentation, yet the assistant can still misread it or combine incompatible instructions. Treat source links and quoted evidence as aids for review rather than as an authorization decision. Keep generated output in a preview or pull request until normal platform checks pass.

A safe workflow handles ambiguity explicitly. If a request lacks a namespace, owner, or data classification, the assistant should ask or stop. It should not infer a production target from a vague phrase. Structured parameters and validated choices reduce the chance that uncertain interpretation becomes an API call.

| Task | Suitable AI or ML contribution | Required platform control |
|---|---|---|
| Summarize an incident | Condense logs and event descriptions | Link to source records and let an operator verify |
| Select a service template | Recommend a likely catalog entry | Confirm required inputs and caller authorization |
| Draft a configuration change | Produce a reviewable proposal | Tests, policy checks, and normal approval |
| Reconcile declared resources | Explain drift or suggest a fix | Controller or workflow applies only defined actions |
| Grant production access | Explain the request path | Identity policy and explicit authorized approval |

## How it works in practice

The company pilots an assistant that can search the Backstage Software Catalog, read service documentation, and create a preview environment request. Backstage documents ways to model AI-related resources in its catalog and ways for MCP clients to invoke exposed actions. The team treats these integrations as tool interfaces that need the same authentication and permission design as other platform endpoints.

First, the platform team creates a dedicated workload identity for the assistant integration. The identity can query approved catalog entities and submit a preview request, but it cannot write to production namespaces or read application secrets. The Kubernetes ServiceAccount used by the assistant's Pod receives only the permissions required for that workflow. If the assistant does not need to call the Kubernetes API directly, the team sets `automountServiceAccountToken: false` for the Pod or ServiceAccount.

Second, the workflow validates structured fields. The user selects a service, environment, owner, and requested duration from allowed values. The assistant may explain the form or suggest a catalog entry, but it cannot replace a missing environment with production. The workflow rejects unknown services and incomplete ownership data before creating a request.

Third, a deterministic controller or platform service handles approved preview requests. The request becomes a declared object with an owner and lifecycle metadata. The controller watches the object and creates the preview resources needed to satisfy it. If policy rejects the request, the user receives a clear reason. If the controller cannot reach the desired state, it reports status for an operator to investigate rather than asking the language model to improvise new cluster permissions.

A simplified Pod identity configuration might be:

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: portal-assistant
  namespace: platform-tools
automountServiceAccountToken: false
```

This example disables automatic API credential mounting. If the integration needs Kubernetes API access, the team must configure an appropriate identity and authorization separately rather than turning token mounting back on with broad permissions. The security review tests the effective access with the actual deployment configuration.

Finally, the team records the request ID, authenticated caller, workload identity, selected tool, policy result, controller status, and resulting resource references. The assistant produces a concise summary with links to the request and its source catalog entry. For any proposal that changes a production deployment, it opens a pull request and waits for existing checks and an authorized reviewer. A kill procedure revokes credentials and disables the tool integration if the assistant behaves unexpectedly.

During the pilot, the team measures successful preview creation, corrections to recommendations, and actions that exceed scope. It reviews denied requests as well as successful ones. Denials can reveal missing workflow choices or attempted boundary crossings.

:::predict An assistant proposes a namespace quota change after summarizing a queue alert. Its service identity can read metrics and submit environment requests, but policy denies quota updates. Should the team expand its permissions or keep the proposal as a human-reviewed recommendation?
Keep the policy boundary. The alert supports an investigation, but it does not establish that quota is the limiting factor. Ask the platform owner to compare demand, actual usage and quota denials before submitting any approved change through the usual review process.
:::

:::warning Common pitfalls
- **Letting a model decide authorization.** Enforce access through the platform's identity and policy layers.
- **Sharing a human administrator token.** Give the integration a dedicated identity with narrow permissions.
- **Treating generated text as validated configuration.** Send proposals through schema validation, tests, and review.
- **Giving an assistant every portal action.** Expose only the tools needed for the defined task.
- **Ignoring machine-speed repetition.** Add request limits, quotas, monitoring, and a way to disable the integration.
- **Logging secrets for traceability.** Record identities and action metadata while redacting sensitive inputs and outputs.
:::

:::exam-lens Exam focus
- Distinguish AI assistance from deterministic platform automation.
- Explain why an AI-enabled workflow still needs identity, authorization, and policy controls.
- Describe how a Kubernetes controller acts toward a declared desired state.
- Recognize least privilege and disabled token automounting as useful workload safeguards.
- Identify auditability, bounded actions, and human review as controls for consequential changes.
:::

## Summary

- AI can help interpret requests and draft actions, but its output requires validation.
- Deterministic workflows and controllers should enforce explicit inputs and desired-state rules.
- Give integrations distinct identities and only the permissions required for each task.
- Use policy checks, review gates, traceable actions, and operational limits.
- Keep a practical way to suspend automation and revoke its access.
