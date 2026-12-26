---
exam: lpi-devops-200
lang: en
id: lpidev-l-006
objective_ids:
- lpi-devops-200-701.2
level: Professional
title: Evaluate platform services and portability
summary: Assess platform services and open source alternatives through deployment interfaces, service contracts,
  observability, and failure handling.
audience: Linux administrators and developers designing deployable services.
goal: Review a platform architecture and explain how service interfaces, operational contracts, and failure handling
  affect the choice of managed or open components.
scenario: A public agency is breaking a reporting monolith into an API, scheduled processor, and database. The procurement
  team wants a provider-neutral design, while the operations team needs a supportable release and incident process.
topics:
- Platform service interfaces and contracts
- Managed application platforms and open source runtime stacks
- Observability, failure handling, and exit planning
origin: ai-draft
status: draft
sources:
- url: https://www.lpi.org/our-certifications/exam-701-objectives/
  title: DevOps Tools Engineer Exam 701 Objectives (LPI)
  checked: '2026-12-13'
  expect:
  - Standard Components and Platforms
  - Features and concepts of application runtimes / PaaS
- url: https://kubernetes.io/docs/tutorials/
  title: Kubernetes Tutorials
  checked: '2026-12-13'
  expect:
  - Configure a Pod
  - Kubernetes
- url: https://docs.docker.com/compose/
  title: Docker Compose documentation
  checked: '2026-12-13'
  expect:
  - Compose
  - services
exam_version: 2.0 (objectives 2.0.0)
---

:::brief Scenario
A public agency's reporting application runs as one service on a virtual machine. A modernization project separates the API, scheduled report processor, and relational database. Procurement prefers provider-neutral components. Operations needs consistent releases, useful alerts, and a response procedure that works during a platform incident.

The design team compares managed application platforms with an open source runtime stack. The decision must cover more than deployment syntax. It must state what happens when an instance fails, where configuration lives, how teams inspect service health, and how the application could be moved if the agency changes providers.
:::

## What you need to know

### A platform service is an interface and a contract

A platform service exposes capabilities through an API, console, command line, or configuration format. The interface lets an application team request compute, a database, a queue, or a deployment without implementing every underlying mechanism. The service contract describes behavior and limits the team must understand, including availability, quotas, supported versions, backup controls, and failure handling.

An open source project may expose a familiar interface, but the project is not itself a complete operating service. Kubernetes defines APIs for desired workloads and cluster objects. An operator must provide the cluster, networking, storage integration, access control, upgrades, and a support process. A vendor-managed Kubernetes offering can operate some of these layers, but the customer remains responsible for application configuration and access policy.

Platform as a service typically abstracts more of the host and runtime lifecycle than infrastructure as a service. That abstraction can speed delivery and reduce routine maintenance. It can also constrain runtime versions, filesystem access, networking options, or background processing. Before adopting it, verify that required behavior is supported and that the deployment model matches the application.

### Standard interfaces help, but do not guarantee portability

Containers use an image format and runtime conventions that can run in many environments. Kubernetes resources can describe common deployment, service, configuration, and storage patterns. These standards lower the cost of moving some workloads. They do not erase differences in identity, load balancers, storage classes, DNS, policy engines, logging, or managed service APIs.

A provider-neutral architecture can still use provider services. The team can isolate provider-specific calls behind a small adapter or service boundary. It should keep the dependency explicit and test the interface with contract tests. If the application calls a proprietary queue API from many code paths, replacing the queue later requires broader changes than if a narrow internal interface owns the interaction.

Portability is also a business decision. A provider-specific service may deliver needed reliability or reduce operational burden enough to justify coupling. In that case, the team records the dependency, its exit cost, and the decision owner. Avoid claiming neutrality when the architecture relies on proprietary behavior that has no tested replacement.

### Observability and failure behavior cross service boundaries

Metrics, logs, and traces answer different operational questions. Metrics show numeric measurements over time, such as request rate or queue depth. Logs record events with context. Traces connect work across service boundaries through a request or job. Each signal needs labels or identifiers that let responders connect evidence without leaking sensitive information.

A platform health indicator is not the same as application health. A container can be running while the API returns errors. A database can accept connections while a query plan causes severe latency. Health checks should test the condition that matters to traffic routing, but they should not trigger cascading failures by overloading dependencies.

Failure handling must be designed explicitly. A timeout limits how long a caller waits. A retry can recover a transient error, but synchronized retries can amplify an outage. A circuit breaker or bounded retry policy can reduce pressure on a failing dependency. A queue can buffer work, but it does not ensure the processor will eventually succeed or that messages will not be delivered again.

### Ownership needs to be visible

For each component, identify who owns patching, configuration, data, access, capacity, alert response, and recovery. A managed service may change the owner of host maintenance while leaving data retention and application recovery with the team. An open source component may have a strong community and active releases, but the agency still needs to decide who evaluates updates and handles vulnerabilities.

A useful service catalog entry records the service purpose, dependencies, owner, deployment source, support contact, dashboard, alert route, recovery method, and replacement plan.

## How it works in practice

The agency decomposes the reporting application into three deployable units. The API accepts authorized report requests. A queue separates request acceptance from expensive processing. A scheduled processor queries the database and writes generated files to object storage. The database remains the system of record for report metadata.

The design team compares two implementation paths. One uses a managed application platform and managed queue and database. The other uses containers on Kubernetes with a self-operated queue and database. For each path, the team records the deployment interface, required runtime, network path, identity model, scaling trigger, metrics, logs, upgrade responsibility, backup procedure, and incident contact.

A small service interface isolates queue operations in the application code:

```text
ReportQueue.publish(report_id)
ReportQueue.receive(timeout)
ReportQueue.acknowledge(message_id)
```

The interface alone does not provide portability. The implementation and tests must capture delivery semantics, visibility timeouts, dead letter behavior, message size limits, and authentication. The team writes contract tests against the selected service and a local test implementation. It documents any behavior that the local implementation does not model.

The release process stores deployment configuration with the application source. Credentials are supplied by the platform identity mechanism at runtime, not copied into an image. The deployment has a staged rollout and a rollback version. The operations dashboard displays request latency, processing backlog, error rate, and database connection pressure. Alerts identify an owner and link to a runbook with safe first checks.

The agency runs failure exercises before production. It stops one API instance during a request, makes the queue temporarily unavailable, and restores a database backup into an isolated environment. The team confirms that errors are visible, retries are bounded, duplicate job delivery is safe, and the rollback does not overwrite new data. It records timings against the agency's recovery objectives.

For exit planning, the team exports report metadata and sample objects, deploys the application to a second environment, and validates key workflows. The test may reveal a provider-specific identity integration or storage assumption. The agency then either replaces that dependency or records that a future move requires a planned migration project. This evidence is more meaningful than a claim that the system uses standard containers.

| Review area | Managed platform question | Open source counterpart question | Evidence to retain |
|---|---|---|---|
| Runtime | Which host and runtime tasks are abstracted? | Who patches and upgrades the runtime? | Responsibility matrix and maintenance owner |
| Deployment | Which configuration and rollout features are supported? | Who operates scheduling, ingress, and storage integrations? | Versioned deployment and rollback procedure |
| Data | Which backup, retention, and export controls exist? | Who manages replication, backup, and restore? | Successful recovery record |
| Identity | How are service identities and permissions scoped? | How are secrets and workload identities provisioned? | Access review and rotation process |
| Operations | Which metrics and support routes are provided? | Who maintains observability and on-call response? | Dashboard, alerts, and incident runbook |
| Portability | Which APIs or data formats are proprietary? | Which external services does the component require? | Tested migration notes and known dependencies |


### Worked diagnostic: a platform API rejects one workload identity

A deployment begins failing after a platform team rotates a workload identity. The platform API returns `401` for requests from the new deployment, while requests from an older deployment remain successful. The service endpoint is reachable and the response identifies an authentication failure. This points first to identity, token audience, or credential configuration, rather than routing or general platform availability. It does not justify broadening permissions: an authentication failure and an authorization denial are different signals, and changing roles may not repair an invalid token.

Capture the request timestamp, workload identity name, platform endpoint, status code, request correlation ID, and the nonsecret token audience or issuer metadata exposed by approved diagnostics. Never record the token itself. Compare the new deployment's identity binding with the known-good deployment and check whether the rotation changed issuer, audience, or credential reference. If authentication succeeds but the API then returns `403`, inspect the least-privilege role assignment for the exact operation and resource. Have the identity and platform owners review the change through their normal process.

After a scoped correction, test a read-only operation first and verify audit records attribute it to the intended identity. Then test the required operation and confirm unrelated resources remain denied. This sequence tests both access and boundary. Keep an owner for identity lifecycle, platform policy, and application configuration so future rotations have a defined handoff.
:::predict Evidence: the new deployment receives `401`, the endpoint is reachable, and the old deployment still succeeds after an identity rotation. What should be checked before changing role permissions?
Compare the new workload's identity binding and approved issuer, audience, and credential-reference metadata. Do not expose a token. If authentication later succeeds but returns `403`, then investigate the narrow permission required.
:::

```oca-lab
{
  "id": "lpidev-l-006-platform-identity-triage",
  "type": "branch",
  "title": "Diagnose a platform API identity failure",
  "prompt": "Choose checks that follow the observed status and preserve least privilege.",
  "start": "auth",
  "nodes": {
    "auth": {
      "prompt": "The endpoint is reachable. The new workload gets `401` after an identity rotation; the old workload still succeeds. What should be checked first?",
      "choices": [
        {
          "label": "Compare the new identity binding and approved issuer, audience, and credential-reference metadata without logging the token.",
          "verdict": "best",
          "outcome": "The investigation tests authentication inputs tied to the changed workload.",
          "explain": "A reachable endpoint and 401 point to authentication evidence before role changes.",
          "next": "access"
        },
        {
          "label": "Grant the workload administrator access to every platform resource.",
          "verdict": "avoid",
          "outcome": "The permission expansion is unrelated to validating token identity and scope.",
          "explain": "Broad access increases risk and may not fix an invalid token."
        },
        {
          "label": "Disable identity checks for this service until deployment is stable.",
          "verdict": "avoid",
          "outcome": "The service loses an important control without diagnosing the failure.",
          "explain": "Keep authentication enforced and follow the approved identity recovery process."
        }
      ]
    },
    "access": {
      "prompt": "Authentication now succeeds, but one required operation returns `403`. How should the team proceed?",
      "choices": [
        {
          "label": "Keep the role unchanged because the endpoint accepts the identity.",
          "verdict": "avoid",
          "outcome": "The required operation remains unauthorized.",
          "explain": "A 403 after authentication is evidence to inspect authorization for the exact action and resource."
        },
        {
          "label": "Grant all actions on the platform to avoid another rollout.",
          "verdict": "avoid",
          "outcome": "The new access exceeds the stated need.",
          "explain": "Do not solve a narrow denial with broad privileges."
        },
        {
          "label": "Review the least-privilege assignment for the exact operation and resource, then verify audit attribution and unrelated denials.",
          "verdict": "best",
          "outcome": "The required access can be granted without discarding the boundary.",
          "explain": "Use read-only validation where possible, then verify both allowed and denied cases."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating Kubernetes YAML as proof that an application can move unchanged. Review storage, identity, network, and provider integrations.
- Selecting a platform based only on the ease of its first deployment. Include upgrades, monitoring, recovery, and exit work.
- Assuming open source means no vendor or operational dependency. The team still needs maintainers, support, capacity, and security ownership.
- Using readiness checks that depend on every downstream service. A temporary database fault can then remove all API instances from service.
- Retrying every failed call immediately. Bound retries and consider the effect on a struggling dependency.
- Defining a portability interface without testing semantic differences such as acknowledgement, ordering, or consistency.
:::

:::exam-lens Exam focus
- Explain how platform services abstract infrastructure and where customer responsibilities remain.
- Compare managed offerings with open source components by lifecycle and operational ownership.
- Recognize that standards and containers reduce some coupling but do not eliminate provider-specific dependencies.
- Relate observability signals and failure handling to service boundaries.
- Evaluate whether the architecture has a real, tested migration and recovery path.
:::

## Summary

- A platform service is defined by its interface, behavior, limits, and responsibility boundary.
- Open source components require an operating service around the software.
- Standards support portability, while identity, data, and managed APIs can still create coupling.
- Define ownership for upgrades, security, monitoring, backup, and incident response.
- Test failure, restore, rollback, and migration paths before relying on them.
