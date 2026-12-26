---
id: cks-l-040
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-6.5
lang: en
title: Use audit policy to record API access
summary: Select Kubernetes API events, preserve useful audit evidence, and route records for review.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/
  title: Auditing (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The first matching rule sets the audit level
  - If the flag is omitted, no events are logged
- url: https://kubernetes.io/docs/reference/config-api/apiserver-audit.v1/
  title: kube-apiserver Audit Configuration (v1) (Kubernetes)
  checked: '2026-12-13'
  expect:
  - FIRST matching rule is used
  - audit.k8s.io/v1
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
A health services company discovers that an engineer changed a production RoleBinding outside the approved change window. The cluster has application logs but no durable record of who submitted the API request or which identity was authenticated. The security team needs the control plane to create audit events, retain them outside a replaceable control-plane container, and record enough context to investigate access without collecting every request body indiscriminately.
:::

## What you need to know

### Audit events and their lifecycle

Kubernetes auditing records activity handled by the API server. An audit event can help answer what happened, when a request reached the server, which identity initiated it, and which resource was involved. Each API request passes through stages. The audit handler produces events, the configured policy decides which events to record and at what level, and a backend persists the selected records.

Audit records are not the same as Kubernetes `Event` objects. Kubernetes Events are API resources commonly used to report scheduling, lifecycle, or controller observations. Audit events describe API request activity and use the `audit.k8s.io` API group. Searching workload Events will not establish which authenticated user changed a RoleBinding.

The API server supports audit policy rules that are evaluated in order. The first matching rule determines the level. This ordering is operationally important: a broad exclusion near the top can prevent a later, more specific rule from recording the event. Place narrow rules before broad catch-all rules, and read the complete policy from top to bottom during review. If the policy file is omitted or lacks rules, the intended audit behavior will not be active.

### Choose an audit level

`None` suppresses events that match a rule. `Metadata` records request metadata such as the user, timestamp, resource, and verb without request or response bodies. `Request` includes the request body but not the response body. `RequestResponse` includes both bodies where applicable. These levels trade investigation detail against storage, privacy, and exposure of sensitive values.

For many access investigations, metadata is enough to identify who performed an operation and on which resource. Request bodies can be useful when the exact submitted change matters, but bodies may contain credentials, tokens, or other sensitive material depending on the API. Establish a data handling rule before enabling body capture broadly. The audit policy should capture only what an operational investigation requires and should be tested against representative requests.

### Persist and protect the records

The API server’s log backend writes events to a file, while the webhook backend sends them to an external HTTP API. A log path on an ephemeral container filesystem can disappear when the control-plane Pod is replaced. In a self-managed deployment, mount the policy and log locations as appropriate and ensure the log path is persisted and collected. In a managed control plane, use the provider’s supported audit export configuration and verify delivery in the destination.

Audit logging has operational costs. The documentation notes added API server memory use, which depends on configuration. Logging all bodies can increase data volume and create privacy obligations. Rotation and retention settings need an owner. A local file that fills a control-plane filesystem can affect the service that produces the evidence. A remote webhook adds a dependency and must be monitored for delivery failures. Plan capacity and test both normal operation and an unavailable destination.

Audit events should be protected from alteration by the same identities being audited. Limit read access to authorized investigators, restrict configuration changes, and send copies to a controlled central system when the architecture supports it. Synchronize clocks across systems so timestamps can be correlated with identity-provider, network, and workload records. Define retention and deletion according to organizational policy. Avoid placing audit exports in a broad application namespace where ordinary workload credentials can modify them.

## How it works in practice

The cluster administrator needs metadata for Secret and RoleBinding changes, plus a catch-all record for other requests. The following policy puts specific resource rules before the catch-all. It intentionally does not capture request bodies. The exact policy should be adapted to local investigative requirements and privacy rules.

```yaml
apiVersion: audit.k8s.io/v1
kind: Policy
rules:
- level: Metadata
  resources:
  - group: ""
    resources: ["secrets"]
- level: Metadata
  resources:
  - group: "rbac.authorization.k8s.io"
    resources: ["rolebindings", "clusterrolebindings"]
- level: Metadata
```

The final rule is a catch-all for requests not matched earlier. Since the preceding rules also select metadata, their purpose here is to make the policy’s coverage explicit and leave a clear place for future level changes. If a team decides that a narrow class of events should be excluded, add a precisely scoped `None` rule only after reviewing the consequences and make sure it does not mask required evidence.

For a self-managed control plane, configure the API server with a policy file and a persistent log destination. Exact manifest paths and service management differ by distribution, so use the cluster’s documented control-plane procedure and change window. Verify that the API server actually loaded the file and that the backend is writing. Do not assume a configuration edit took effect just because a manifest was accepted by version control.

After activation, create a controlled RoleBinding change in a test namespace using a test identity. Query the audit destination and confirm the event contains the expected user, verb, resource, namespace, and timestamp. Confirm that no request or response body is present at the chosen metadata level. Then test a read request and a denied request if those are part of the logging requirement. Retain the test record and expected result as operational evidence.

A log-file backend can be configured with a path and rotation limits in the API server arguments. Central collection should follow the cluster’s supported process. A webhook backend requires credentials and a reachable endpoint; monitor its queue and failure signals. For either backend, test that logs remain available after a control-plane restart and that access to the exported records is restricted.

| Audit level | Information recorded | Appropriate decision |
|---|---|---|
| `None` | No event for the matching rule | Use only for a deliberate, narrow exclusion |
| `Metadata` | Identity and request context, without bodies | Default for broad access monitoring |
| `Request` | Metadata and request body | Use when submitted content is needed for a defined investigation |
| `RequestResponse` | Metadata and request and response bodies | Restrict to cases where both bodies are justified |

The audit pipeline should be tested from request through durable destination. Verify the API server's effective policy and backend configuration, send a harmless request with a known test identity, and confirm the resulting event includes expected identity, verb, resource, namespace, and timestamp. Then verify that the record reaches central storage and remains available after the local control-plane component restarts. A gap can arise because a policy did not load, a rule shadowed another rule, a backend failed, or a collector dropped records. These explanations require different evidence, so compare server configuration, audit output, backend health, and collector status. Track event volume and rotation as well. If a destination is unavailable, the operational response should be documented before an outage, including ownership and recovery steps. Protect exported records with access controls and retention rules because metadata can still reveal identities and administrative activity.

:::predict A test identity updates a RoleBinding at 11:07. Audit contains identity, verb, resource, and time at Metadata level but no object body. What does the record establish and what decision remains?

The event establishes request metadata but not the submitted body. Decide whether the investigation requirement justifies Request level for this narrow RBAC scope, account for sensitive-data handling, and verify policy order with a controlled request.
:::

:::warning Common pitfalls
- **Treating Kubernetes Events as audit records.** Query the API server audit backend for request-level evidence.
- **Assuming a policy is active by existing on disk.** Verify the API server flags, policy load, and a test event.
- **Putting a catch-all first.** Earlier rules shadow later ones. Keep specific matches ahead of general rules.
- **Recording bodies without a data review.** Start with metadata where it answers the operational question and assess sensitive content before increasing detail.
- **Writing only to ephemeral storage.** Persist and export records so a Pod replacement or node issue does not erase the evidence.
- **Ignoring capacity and delivery.** Monitor file rotation or webhook health and alert when the pipeline stops preserving events.
:::

:::exam-lens Exam focus
- Explain the API server, policy, and backend roles in audit event processing.
- Apply first-match rule ordering when predicting which level records a request.
- Select metadata or body capture based on the investigation need and data risk.
- Distinguish API audit events from Kubernetes Event objects.
- Verify that records reach a durable destination with controlled access.
:::

## Summary

- API audit events describe requests handled by the Kubernetes API server.
- The first matching policy rule sets the audit level.
- Metadata records identity and request context without bodies.
- Log and webhook backends need persistence, access control, and health monitoring.
- Test policy behavior with controlled requests before relying on audit data.
