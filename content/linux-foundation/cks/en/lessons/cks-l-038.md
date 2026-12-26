---
id: cks-l-038
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-6.3
lang: en
title: Reconstruct an incident from Kubernetes evidence
summary: Trace an observed event through workload, API, identity, and runtime records while preserving
  evidence and testing attribution.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-application/debug-running-pod/
  title: Debug Running Pods (Kubernetes)
  checked: '2026-12-13'
  expect:
  - kubectl describe pod
  - Events
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/
  title: Auditing (Kubernetes)
  checked: '2026-12-13'
  expect:
  - who initiated it
  - first matching rule
- url: https://kubernetes.io/docs/concepts/workloads/pods/ephemeral-containers/
  title: Ephemeral container debugging
  checked: '2026-12-13'
  expect:
  - Ephemeral containers are useful for interactive troubleshooting when kubectl exec is insufficient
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
A university research cluster reports a short-lived Pod that accessed an unexpected object store endpoint. The Pod has already restarted, and an engineer says the event came from a scheduled maintenance session. The security administrator must reconstruct the sequence, determine which identities and workload revisions were involved, and retain enough evidence for the service owner to make a containment decision.
:::

## What you need to know

### Investigation is a sequence of questions

An investigation asks what happened, when it happened, who initiated each relevant action, which object was affected, and where the evidence was observed. Kubernetes auditing records API requests processed by the API server. Pod events provide high-level lifecycle and scheduling context. Container logs show application output. Runtime and network records can reveal behavior that the Kubernetes API does not describe. Identity-provider and change-management records can confirm whether a credential or operation had an approved owner.

Keep observation separate from attribution. An audit username identifies the principal authenticated to the API server, but a shared automation identity may represent several people or jobs. A Pod's service account identifies workload credentials used for API calls, not necessarily the human who deployed it. A node source address may be a proxy or NAT address. A process inside a container may be started by the entrypoint, an application worker, an ephemeral debug container, or an unexpected actor. Each claim needs evidence appropriate to that claim.

Start with the alert's time, node, namespace, Pod UID, container ID, image digest, and destination. Query a narrow interval around the event, then widen it to include the likely precursor and response. Retain the source timestamp and ingestion timestamp. Clock differences can reverse apparent event order. Check synchronization status for nodes, control-plane components, collectors, and external identity systems before treating a few seconds of difference as causal.

### Kubernetes records and lifecycle limits

`kubectl describe pod` summarizes current status, container state, restart count, and recent events. Events can explain a failed schedule, image pull, or lifecycle transition. They are high-level and are not a complete security audit trail. The command can show the latest object state; it cannot reconstruct every historical revision after an object has changed or disappeared. Central logging and audit retention are therefore part of incident readiness.

For a restarted container, `kubectl logs --previous` can retrieve output from its preceding instance if the kubelet still retains it. For multi-container Pods, specify the container with `-c`. The local interface has limits: a Pod eviction removes associated containers and their logs, and log rotation restricts what is available through the command. Collect promptly and use the centralized backend for older or cross-node searches.

Audit events can identify a request's user, verb, object reference, source address, user agent, stage, and response code, depending on policy. Audit records originate at the API server. They do not automatically include all node process or application activity. Policy levels determine request and response content. The first matching audit rule applies, so investigation readiness depends on testing the configured policy against the requests that matter. Protect audit output because detailed request bodies can include sensitive values.

### Debug access changes the evidence surface

Ephemeral containers are a supported troubleshooting mechanism for a running Pod, especially when the application image lacks tools. They are added through the `pods/ephemeralcontainers` subresource. That access is distinct from ordinary Pod updates. A person who can patch a Pod does not automatically have permission to add an ephemeral container. Investigators should search for the subresource explicitly and correlate the actor, requested image, target Pod, and session approval.

An ephemeral container is not a normal sidecar. It is temporary, does not automatically restart, and cannot be removed or changed after addition. It can provide useful process visibility when the runtime supports targeting another container's process namespace, but the result depends on runtime support and Pod configuration. Treat its creation as a material diagnostic action. Record the image and command used, the user who requested it, and the approval that authorized the session.

| Evidence | Can establish | Cannot establish by itself |
|---|---|---|
| API audit event | API principal, request, target object, response | Process execution or business purpose |
| Pod event | Scheduling and lifecycle signals | Complete sequence of API and runtime actions |
| Container log | Application output for retained instances | Caller identity or activity outside the application |
| Runtime event | Process or system activity observed on a node | Human authorization or complete API history |
| Change ticket | Intended work and approver | That the observed command matched the approved work |

## How it works in practice

The response lead records the supplied alert and confirms the current cluster context before running read-only commands. In an incident, accidental use of the wrong context can expose unrelated systems or change the wrong object. The initial collection is deliberately narrow:

```sh
kubectl config current-context
kubectl get pod research-api-6c8cfb7d7f-4p2xq -n research -o wide
kubectl describe pod research-api-6c8cfb7d7f-4p2xq -n research
kubectl logs research-api-6c8cfb7d7f-4p2xq -n research -c api --since=45m
kubectl logs research-api-6c8cfb7d7f-4p2xq -n research -c api --previous
kubectl get events -n research --sort-by=.metadata.creationTimestamp
```

The commands are read-only. The lead saves output in the approved evidence system, marks the collection time, and records the operator identity. They capture the Pod UID, owner reference, node, image ID, service account, restart count, and event timestamps. If the Pod is gone, the central log platform and audit backend become primary sources. The investigator does not create a replacement Pod or launch a debug container before determining whether that could overwrite or alter evidence.

The alert states that a connection to `objects.example.invalid` began at 16:42:11 UTC from a container on node `worker-3`. The runtime record identifies container ID `9dc2...` and process `sync-agent`. The central workload inventory maps that ID to a short-lived Pod whose UID is distinct from the current replica. Audit records show a Job creation by the scheduler identity at 16:41:58 and a service account token request at 16:42:02. A developer's ephemeral-container request occurred later at 16:47:20, after the alert.

This sequence weakens the initial assumption that the developer's debug session caused the network connection. It does not prove the scheduled Job was benign. The investigator compares the Job's image digest and command with the approved deployment record, checks the service account's permissions, and asks the storage owner to confirm whether the destination is expected. They search identity and job-controller records for the automation run and verify whether the token was used only by the expected workload. The time ordering distinguishes a later diagnostic action from a possible precursor.

A concise evidence table keeps facts and next actions visible:

| Sequence | Record | Verified fact | Follow-up |
|---|---|---|---|
| 1 | Kubernetes audit | Scheduler identity created a Job | Compare template with approved manifest |
| 2 | Runtime detector | `sync-agent` connected to external endpoint | Confirm image, command, and endpoint ownership |
| 3 | Identity and API logs | Workload credential was used | Determine which API objects it accessed |
| 4 | Kubernetes audit | Developer requested an ephemeral container later | Validate ticket and inspect debug image |

If the service owner confirms the Job was expected, document that conclusion and improve the alert context. If evidence indicates unauthorized access, invoke the incident plan, preserve the affected records, and coordinate containment. Do not disable broad audit or runtime collection during response merely to reduce noise. Record each approved containment action and verify the resulting state. Afterward, review whether missing identifiers, retention gaps, or parsing errors slowed the investigation.

### Actor attribution and confidence

Use a confidence statement for each actor claim. “The API request authenticated as `system:serviceaccount:research:batch-runner`” is a direct audit observation. “The data scientist initiated the connection” is a stronger claim that may require job submission history, identity-provider records, a unique credential, and endpoint telemetry. A shared account or controller can obscure the original person. Report that limitation clearly instead of filling the gap with a guess.

Preserve original records and chain-of-custody details according to the organization's process. Hash exports where required, restrict access, and note the query and time range. Avoid pasting secrets, tokens, or sensitive payloads into tickets. When requesting additional records, ask the source owner for exact object identifiers and interval boundaries. This makes later review reproducible without broadly exposing sensitive data.

:::predict A Pod had a failed readiness probe and restart at 09:18; audit shows an operator updated its Deployment at 09:16; an ephemeral container was added at 09:25. Application logs rotated. What can be stated without overstating attribution?

The update preceded the observed failure and restart, and an ephemeral container was later added for troubleshooting. The available evidence does not prove causation or identify a human beyond the authenticated API identity.
:::

:::warning Common pitfalls
- **Relying only on the current Pod object.** A recreated Pod may have a new UID and image; retrieve historical records from central stores.
- **Assuming the audit username is a person.** Determine whether the identity is shared automation, a service account, or an individually authenticated user.
- **Blaming the last visible action.** Order events by source time and check clock offsets before drawing causal conclusions.
- **Using events as a complete audit trail.** Events summarize lifecycle behavior; use API audit and runtime sources for their respective evidence.
- **Starting a debug container before preserving context.** Capture current identifiers and obtain required approval because the new container changes the Pod record.
- **Treating a ticket as proof of execution.** Compare approved intent with the actual image, command, identity, and observed network behavior.
:::

:::exam-lens Exam focus
- Build a sequence from Kubernetes audit, Pod events, logs, runtime observations, and identity records.
- Identify the limits of `describe`, events, and retained container logs.
- Recognize `pods/ephemeralcontainers` as a separately authorized API surface.
- Distinguish an authenticated API principal from the person who may have initiated a broader workflow.
- Preserve evidence and state uncertainty before recommending containment or attribution.
:::

## Summary

- Investigation begins with a narrow, reproducible timeline and stable object identifiers.
- Audit events show API requests according to policy; they do not describe all workload behavior.
- Pod events and `kubectl logs` provide useful but lifecycle-limited evidence.
- Ephemeral-container creation is a separate, auditable diagnostic operation that needs explicit access.
- Corroborate identities and context before attributing an action to a person.
