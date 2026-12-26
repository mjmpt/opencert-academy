---
id: kcsa-l-043
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-6.4
lang: en
title: Automate security checks across Kubernetes changes
summary: Place repeatable security checks in the manifest, admission, and audit stages
  of a Kubernetes delivery process.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/security-checklist/
  title: Security Checklist (Kubernetes)
  checked: '2026-12-13'
  expect:
  - image scans
  - admission controllers
- url: https://kubernetes.io/docs/reference/access-authn-authz/admission-controllers/
  title: Admission Control in Kubernetes
  checked: '2026-12-13'
  expect:
  - after the request is authenticated and authorized
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Configure a Security Context for a Pod or Container
  checked: '2026-12-13'
  expect:
  - Set the security context for a Pod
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
A regional health provider is moving a billing service from a manually managed cluster to a Git-based release pipeline. Its security review finds privileged containers and mutable image tags in older deployment files. The platform team needs automated checks that stop unsafe new workloads, produce evidence for auditors, and still let engineers correct rejected releases without bypassing controls.
:::

## What you need to know

### Automation is a control loop, not one scanner

Security automation applies repeatable checks at defined points in the software and cluster lifecycle. A scanner can report a vulnerable image, but it does not by itself ensure that a cluster rejects the image. A manifest policy can reject a risky setting, but it does not prove that the running cluster is configured correctly. An audit event can show an API request, but it does not establish that the image was trustworthy.

Treat the controls as a chain. A build check detects defects early. Admission evaluates the API request before storage. Audit and runtime monitoring help investigate what happened after acceptance. Each control answers a different question and needs an owner.

The Kubernetes security checklist recommends image scanning and admission controls as parts of a broader security posture. The checklist also cautions that admission extensions themselves need secure configuration. A webhook or policy engine adds another decision point and can affect API availability. Keep its credentials, network path, failure behavior, and change process within the platform review.

### Check declared intent before deployment

A repository check examines the YAML or rendered manifests that a release proposes. It can flag settings such as privileged mode, a writable root filesystem where one is not needed, or an image reference that does not meet the organization’s release rule. A check at this stage is fast and gives a developer feedback tied to a source file and commit.

A static check sees only its input. If a pipeline scans an unrendered template, it may miss values added by a chart or overlay. Check the rendered objects that will be submitted and retain their digest with the release record. Policy output should name the rejected field and corrective action.

Security context fields express workload restrictions. For example, `allowPrivilegeEscalation: false` prevents a process from gaining more privilege through mechanisms such as setuid binaries. `readOnlyRootFilesystem: true` makes the container root filesystem read-only, though an application may still need explicitly mounted writable paths. Kubernetes documents security context at both Pod and container scope. Container-level settings override Pod-level values when the same setting is defined at both levels, so checks should inspect effective container configuration rather than only the Pod defaults.

### Enforce constraints at the API boundary

Admission controllers intercept create, update, and delete requests after authentication and authorization but before the API server persists the resource. This boundary matters because a cluster can receive objects from a human using `kubectl`, a GitOps controller, or another automation identity. A CI check alone cannot govern every writer that reaches the API.

Kubernetes includes built-in admission controllers and supports dynamic admission through webhooks. Policy choices should match the risk and operational capacity. A built-in controller has a narrower operational surface. A webhook can express organization-specific checks, but creates dependencies on its service, certificates, and availability. Test policy changes in a nonproduction namespace or cluster and define how the API server behaves if a webhook cannot be reached.

Admission checks apply to writes. The Kubernetes documentation notes that admission does not block ordinary reads such as get, watch, or list because those requests bypass that layer. Do not treat a validating policy as a substitute for authorization or for restricting access to sensitive objects. Use the appropriate control for each request type.

### Measure and investigate with evidence

A policy decision is useful when the team can identify the object, matched rule, and submitting identity. Preserve pipeline output and API audit records under the organization’s retention and access requirements. Restrict log access. During an incident, correlate the source revision, rendered manifest, admission response, and relevant audit entries.

A passing pipeline does not prove a safe runtime forever. Policies can change, controllers can alter objects, and pipelines can miss inputs. Check enforcement in every intended cluster and namespace. Reconcile deployed objects against release records.

| Control point | What it examines | Main value | Important limit |
|---|---|---|---|
| Repository or pipeline | Proposed source and rendered manifests | Fast feedback before cluster submission | Can miss other API writers or rendering differences |
| API admission | A create, update, or delete request | Enforces constraints for requests reaching the API | Does not govern ordinary reads or prove runtime behavior |
| Audit and runtime review | Recorded API activity and observed workloads | Supports investigation and drift detection | Needs retention, access control, and reliable coverage |

## How it works in practice

The provider’s platform team creates a narrow baseline for service workloads. The team first tests the policy against the rendered release files. It requires a pinned image reference under the organization’s approved registry, rejects privileged containers, and requires a read-only root filesystem unless a documented exception exists. These are local policy choices, not universal Kubernetes defaults.

A simplified container fragment might look like this:

```yaml
spec:
  containers:
  - name: billing
    image: registry.example.org/billing@sha256:0123456789abcdef
    securityContext:
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: true
      runAsNonRoot: true
```

The digest above is illustrative. A real release must use a digest produced and verified by its own build and registry process. If the application writes temporary files, the team adds a specific writable volume at the required path instead of making the whole root filesystem writable. It tests the application’s startup and health checks with that restriction enabled.

The release workflow then follows a predictable sequence:

1. Render the deployment templates using the release’s reviewed values.
2. Run schema and policy checks against the rendered objects. Record the source revision, tool version, policy version, and result.
3. Scan the referenced image and confirm that the digest corresponds to the approved build. A finding follows the organization’s severity and exception process.
4. Submit the same rendered objects to a test namespace. Confirm that admission accepts the compliant workload and rejects a deliberately noncompliant test fixture.
5. Promote the reviewed release. Confirm that the live object has the expected image digest and security context.
6. Review admission rejections and audit evidence after promotion. Alert on unexpected privileged requests or repeated attempts to use disallowed images.

An engineer’s first pipeline run fails because the Helm values make the billing container privileged. The output names the object and field, so the engineer removes the setting and reruns the same checks. A second failure identifies a mutable image tag. The build process publishes a digest, and the engineer updates the release manifest. Both failures are normal remediation events and remain linked to the commit. The team does not grant a broad admission bypass to make the deployment succeed.

For an emergency exception, require a named approver, a narrow namespace or workload scope, an expiry, and a tracked follow-up. Record the reason and the exact policy rule affected. A blanket disablement would erase the control for unrelated teams and make later evidence difficult to interpret. Remove the exception after the application has been corrected, then verify the normal policy rejects the old unsafe form again.

### Check the rendered workload

A pipeline passes checks on a source template, but the rendered Deployment contains a privileged container after environment values are applied. Admission rejects the write and records the field and submitting automation identity. The release engineer believes the cluster rule is too strict because the source file passed. The two results refer to different objects: the pipeline inspected the template, while admission evaluated the rendered request. Fix the rendered input path and make the pipeline check the same output submitted to the API. Preserve admission as the enforcement boundary, then verify the accepted live object and retain the policy version and rejection evidence.

:::predict Why did the pipeline pass while admission rejected the Deployment, and which check should be aligned?
The pipeline checked the source template, but rendering added the privileged field that admission evaluated. Change the pipeline to inspect the rendered object submitted to the API, then confirm the live accepted object matches the approved output.
:::

:::warning Common pitfalls
- **Scanning only source templates.** Render charts and overlays first, or generated fields may escape review.
- **Assuming CI governs all writers.** Enforce critical constraints at admission for every API writer.
- **Using admission as read authorization.** Admission checks writes. Use RBAC and other access controls for reads.
- **Setting security context only at Pod level.** Inspect container overrides because they can change effective settings.
- **Treating a scanner result as enforcement.** Decide whether a finding blocks promotion and how exceptions are approved.
- **Ignoring the policy service itself.** Protect webhook credentials and test failure behavior because admission can affect API requests.
:::

:::exam-lens Exam focus
- Distinguish an early pipeline check from a cluster-side admission decision.
- Identify the point where admission evaluates a write request relative to authentication, authorization, and persistence.
- Choose evidence sources that let an operator connect a release to the object accepted by the cluster.
- Recognize why a policy check does not replace authorization or runtime monitoring.
:::

## Summary

- Security automation applies separate checks to source, API requests, and deployed behavior.
- Rendered manifests should be checked because templates can change the final object.
- Admission controllers evaluate writes before persistence, after authentication and authorization.
- Security context settings need review at the container level as well as the Pod level.
- Logs, policy versions, and release records help explain both acceptance and rejection.
- Exceptions should be narrow, approved, tracked, and removed after remediation.
