---
id: cnpe-l-035
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-5.3
lang: en
title: Build a durable Kubernetes audit trail
summary: Design API audit evidence that can support an incident review, retention need, and compliance report.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/
  title: Auditing (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Audit policy defines rules about what events should be recorded
  - Audit backends persist audit events to an external storage
- url: https://kyverno.io/docs/guides/reports/
  title: Policy Reports (Kyverno)
  checked: '2026-12-13'
  expect:
  - Reports represent the current state of resources in the cluster
  - not a historical audit log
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
A healthcare platform team receives an incident ticket after a temporary administrator changed a production Secret and restored it minutes later. The current cluster can show the Secret now, but the security lead needs evidence of who issued the API request, when it occurred, and whether it succeeded. You must define an audit trail that captures useful events without routinely copying sensitive request bodies into broadly accessible logs.
:::

## What you need to know

### Audit events and policy

Kubernetes auditing records activity performed through the Kubernetes API. An audit event can contain the requesting identity, source address, verb, resource, namespace, request URI, timing, stage, and result. The control plane evaluates each request against ordered rules in an audit policy. The first matching rule sets the event level, so rule order is part of the security design. A broad catch-all placed first can prevent later, more specific rules from taking effect.

The audit levels trade evidence detail against exposure and volume. `Metadata` records identity and request metadata without the request or response body. `Request` includes the request body but not the response body. `RequestResponse` includes both bodies for applicable resource requests. `None` suppresses matching events. For an investigation that asks who changed a Secret, metadata may establish the actor, verb, target, and time. It may not establish the old or new value. Body capture can add detail, but request and response data may include credentials or personal information. Choose detail by resource and investigation need, then limit access and retention accordingly.

An empty or missing audit policy is not a harmless default. The API server documentation states that without `--audit-policy-file`, it logs no events. A policy must contain rules. Audit coverage is therefore an explicit control to configure and verify, not an assumed feature of every cluster. Managed Kubernetes services expose different control-plane settings, so confirm the provider's audit configuration and delivery destination rather than copying self-managed flags into a managed service.

### Persisting evidence

Kubernetes documents a log backend and a webhook backend. The log backend writes JSON Lines records to a file. The webhook backend sends events to an external HTTP API. The log path and retention rotation settings need operational ownership. A file on an ephemeral control-plane filesystem is not a durable audit record. On clusters where the API server runs as a Pod, its host path and mounts must persist the policy and log locations as intended. A remote webhook can centralize collection, but its endpoint, authentication, buffering, retries, and receiving system availability become part of the audit design.

Audit delivery can fail even when the policy matches. Monitor API server audit export and error metrics, including `apiserver_audit_event_total` and `apiserver_audit_error_total`, and alert on unexplained gaps or increasing export failures. Treat missing records as an evidence-quality incident. Establish clock synchronization, access control, retention, backup, and tamper-resistance requirements with the platform's security and legal owners. Kubernetes records the API request, but the receiving log platform determines how the record is indexed, protected, queried, and retained.

### Audit trail versus compliance report

An audit trail answers questions about actions over time. A policy compliance report answers whether resources currently satisfy policy checks. These are related but different evidence types. A policy report can show that a running workload violates an image rule today. It cannot prove who changed the workload last Tuesday. Preserve both the event history and the current evaluation result when an audit asks for change provenance and present posture.

An audit record also is not automatically a complete business record. A request may be denied before mutation, retried by a client, or followed by a controller update. Correlate timestamps, user identity, object identity, response status, change tickets, and deployment records. Redact or restrict body-level evidence where it can contain sensitive values. Give investigators read access to exported records without granting cluster-admin access or permission to alter the logging configuration.

### Evidence quality and retention

A useful trail has known coverage, stable identity, reliable delivery, and a documented retention window. Record included clusters, resource levels, omitted stages, destination, configuration revision, owner, and retention rule. Test a controlled change in a nonproduction namespace and verify the event at its destination. Confirm that readers of application logs cannot alter centralized audit records. An auditor-facing report should state its time range and known gaps. One sample event does not prove full coverage. Include the policy and delivery health summary, and provide filtered records when they meet the request.

### Comparison

| Evidence mechanism | What it establishes | Main limitation |
|---|---|---|
| Kubernetes API audit event | Request identity, target, verb, time, stage, and selected body detail | Coverage depends on audit policy and successful delivery |
| Current policy report | Current pass or fail result for a resource and policy | It is not a historical event log |
| Deployment record | Artifact, pipeline, and release context | It may not include interactive API changes |
| Change ticket | Approval and business reason | It does not prove the API request actually occurred |

## How it works in practice

For the incident ticket, start with the question the evidence must answer. If the requirement is actor, time, verb, and target for Secret changes, record those fields at `Metadata` level unless the approved control specifically needs request bodies. Keep the body out of routine logs where it could expose Secret data. An example policy fragment is:

```yaml
apiVersion: audit.k8s.io/v1
kind: Policy
omitStages:
  - RequestReceived
rules:
  - level: Metadata
    resources:
      - group: ""
        resources: ["secrets"]
  - level: Metadata
```

This is an illustrative fragment, not a complete universal policy. The final catch-all makes other requests visible at metadata level. In a real policy, review all preceding rules, namespace scoping, resource subresources, and the cluster's retention requirement. If an approved investigation requires bodies for a narrow class of events, scope a higher level rule to those resources and protect the resulting destination. Do not raise the audit level for every request to `RequestResponse` simply to make the policy appear comprehensive.

Next, choose and test the backend. On a self-managed control plane, the API server can use `--audit-policy-file` and `--audit-log-path`; the log backend supports rotation settings such as maximum age, backups, and size. Ensure the log directory is mounted and collected by a protected forwarding agent. For centralized delivery, configure the webhook backend with a valid kubeconfig and authenticated endpoint. Confirm that the backend is reachable, that certificates and credentials are handled securely, and that failures are monitored. Managed clusters require provider-specific control-plane audit settings and log destinations.

Use a disposable namespace and harmless ConfigMap update, then inspect the central record for identity, object, namespace, verb, timestamp, and response status. Repeat with a denied request to distinguish an unsuccessful attempt from a completed change. Check API server metrics for exported and dropped events. Record the cluster, policy revision, test time, query, and result.

For incident response, query by cluster, time range, resource, namespace, and actor. Preserve raw records under the retention policy and create a filtered report with event identifiers. Compare the event with deployment activity and the ticket. Retrieve any necessary body through restricted access and record the access. Document backend outages, and label controller logs or release history as corroborating evidence rather than API audit records.

### Handoff checklist

Before declaring readiness, confirm the policy covers each relevant control plane, rules match intended resources, the backend is durable, and delivery errors reach an operator. Confirm record permissions, retention, and backup with the owner. Save the policy version and a sanitized sample event so a reviewer can reproduce the query without credentials or unnecessary Secret contents.

### Diagnostic follow-up

A harmless ConfigMap update appears in local API server audit output, but the central security query returns no record for the test window. The policy match proves only that the API server generated an event. Check backend configuration, forwarding health, destination authentication, export and error metrics, and the retention query's time range. Compare another controlled event by identifier and timestamp before changing audit level. Raising detail to `RequestResponse` would not repair a delivery gap and could expose data unnecessarily. If forwarding is unavailable, preserve local evidence under the approved procedure, open an evidence-gap incident, and verify recovery with another harmless request. Record the affected interval and avoid claiming continuous audit coverage until the central destination confirms receipt.

:::predict A test event is visible on the API server but absent from the central audit query. What should be collected before changing policy detail?
Check backend and forwarder health, destination authentication, export and error metrics, event time or identifier, and query range. Policy matching does not prove durable receipt. Escalate the uncovered interval and confirm a harmless event reaches protected storage after repair.
:::

```oca-lab
{
  "id": "cnpe-l-035-first",
  "type": "branch",
  "title": "Restore an auditable delivery path",
  "prompt": "Separate event generation from durable receipt and verify the evidence gap.",
  "trademark": "Illustrative Kubernetes platform administration exercise based on public project documentation. OpenCert Academy is independent of the projects.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A harmless ConfigMap update appears in local audit output but not central storage. What should be checked before changing audit level?",
      "choices": [
        {
          "label": "Check backend, forwarder, export and error metrics, destination authentication, and query time range.",
          "verdict": "best",
          "outcome": "The investigation tests delivery without raising data exposure.",
          "explain": "Local generation does not establish durable receipt.",
          "next": "second"
        },
        {
          "label": "Increase every request to RequestResponse.",
          "verdict": "avoid",
          "outcome": "Sensitive data may be recorded without fixing delivery.",
          "explain": "First locate the delivery failure."
        },
        {
          "label": "Close the incident because local output proves durability.",
          "verdict": "avoid",
          "outcome": "Local generation does not prove central persistence.",
          "explain": "Verify receipt at the protected destination."
        }
      ]
    },
    "second": {
      "prompt": "Forwarding is restored. How should the team verify recovery and report the gap?",
      "choices": [
        {
          "label": "Submit a harmless change, confirm its destination event, check metrics, and record the affected interval.",
          "verdict": "best",
          "outcome": "Recovery is tested end to end and the gap remains visible.",
          "explain": "Retain event identifier, policy revision, query, and delivery result."
        },
        {
          "label": "Delete local records and leave the dashboard green.",
          "verdict": "avoid",
          "outcome": "Evidence is destroyed and the gap hidden.",
          "explain": "Preserve records and report the uncovered period."
        },
        {
          "label": "Use a current policy report as historical proof.",
          "verdict": "avoid",
          "outcome": "Current posture does not establish past API activity.",
          "explain": "Keep compliance state distinct from historical audit events."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming the API server logs requests by default.** Verify that an audit policy and backend are configured and active.
- **Using a catch-all rule too early.** Put specific rules before broad matches because the first matching rule sets the level.
- **Capturing every request and response body.** Scope body capture to an approved need and restrict the resulting data.
- **Writing only to an ephemeral node path.** Forward or persist records to a protected destination and test recovery.
- **Treating a policy report as historical proof.** Pair current posture with timestamped audit events when investigating past actions.
- **Ignoring dropped-event metrics.** Alert on export errors and describe gaps in any audit response.
:::

:::exam-lens Exam focus
- Choose an audit level based on required evidence and sensitive-data exposure.
- Explain why the audit policy and backend both matter for a usable trail.
- Distinguish Kubernetes API audit events from current policy compliance reports.
- Identify rule ordering and delivery monitoring as parts of the control.
:::

## Summary

- Audit policy rules determine which API events are recorded and at what detail.
- Metadata can show who changed a resource without storing request and response bodies.
- A durable backend, access controls, retention, and delivery monitoring protect evidence quality.
- Current policy results describe compliance state, while audit events document actions over time.
- Test representative allowed and denied requests, then preserve the policy revision and query details.
