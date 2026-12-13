---
id: kcsa-l-024
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-3.7
lang: en
title: Building an audit trail for Kubernetes API activity
summary: Configure audit policy and storage so administrators can reconstruct who
  made API requests, what they changed, and how the server handled them.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/
  title: Auditing (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Metadata
- url: https://kubernetes.io/docs/reference/config-api/apiserver-audit.v1/
  title: kube-apiserver Audit Configuration (v1)
  checked: '2026-12-13'
  expect:
  - The default audit level is None
  - RequestURI is the request URI as sent by the client to a server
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

A healthcare software team discovers that a production ConfigMap changed shortly before an application began sending traffic to an unexpected endpoint. The on-call engineer can see the current object but cannot determine which identity changed it or whether the change came through automation. The cluster administrator must configure an audit trail that records relevant API activity and keeps the records available for investigation.

## What you need to know

### Audit events describe API requests

Kubernetes auditing records activity received by the kube-apiserver. The activity can come from users, applications that call the Kubernetes API, or control-plane components. An audit event can help answer what happened, when it happened, who initiated it, and which object or API path was involved. Auditing does not record every packet or application request inside a Pod. It is an API control-plane record, so pair it with application, node, and network telemetry when investigating a broader incident.

An event can include the authenticated user, groups, verb, request URI, object reference, source address, timestamp, response status, and policy-selected request or response data. The precise fields depend on the event and audit level. A request to change a ConfigMap may be represented as a create, update, patch, or delete operation. The verb and request URI help identify the operation, while the object reference helps locate the target. For a patch, the body may be a JSON array of operations rather than a full object.

Audit events have stages. `RequestReceived` is generated when the audit handler receives a request. `ResponseStarted` can appear for long-running requests such as watches. `ResponseComplete` records completion of the response body. `Panic` indicates a panic occurred. For routine change investigations, a completed event often provides the final response status, while stages help explain a long-running request or abnormal handling. Avoid collecting duplicate stages without a reason because audit volume and server memory use can increase with logging.

### Policy levels balance evidence and exposure

The audit policy is an ordered list. The first matching rule determines the level, so a broad exclusion placed above a more specific recording rule can prevent the event from being captured. Rules can match users, groups, verbs, resources, namespaces, and non-resource URLs. A policy needs a `rules` field. If the `--audit-policy-file` flag is absent, the documented behavior is that no events are logged.

The levels control event detail. `None` omits matching events. `Metadata` records identity and request metadata without request or response bodies. `Request` includes the request body but not the response body. `RequestResponse` includes both bodies for applicable resource requests. More detail can help reconstruct a change, but bodies may contain sensitive values and increase storage requirements. Choose the level for the investigation need and consider which resources should be excluded from body capture.

Kubernetes provides log and webhook audit backends. The log backend writes JSON Lines to a file, with flags to select a path and configure rotation and retention. The webhook backend sends events to an external HTTP API. A backend choice does not itself guarantee durable retention. Operators must protect access, monitor delivery and disk capacity, define retention, and test that events reach the intended system. For self-managed control planes where the API server runs as a Pod, required policy and log paths must be mounted into that Pod. Managed clusters expose provider-specific audit configuration, so use the provider's control-plane documentation rather than assuming you can edit a static Pod manifest.

### Audit records require careful handling

Audit logs can contain user identifiers, resource names, request details, and potentially sensitive object contents at higher levels. Restrict access to investigators and platform operators, protect transport to remote storage, and set retention according to the organization's incident and compliance requirements. Keep log storage separate from the component that generates records when possible, so a node or control-plane failure does not remove all evidence. Monitor for missing events, backend errors, and storage saturation.

An audit record is evidence of a request and its processing, not a complete explanation of intent. A service account may be shared by jobs, and an event may reflect a failed request. Correlate identity with deployment records and check response status before concluding that a request changed live state.

## How it works in practice

For a self-managed control plane, the team starts with a policy that records ConfigMap and Secret metadata across namespaces, then gives request bodies to changes in the production namespace where incident responders need to inspect change content. Secret bodies are not captured by that rule. A final catch-all retains metadata for other requests. The specific policy below demonstrates ordered matching; production operators should adapt resource choices to data-handling rules and test behavior on their Kubernetes version.

```yaml
apiVersion: audit.k8s.io/v1
kind: Policy
omitStages:
- RequestReceived
rules:
- level: Request
  verbs: ["create", "update", "patch", "delete"]
  resources:
  - group: ""
    resources: ["configmaps"]
  namespaces: ["production"]
- level: Metadata
  resources:
  - group: ""
    resources: ["configmaps", "secrets"]
- level: Metadata
```

The first rule captures request bodies for production ConfigMap writes. The next rule records metadata for ConfigMaps and Secrets elsewhere, including Secret write operations, without their bodies. The final rule provides metadata for requests that did not match earlier rules. The policy omits the initial stage globally to reduce duplicate entries; this is a deliberate tradeoff because a request that does not reach a later stage may not produce the same record as a completed request. Administrators should choose stage handling based on their evidence requirements.

On a self-managed kube-apiserver, the administrator supplies the policy using `--audit-policy-file` and configures the log backend. Example flags include:

```text
--audit-policy-file=/etc/kubernetes/audit-policy.yaml
--audit-log-path=/var/log/kubernetes/audit/audit.log
--audit-log-maxage=14
--audit-log-maxbackup=10
--audit-log-maxsize=100
```

The policy file must be readable by the API server, and the log directory must be mounted and writable when the server runs in a Pod. A mounted host directory persists beyond the container lifecycle, but it still depends on the node and its disk. Production design should forward events to a separately managed destination or use a properly configured webhook backend. Confirm disk rotation, access controls, retention, and alerting before relying on the local file as an incident record.

The team validates the change in a controlled environment. It submits a harmless ConfigMap update using a known test identity, then searches the audit destination by namespace, object name, verb, and user. It confirms the response status and expected fields. A Secret update should not expose its request body. Finally, the team checks backend availability and log rotation against the retention policy.

When investigating the original event, responders preserve relevant log lines and correlate the user or service-account identity with the CI job, deployment revision, and admission outcome. They distinguish a denied attempt from a successful change by examining response status and stage. They then compare the request body or patch with the current object and source-control history. This sequence narrows the cause without assuming that every request was applied or that one event contains the full story.

### Compare the audit levels

| Level | Typical recorded content | Useful when | Main concern |
|---|---|---|---|
| None | No event for the matching request | A deliberate low-value exclusion is justified | A broad rule can create an evidence gap |
| Metadata | Identity, timestamp, resource, and verb | Tracking who acted and on what | Does not preserve the submitted body |
| Request | Metadata and request body | Inspecting submitted changes | Body may contain sensitive data |
| RequestResponse | Metadata, request body, and response body | Detailed API troubleshooting | Highest data volume and exposure risk |

## Common pitfalls

- **Putting a catch-all rule first.** Later specific rules never apply. Place targeted rules before broader rules and test matching behavior.
- **Assuming the audit policy is active because a file exists.** The API server must be configured to load it, and the backend must be enabled.
- **Confusing Kubernetes Event objects with audit events.** They are separate APIs with different purposes and retention behavior.
- **Logging all bodies without review.** Request and response content can expose sensitive values. Use metadata where it meets the investigation need.
- **Treating a request record as proof of a successful change.** Check response status, stage, and the resulting object.
- **Keeping the only copy on a control-plane disk.** Rotation, disk failure, or node access can remove evidence. Monitor and forward logs to protected storage.

## Exam focus

- Describe auditing as a chronological record of API activity and name the questions it helps answer.
- Compare `Metadata`, `Request`, and `RequestResponse` levels by the data each records.
- Explain that ordered policy rules use the first matching rule.
- Distinguish audit event stages and identify `ResponseComplete` for completed requests.
- Compare log and webhook backends, including the need to protect and retain the output.

## Summary

- Kubernetes audit events originate in the kube-apiserver and describe API requests.
- Events can identify the actor, target, request, time, stage, and outcome.
- Ordered policy rules choose the first matching audit level.
- Higher audit levels capture more request detail and increase privacy and storage concerns.
- Log and webhook backends persist events, but operators must verify delivery, retention, and access controls.
- Correlate audit records with deployment and application evidence before assigning cause.
