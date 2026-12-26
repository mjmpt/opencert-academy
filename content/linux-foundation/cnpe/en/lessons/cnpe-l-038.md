---
id: cnpe-l-038
exam: cnpe
objective_ids:
- cnpe-5.4
lang: en
title: Operate admission webhooks without creating control-plane blind spots
summary: Govern webhook scope, mutation and validation order, and failure behavior as production controls.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/extensible-admission-controllers/
  title: Dynamic Admission Control
  checked: '2026-12-13'
  expect:
  - Dynamic Admission Control
  - Dynamic Admission Control
- url: https://kubernetes.io/docs/reference/access-authn-authz/validating-admission-policy/
  title: Validating Admission Policy (Kubernetes)
  checked: '2026-12-13'
  expect:
  - in-process alternative to validating admission webhooks
  - should write and deploy them with great caution
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

:::brief Scenario
A healthcare software team installs an admission webhook to require signed image metadata on production workloads. During a certificate rotation, the webhook service becomes unreachable and deployments stop across the cluster. The platform lead must restore delivery safely, preserve the security requirement, and redesign the webhook so a single outage cannot block unrelated cluster operations.
:::

## What you need to know

### Webhooks participate in every matching write

Admission webhooks are HTTP services called by the Kubernetes API server for matching requests. A mutating webhook may change the submitted object, often to apply defaults. The API server runs mutating admission before validating admission. A validating webhook inspects the final object and may accept or reject it. This order matters: a validator should inspect the value that will persist after applicable mutations, not only the original client payload.

The webhook configuration determines which API groups, versions, operations, and resources trigger a call. It can also set selectors and a review version. Narrow rules reduce latency and limit blast radius. Do not match all resources by default when only Deployments need an image check. Exclude resources required for cluster recovery and control-plane operation unless the design explicitly accounts for them.

An admission call occurs in the request path. The API server must be able to reach the endpoint, establish trust, receive a valid response, and do so within configured time constraints. Slow or unavailable services can delay or reject writes. Treat the webhook like a critical platform dependency, with service ownership, health monitoring, certificate renewal, capacity planning, and tested rollback procedures.

### Failure policy and availability

The webhook `failurePolicy` determines how the API server handles errors calling the webhook. `Fail` rejects a request when the webhook call errors. `Ignore` allows it to continue when the call itself fails. An explicit denial returned by a reachable webhook still rejects the object under either failure policy. This difference is essential during incident response: a network timeout and a policy decision are not the same event.

Fail closed when bypassing the policy would create an unacceptable security or compliance exposure. Fail open only when the organization has accepted that risk and the policy's unavailability must not block service recovery. A deliberate tradeoff should identify which resources and environments receive that behavior. If a webhook protects only production Deployments, avoid making its outage a barrier to unrelated namespaces and resources.

Failure policy does not repair bad matching rules. If a webhook intercepts a request needed to restore authentication or authorization, a failing endpoint can create a cluster lockout. Exclude virtual review resources that Kubernetes documents as excluded, and carefully review any broad rules covering system namespaces or core APIs. Maintain a break-glass mechanism that does not depend on the failing component, and restrict its use through a separate administrative process.

### TLS and response correctness

The API server needs a trusted connection to the webhook endpoint. Configure the service endpoint and certificate authority data correctly, rotate certificates before expiry, and confirm the certificate covers the service name used by the API server. The webhook must return a response compatible with the AdmissionReview request, including the matching request UID and a deliberate `allowed` result. A malformed response is a call error and is handled through the failure policy.

Avoid putting policy decisions in an unreliable external lookup unless the system has caching, timeouts, and a documented outage mode. The service should be horizontally available where the cluster supports it, yet extra replicas alone do not help if the certificate is expired, a network policy blocks the API server, or every replica depends on the same failing database. Test the complete request path from the control plane, not only a pod-to-service probe.

### Mutation, validation, and policy engines

Mutating webhooks can set defaults or rewrite fields. Mutation should be deterministic and safe when invoked more than once, because webhook configurations can request reinvocation in some cases. Validating webhooks should enforce constraints and return useful messages. A mutation that silently changes a security-sensitive field can confuse users and reviewers, so document which component owns that field and expose the resulting object.

Native ValidatingAdmissionPolicy offers an in-process CEL option for validation that fits its expression model. That removes a network service from the validation path, though policy and binding correctness still matter. A policy engine can offer broader policy language, reporting, or mutation features, but adds controller lifecycle and permissions. Select the least complex mechanism that meets the requirement and is supported by the cluster version.

| Requirement | Suitable mechanism | Main review question |
|---|---|---|
| Reject an object using fields in the request | Native policy or validating webhook | Can CEL express the rule on all supported clusters? |
| Add a deterministic default | Mutating webhook or supported native mutation feature | Is the mutation repeatable and visible to users? |
| Consult an external policy service | Webhook or policy controller integration | What happens when the dependency is unavailable? |
| Report policy violations across repositories | Policy engine and delivery checks | Who owns policy versions and exception expiry? |

### Exceptions and auditability

Exceptions should be explicit, narrow, owned, and time bounded where possible. A namespace label used to bypass a webhook is effectively a security control. Limit who can set it, record why it exists, and review it for expiry. Avoid broad namespace exemptions that become permanent because no team owns them.

Log useful decision metadata without logging secrets or entire sensitive objects. Record the policy identifier, resource reference, decision, reason, and correlation data needed to connect the API request to delivery logs. Audit records should let an operator answer who changed a webhook configuration and what scope changed. Keep manifests in a reviewed repository and alert on out-of-band edits.

## How it works in practice

The incident team first checks webhook configuration, service endpoints, certificate expiry, and API server events. It confirms whether requests are failing from timeouts or being explicitly denied. If a broad matcher blocks recovery, an authorized responder narrows or temporarily removes only the failing configuration through the documented control plane process. The responder records the change, restores the endpoint, and reapplies the reviewed policy before ending the incident.

A validating webhook configuration might contain a narrow rule like this:

```yaml
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingWebhookConfiguration
metadata:
  name: image-governance.platform.example
webhooks:
- name: images.platform.example
  admissionReviewVersions: ["v1"]
  sideEffects: None
  failurePolicy: Fail
  timeoutSeconds: 3
  clientConfig:
    service:
      namespace: platform-system
      name: image-policy
      path: /validate
      port: 443
    caBundle: <base64-encoded-trusted-ca>
  rules:
  - apiGroups: ["apps"]
    apiVersions: ["v1"]
    operations: ["CREATE", "UPDATE"]
    resources: ["deployments"]
    scope: Namespaced
  namespaceSelector:
    matchLabels:
      image-governance: required
```

The short timeout limits how long a matching request waits, but it does not make the service healthy. The platform team load-tests admission calls and checks latency under normal and peak deployment rates. The manifest uses `Fail` because production image enforcement must not silently disappear. The binding scope is limited by the namespace label. Before enforcement, operators prove that the correct namespaces carry the label and that tenant identities cannot change it.

The webhook responds with the requested UID and a clear decision. If it rejects an image, the message identifies the requirement and points to the approved image workflow. It does not disclose registry credentials or internal scanner tokens. The delivery pipeline performs the same check earlier, so developers usually see a failure before a cluster request. Admission remains a final guard against other clients or stale pipeline credentials.

For rollout, the team deploys the service and certificates, verifies API-server connectivity, and starts with a test namespace. It submits a compliant Deployment, a noncompliant Deployment, an update, and a request that should not match. It then tests service unavailability in a controlled cluster to confirm the documented failure policy. Certificate rotation and service upgrade are rehearsed as change-window tasks. Observability covers request duration, allowed and denied counts, timeouts, TLS errors, and endpoint availability.

An incident runbook should include commands and owners, but not assume that `kubectl` remains available to the same identity when admission blocks its API request. Keep emergency access independent from the policy service, store the approved recovery configuration, and test the rollback process periodically. After recovery, compare the live configuration with version control and investigate any temporary exception or bypass.

### Diagnostic follow-up

A deployment request is rejected during an API server timeout, while unrelated reads succeed. The webhook configuration matches the deployment's namespace and operation, and its endpoint reports high latency. Determine whether the request matched, inspect endpoint and TLS health, and correlate the API server response with webhook logs. Then review configured failure policy and timeout as part of the availability decision. Do not widen namespace exclusions to conceal the outage, because that can create an admission blind spot. Restore the webhook service or dependency through the approved change path, then submit a harmless matching request and verify its decision. Record any interval in which the configured failure behavior allowed requests to proceed without the expected check.

:::predict A matching Deployment request times out at admission, while reads work and webhook latency is high. What should be verified before changing failure policy or exclusions?
Confirm the request matched the webhook, inspect endpoint availability and TLS, and correlate API server and webhook logs. Review current failure policy and timeout, repair the dependency through change control, and test a harmless matching request.
:::

:::warning Common pitfalls
- **Failing open without a risk decision.** A transient outage may become an unreviewed policy bypass. Document the accepted exposure and constrain the matching scope.
- **Failing closed on every resource.** A narrow policy can become a control-plane outage if it blocks recovery operations. Exclude unrelated resources and test failure behavior.
- **Confusing explicit denial with call failure.** `Ignore` does not override an intentional webhook rejection. Inspect the response and API event.
- **Rotating a certificate without checking trust.** The API server may reject the endpoint even while pod health checks pass. Test from the control-plane path.
- **Using broad namespace exemptions.** Unrestricted labels can bypass enforcement. Protect selector labels and assign exception ownership.
- **Relying only on the delivery pipeline.** Alternate API clients can bypass pipeline checks. Keep admission as the enforcement point when the risk requires it.
:::

:::exam-lens Exam focus
- Explain how mutating and validating webhooks differ and their order in admission.
- Predict the effect of `failurePolicy` when a webhook errors versus explicitly denies a request.
- Reduce outage risk by narrowing rules, selectors, timeouts, and dependencies.
- Identify when native CEL policy can replace a network webhook.
- Include certificate lifecycle, audit evidence, exception ownership, and recovery in governance design.
:::

## Summary

- Admission webhooks are synchronous HTTP dependencies in the Kubernetes API write path.
- Mutating webhooks run before validating webhooks inspect the modified object.
- `Fail` rejects requests on call errors, while `Ignore` permits them to continue.
- An explicit denial remains a denial even when the call succeeds.
- Narrow matching, reliable TLS, monitoring, and independent recovery paths reduce blast radius.
- Use native policy when it can meet the rule without an unnecessary service dependency.
