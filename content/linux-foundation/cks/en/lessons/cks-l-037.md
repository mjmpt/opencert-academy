---
id: cks-l-037
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-6.2
lang: en
title: Build a cross-layer detection timeline
summary: Correlate application, Kubernetes, audit, and runtime evidence without mistaking one signal for
  a complete incident record.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/cluster-administration/logging/
  title: Logging Architecture (Kubernetes)
  checked: '2026-12-13'
  expect:
  - cluster-level logging
  - separate storage and lifecycle
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/
  title: Auditing (Kubernetes)
  checked: '2026-12-13'
  expect:
  - security-relevant, chronological set of records
  - who initiated it
- url: https://falco.org/docs/concepts/rules/basic-elements/
  title: Falco rule priority
  checked: '2026-12-13'
  expect:
  - Priority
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
A regional payment service sees an unexpected process launch in one application container shortly after an unusual API request. The on-call administrator has container logs, Kubernetes events, control-plane audit records, and runtime alerts, but each source uses a different identity and clock path. The incident lead needs a defensible timeline that identifies what is known, what remains uncertain, and which systems require containment review.
:::

## What you need to know

### Detection needs more than one view

Threat detection across infrastructure, applications, networks, data, users, and workloads is a correlation task. No single Kubernetes object tells the whole story. Application logs describe application behavior. System component logs describe control-plane or node activity. Audit records describe requests that reached the API server. Runtime monitoring can report process, file, and network behavior observed on a node. Network telemetry can show connections that applications did not log. Identity records help distinguish a human operator from a service account or automation client.

Each source answers different questions. A Pod log may show an error response but not the identity that changed its configuration. An audit event can show the authenticated principal, verb, resource, and response code, but it does not prove what a process later did inside a container. A runtime alert may show a shell process in a container, but it may not tell whether the command was part of an approved maintenance session. Treat an alert as a lead to test against independent evidence.

Kubernetes exposes container output written to standard output and standard error through `kubectl logs`. This is useful for recent troubleshooting, but it is not a durable cluster archive. A restarted container retains only a previous instance for this interface, and eviction can remove the Pod and its local logs. The logging architecture guidance recommends separate storage and lifecycle for cluster-level logs. Plan retention, access, and time synchronization outside a single Pod's lifecycle.

### Match the evidence carefully

Build a timeline with a normalized time zone and record each source's original timestamp. Preserve the raw records, source name, query, and collection time. Correlate using more than a Pod name. Names can be reused; include namespace, Pod UID, node, container ID, image digest, and relevant workload owner when the source provides them. For audit events, retain the authenticated username, groups, user agent, source address, verb, object reference, stage, and response status where policy records them.

A Kubernetes audit policy controls which requests are recorded and how much request or response content is kept. `Metadata` captures identity and request metadata without bodies. `Request` includes the request body, while `RequestResponse` includes both request and response bodies. Greater detail can expose sensitive values and increase processing or storage load. Choose policy levels for investigation needs and data handling rules. Rules are evaluated in order, and the first matching rule sets the level, so a broad earlier rule can shadow a more specific one.

Runtime detectors such as Falco evaluate event fields against rule conditions. A rule can emit a useful record with process, user, container, and command context. The detection condition should focus on a defined behavior, such as a shell starting inside a workload, rather than a vague label like suspicious activity. The output should preserve identifiers needed to join against Kubernetes and identity data. Severity communicates the configured seriousness of a violation; it is not proof of intent or a ranking of rule execution order.

### Coverage across layers

A practical coverage map names the source, collection path, retention, owner, and blind spots for each layer. Infrastructure monitoring may include node and control-plane logs. Application monitoring may include structured request logs and error rates. Network monitoring may include flow records at the CNI, node, or external boundary. Data monitoring may include access events from the database or object store. User monitoring may include identity-provider sign-ins and Kubernetes audit identities. Workload monitoring may include runtime events, image identity, and Pod lifecycle changes.

Coverage is not the same as alert count. A pipeline that drops records during load creates a blind spot even if its dashboards appear healthy. Verify ingestion health, clock drift, parser failures, retention expiry, and access controls. Ensure collectors do not silently exclude namespaces or nodes. Test representative events through the full path, from generation to searchable record and alert. Use a harmless test workload and approved test identity, then remove it and record the result.

| Evidence source | Strongest contribution | Common blind spot |
|---|---|---|
| Application log | Request or business operation details | Identity may be an application account, not the caller |
| Kubernetes audit event | API principal, action, object and response | No direct view of process behavior after the request |
| Runtime alert | Process or syscall behavior in a workload | Limited business context and possible benign matches |
| Network flow record | Connection endpoints, time and volume | Often lacks application identity or payload meaning |
| Identity provider log | Human sign-in and authentication context | May not map directly to a Pod or API request |

## How it works in practice

A managed-cluster team receives a runtime alert for a shell process in namespace `payments`. The alert contains a node, Pod name, container ID, executable, timestamp, and service account. The team first freezes the alert record and checks whether the Pod exists, whether it belongs to a Deployment, and whether a rollout or approved debugging session was active. It avoids deleting the Pod before collecting evidence because deletion may remove useful context.

The initial commands collect status and logs without changing the workload:

```sh
kubectl get pod api-7d9c8b7b6f-x2m4p -n payments -o wide
kubectl describe pod api-7d9c8b7b6f-x2m4p -n payments
kubectl logs api-7d9c8b7b6f-x2m4p -n payments -c api --since=30m
kubectl logs api-7d9c8b7b6f-x2m4p -n payments -c api --previous
```

The previous-log query is relevant only when a prior container instance exists. The team records the Pod UID, node, container image ID, restart count, and event messages. It then asks the platform owner to retrieve the matching runtime events and API audit records from the central backend. The audit search uses a narrow time range, namespace, resource, username, verb, and object name. The runtime search uses the container ID and node, not only the Pod name.

Suppose the audit record shows that a deployment automation identity updated the Deployment shortly before the runtime alert. The image digest matches the approved release, but a separate `pods/ephemeralcontainers` update appears for the affected Pod under a developer account. That is a lead, not a conclusion. The team checks the change ticket, the developer's access grant, the ephemeral container image, and whether the debugging session was authorized. It also checks identity-provider logs for the user's session and network records for outbound connections during the same interval.

The timeline separates verified observations from interpretation:

| Time (UTC) | Source | Observation | Confidence / next check |
|---|---|---|---|
| 09:14:02 | Audit backend | Deployment patch by release identity | Match request to approved revision |
| 09:18:41 | Audit backend | Ephemeral container update by developer | Confirm ticket and granted subresource permission |
| 09:19:03 | Runtime detector | Shell started in application Pod | Match process tree and container ID |
| 09:19:07 | Network flow | New external destination from node | Identify workload egress path and destination owner |

This correlation may reveal a legitimate troubleshooting session, unauthorized access, or incomplete evidence. The responder should not infer that the developer initiated the shell solely because the timestamps are close. Check user identity, service account, process ancestry, and whether the runtime event refers to the application container or the debug container. Keep original event payloads and document clock offsets if collectors disagree.

### Alert quality and response

Detection rules should be tested against both expected and unexpected behavior. An alert that fires for every deployment creates fatigue; one that excludes an entire namespace creates a monitoring gap. Tune with bounded exceptions tied to a workload, executable, and documented owner. Give every exception an expiry or review date. Keep the underlying raw event available so an analyst can reevaluate it when context changes.

When evidence suggests active compromise, follow the incident process. Preserve records, restrict access through approved controls, and coordinate containment with the service owner. Avoid improvising destructive changes that erase evidence or disrupt dependent workloads. Capture who authorized each response action and its result. After containment, identify whether detection coverage failed because an event was not generated, collected, parsed, retained, correlated, or routed.

```oca-lab
{
  "id": "cks-l-037-branch-lab",
  "type": "branch",
  "title": "Cross-layer timeline",
  "prompt": "Records are close in time, but node clocks differ by three seconds.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "Records are close in time, but node clocks differ by three seconds.",
      "choices": [
        {
          "label": "Normalize known clock offsets and join request UID, owner references, Pod UID, and image digest before describing the sequence.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "Correlation keeps uncertainty visible",
          "explain": "Time proximity is not causal proof. Stable identifiers and clock correction connect records while preserving uncertainty."
        },
        {
          "label": "Attribute the runtime write to the operator because the patch happened first.",
          "verdict": "avoid",
          "outcome": "Temporal order is not proof",
          "explain": "A service account may represent automation, and the write may have another cause."
        }
      ]
    },
    "resolution": {
      "prompt": "Linked records show the patched ReplicaSet created the Pod that emitted the write alert. What is the careful statement?",
      "choices": [
        {
          "label": "Declare the deployer account compromised and close the case.",
          "verdict": "avoid",
          "outcome": "The records do not prove account compromise or explain the write. Continue scoped evidence review.",
          "explain": "Conclusion outruns evidence"
        },
        {
          "label": "Report the linked deployment and Pod timeline, state that the Pod emitted the alert, and leave the reason for the write under investigation.",
          "verdict": "best",
          "outcome": "Facts and inference stay distinct",
          "explain": "The identifiers connect the change and Pod, but do not establish intent or root cause."
        }
      ]
    }
  }
}
```

:::predict Audit shows deployer patched payments at 14:02:11, a Pod appeared at 14:02:14, Falco saw a write at 14:02:19, and app logs show restart at 14:02:21; clocks differ by three seconds. What sequence is supported, and what remains unproven?

The records support a patch, Pod creation, runtime write, and restart within clock uncertainty. They do not prove the patch caused the write or that a human deployer performed it; correlate request UID, ownership, Pod UID, and normalized time.
:::

:::warning Common pitfalls
- **Treating `kubectl logs` as permanent evidence.** Export relevant records to the approved central backend before Pod eviction or rotation removes local data.
- **Searching only by Pod name.** Join on namespace, Pod UID, node, and container ID where available because names and replicas change.
- **Equating an alert with malicious intent.** Validate the process, identity, change record, and surrounding telemetry before assigning an actor.
- **Ignoring audit policy order.** Review earlier matching rules and verify that the intended level is actually emitted.
- **Capturing every request body without review.** Balance investigative detail with sensitive-data exposure, storage, and access controls.
- **Assuming successful ingestion means complete coverage.** Test each source end to end and monitor collector health, parsing, clock drift, and retention.
:::

:::exam-lens Exam focus
- Select different telemetry sources for infrastructure, application, network, data, identity, and workload questions.
- Correlate records using timestamps and stable workload identifiers.
- Distinguish Kubernetes API audit evidence from container logs and runtime events.
- Recognize that local container logs have lifecycle limits and need independent retention.
- Treat a detector alert as an investigation lead that requires corroboration.
:::

## Summary

- Detection improves when independent signals are joined with stable identifiers and normalized times.
- Application, audit, runtime, network, and identity records answer different questions.
- Kubernetes audit policy determines which API request details reach a backend.
- Pod logs are useful, but they do not replace a cluster-level logging backend.
- Preserve raw evidence, validate context, and record uncertainty before attributing activity.
