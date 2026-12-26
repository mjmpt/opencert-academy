---
id: gcd-l-012
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.4
lang: en
title: Isolate and operate serverless and container workloads
summary: Isolate and operate serverless and container workloads. Apply the documented runtime boundary to a concrete
  production decision.
origin: ai-draft
sources:
- url: https://cloud.google.com/run/docs/container-contract
  title: Container runtime contract (Cloud Run)
  checked: '2026-12-13'
  expect:
  - Containers are not granted the root capabilities
  - Container isolation
- url: https://cloud.google.com/run/docs/securing/security
  title: Security overview (Cloud Run)
  checked: '2026-12-13'
  expect:
  - Access controls restrict who can manage
  - dedicated service identity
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
A media company is moving a small image-processing API from a VM to Cloud Run. The security review finds that the container expects to write temporary files and invoke privileged host tools. The platform team must decide whether to preserve the old assumptions, change the application, or select a different runtime while maintaining a safe rollout.
:::

## What you need to know

### Container execution boundaries

Cloud Run executes containers within an environment that restricts access to the underlying host. The container does not receive the root capabilities of the instance security boundary. Privilege escalation is disabled, and operations such as manipulating devices or adding kernel capabilities are restricted. `sudo`, setuid binaries, and Docker privileged mode are not supported. These limits apply regardless of the Linux user specified in the image.

Cloud Run also separates containers using operating-system namespaces, including user, network, and process namespaces. The exact execution environment generation affects some runtime details, but neither option should be treated as a general-purpose host where an operator can administer the underlying machine. Application code should use the documented container contract and avoid depending on host access.

A container’s filesystem behavior and resource needs must be checked against the Cloud Run contract. If an application needs durable data, store it in an appropriate managed data service rather than assuming local container files persist as a disk. Temporary files can be used only within documented limits and must not be the authoritative record. A workload that truly requires privileged operations or specialized host access may need a different runtime design.

### Agent and workload isolation

The objective’s reference to agent isolation should be handled as a boundary design question. An agent process, automation worker, or tool-using service should receive only the identities, network paths, and data required for its task. A managed container boundary limits access to the host, but it does not by itself constrain what the application’s service account can call or which external endpoints it can reach. Apply least privilege to the service identity and scope secrets and APIs deliberately.

Separate tenants or trust levels when one workload must not read another tenant’s data. Use application authorization and data partitioning in addition to the runtime boundary. Keep administrative credentials outside images and build logs. For a task that can execute supplied code, assess whether the Cloud Run contract and available network controls meet the threat model. Do not equate containerization with a complete sandbox for arbitrary untrusted code.

### Selecting a managed runtime

Cloud Run is a fit for containerized services that can operate within its execution contract and do not need host administration. GKE is appropriate when the application requires Kubernetes orchestration or cluster-level control, but that adds cluster lifecycle duties. Compute Engine gives more control over the operating system, but the team then owns more patching, hardening, and availability work. Compare the required privileges and operational burden before migration.

For any runtime, define what “healthy” means before changing traffic. A successful deployment operation only shows that the platform accepted a revision or configuration. It does not prove that requests complete correctly, that downstream dependencies work, or that error rates remain within objectives. Use a staged rollout, synthetic checks, application metrics, and a rollback plan.

## How it works in practice

The image-processing API uses an external object store for durable images and only needs short-lived scratch data while processing each request. The platform engineer inventories the application’s calls to `sudo`, device files, kernel capabilities, local disk, and cloud APIs. The team removes host-level commands and writes temporary artifacts to supported ephemeral storage. It moves durable state to the object store and gives the service identity only the required object permissions.

The build pipeline creates an immutable container image, scans it, and deploys a new Cloud Run revision to a test service. The team sends a small set of nonproduction requests, checks request logs and latency, and verifies that denied operations fail safely. A synthetic request checks both the API response and the downstream object write. If the application requires privileged host capabilities, the team stops the migration and evaluates GKE or Compute Engine with an explicit isolation and patch plan.

The production change uses a controlled traffic shift after the test revision meets the acceptance criteria. The operator watches request errors, latency, instance scaling signals, and dependency failures. If the new revision fails, traffic is directed back to the known healthy revision while the team diagnoses the difference. It does not rebuild the old VM image and assume the behavior is identical.

The security record captures the service identity, allowed APIs, secret references, ingress design, and the data that may be processed. The team reviews those settings whenever a new agent tool or integration is added. An agent that can invoke tools should not inherit a developer’s broad credentials simply because the runtime is managed. Its identity should be separate from human operator identities, and its actions should be logged at the service boundary. This makes an isolated runtime one layer in a broader control design.

### Runtime comparison

| Runtime | Privilege and control profile | Suitable operational condition |
|---|---|---|
| Cloud Run | Managed container boundary with restricted host capabilities | Service fits the documented container contract |
| GKE | Kubernetes control with cluster and node lifecycle responsibilities | Workload needs Kubernetes orchestration or cluster features |
| Compute Engine | VM-level operating system control and greater operator responsibility | Workload needs host behavior that managed containers do not expose |

Select based on required host access and operational ownership. Do not move an application to a runtime whose contract it cannot satisfy.


The threat model also needs a clear boundary for outbound requests. An isolated process can still make harmful requests if its identity and network reach are broad. Limit egress where the architecture allows it, validate destinations in application code, and review logs for unusual calls. Rotate credentials through managed secret mechanisms instead of embedding them in the image. These controls complement the platform’s isolation boundary and help contain a compromised process. Reassess them whenever the service gains a new integration or tool.

:::warning Common pitfalls
- Assuming root in the image grants host root access. Cloud Run restricts host capabilities regardless of the configured Linux user.
- Relying on sudo or privileged mode. Refactor the application or choose a runtime that supports the required operation.
- Treating local container files as durable storage. Put authoritative state in an appropriate managed data service.
- Giving an automation agent a human administrator identity. Create a narrow service identity and review every API permission.
- Calling a successful deployment healthy. Validate requests, dependencies, logs, and service indicators before shifting production traffic.
:::

:::exam-lens Exam focus
- Identify Cloud Run host restrictions and namespace isolation.
- Decide whether an application fits a serverless container contract.
- Separate runtime isolation from IAM, network, and application authorization.
- Plan a staged deployment with service health checks and rollback.
:::

### Runtime identity incident

A Cloud Run revision starts and serves requests, but its log records a denied read of one named Secret Manager secret. The image digest changed while the service account did not. The first theory is that the new non-root container user cannot read a local file. That does not explain a managed secret access denial. A competing theory is blocked ingress, but the request reached application code. The team checks the revision’s runtime identity and the secret’s IAM policy, confirms the exact intended principal with the service owner, then grants only the required secret access at the narrowest suitable scope. It does not grant the deploying engineer project-wide access: the human deployer and runtime identity perform different jobs. The follow-up verifies startup and an expected request on a new revision. For future triage, distinguish startup or port-contract failures, invocation denial, and downstream authorization failures. Compare image digest, revision identity, secret reference, ingress, and traffic allocation before changing multiple controls. If all are changed together, the evidence that isolated the fault is lost. A passing deployment status also says nothing about whether a downstream dependency is authorized.

:::predict Requests reach the revision, and logs identify a denied read of one secret by the unchanged service identity. Which boundary should be checked first, and what correction is appropriate?
Check the runtime identity’s access to the named secret. Confirm the intended principal, grant only the needed secret access, and verify the new revision.
:::

```oca-lab
{
  "id": "gcd-devops-012-runtime-boundary",
  "type": "branch",
  "title": "Triage a Cloud Run access failure",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The revision serves requests but logs a denied read of one secret by svc-orders. Which check comes first?",
      "choices": [
        {
          "label": "Grant the deploying engineer broad project access.",
          "verdict": "avoid",
          "outcome": "The runtime principal remains unverified.",
          "explain": "The human deployer is not the workload identity, and broad access exceeds the evidence."
        },
        {
          "label": "Inspect svc-orders access to the named secret.",
          "next": "second",
          "verdict": "best",
          "outcome": "The evidence localizes the failure to workload authorization.",
          "explain": "The request reached application code and the denial identifies a downstream secret read."
        }
      ]
    },
    "second": {
      "prompt": "The owner confirms svc-orders should read only this secret. What is the correction?",
      "choices": [
        {
          "label": "Grant the required access to svc-orders on that secret and verify a new revision.",
          "verdict": "best",
          "outcome": "The fix matches the named dependency.",
          "explain": "Resource level access limits the correction to the confirmed workload dependency."
        },
        {
          "label": "Make the service publicly invokable.",
          "verdict": "avoid",
          "outcome": "An unrelated boundary is weakened.",
          "explain": "Invoker access controls callers and does not authorize secret reads."
        }
      ]
    }
  }
}
```

## Summary

- Cloud Run restricts host capabilities and does not support privileged container behavior.
- Container isolation is one layer; IAM and application controls still matter.
- Use managed data services for durable state and narrow service identities for automation.
- Choose GKE or VMs when the workload requires controls unavailable in Cloud Run.
