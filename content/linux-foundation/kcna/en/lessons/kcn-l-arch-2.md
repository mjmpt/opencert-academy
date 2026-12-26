---
id: kcn-l-arch-2
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-arch-2
lang: en
title: Cloud native principles in system design
summary: Apply declarative management, loose coupling, resilience, automation, observability,
  and security to a Kubernetes-based service.
origin: ai-draft
sources:
- url: https://www.cncf.io/about/who-we-are/
  title: Who We Are | CNCF
  expect:
  - The Cloud Native Computing Foundation (CNCF) hosts critical components
  - Cloud Native Landscape
  - open source projects
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/overview/what-is-kubernetes/
  title: What is Kubernetes?
  expect:
  - declarative configuration
  - facilitate both declarative configuration and automation
  - large, rapidly growing ecosystem
  checked: '2026-12-12'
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
A regional health network is replacing a collection of manually managed virtual machines with containerized services. Teams want Kubernetes because it is familiar, but the design review finds tightly coupled services, manual failover steps, and configuration stored only in operator notes. The platform lead asks the team to explain which cloud native principles the design should satisfy before choosing tools.
:::

## What you need to know

### Cloud native is an approach, not a deployment location

Cloud native describes how applications are built and operated to use automation, distributed systems, and replaceable components. It does not mean that every workload must run in a public cloud. A cloud native system can run in a public cloud, a private data center, or a mix, provided its architecture and operating practices support the intended properties. The Cloud Native Computing Foundation (CNCF) hosts open source components and supports a community around this area. It is not a product vendor whose membership guarantees that a design is portable or reliable.

Kubernetes is a portable, extensible, open source platform for managing containerized workloads and services. Its declarative configuration and automation help teams describe a desired outcome and let controllers reconcile current state toward it. Kubernetes supplies orchestration mechanisms. It does not design an application’s service boundaries, guarantee good reliability, or remove the need for backups and incident response.

### Describe desired state and let controllers reconcile it

A declarative configuration states what should exist, such as three replicas of a service with a particular image. The operator submits that intent to the API. Controllers compare observed state with desired state and take actions to reduce the difference. If a node fails, a workload controller can arrange replacement Pods where capacity permits. The operator describes the target; the controller continuously works toward it.

This differs from an imperative runbook that lists each action to perform once. Imperative commands remain useful for investigation and carefully scoped operations. For durable infrastructure, a reviewed manifest or other versioned declaration makes intent visible, repeatable, and suitable for change review. Reconciliation is not magic rollback. If the desired declaration contains a bad image, the system may faithfully try to run it. Change controls, rollout strategy, health checks, and recovery procedures still matter.

### Design components to fail independently

Distributed applications divide work across processes and services. Loose coupling reduces the assumptions one component makes about another. A caller should depend on a documented interface rather than the internal implementation of a database or service. This supports independent changes, but adds network calls, partial failures, latency, and operational work.

The right boundary is a workload decision. Splitting a small application into many tiny services can add more failure modes than it removes. A service boundary is useful when ownership, scaling, release needs, or isolation justify it. Cloud native design favors components that can be replaced and scaled independently where that flexibility is valuable. It does not require microservices for every application.

### Make failure an expected operating condition

Nodes, processes, networks, and external dependencies can fail. Resilience comes from identifying failure boundaries and deciding what the application should do when one is crossed. Replicas can improve availability when they run on independent capacity and the service can tolerate duplicate instances. Readiness checks help prevent traffic from reaching an unready instance. Timeouts limit how long callers wait. Retries can help with transient errors, but uncontrolled retries can amplify an outage.

A replica count alone does not establish high availability. Replicas scheduled onto one failure domain can all be lost together. A cluster with no spare capacity may be unable to replace a failed workload. Persistent state needs a separate recovery plan. Teams should state their failure assumptions, test recovery, and monitor whether the recovery path is available.

### Automate repeatable work and keep evidence

Automation reduces error in routine provisioning, deployment, and recovery. The automation should be reviewable and observable. Source control gives the team a history of intended changes. A deployment pipeline can validate configuration, run checks, and apply an approved revision. Access controls should limit who can change production state, and the system should record who approved and applied changes.

Automation can also repeat mistakes quickly. A pipeline that deploys every unreviewed change is fast but unsafe. Use validation, staged rollout, and a rollback or forward-fix plan matched to the application. Treat secrets separately from ordinary configuration. Do not copy credentials into manifests that are broadly readable or commit them to source control.

### Treat observability and security as design properties

Metrics, logs, and traces answer different operational questions. Metrics show aggregated behavior over time, logs describe events, and traces connect work across service boundaries. Instrumentation and context propagation should be planned with service interfaces. If teams add telemetry only after a failure, they may lack the signals needed to locate its cause.

Security also crosses component boundaries. A workload should receive only the identities and permissions it needs. Image provenance, patching, network policy, secret handling, and audit records require operational ownership. A cloud native architecture does not become secure just because it uses containers or an orchestration platform. Security controls must follow the workload through build, deployment, runtime, and retirement.

| Design choice | Cloud native direction | Operational question |
| --- | --- | --- |
| Configuration | Versioned declaration of desired state | Who reviews and applies changes? |
| Service boundary | Stable interface with limited assumptions | Can each side fail or change independently? |
| Recovery | Automated response with known limits | Is replacement capacity available? |
| Telemetry | Metrics, logs, and traces with context | Can operators connect symptoms to a release? |
| Delivery | Repeatable pipeline with controls | How is an unsafe rollout stopped or reversed? |

## How it works in practice

The health network’s appointment API has a stateless web tier and a database that holds durable records. The team first documents dependencies and assigns an owner to each component. It then expresses the web tier’s replica target and image in a version-controlled manifest. This example focuses on the intent and a health check, not a complete production deployment:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: appointments-api
  namespace: scheduling
spec:
  replicas: 3
  selector:
    matchLabels:
      app: appointments-api
  template:
    metadata:
      labels:
        app: appointments-api
    spec:
      containers:
        - name: api
          image: registry.example.invalid/appointments-api:2.4.1
          ports:
            - name: http
              containerPort: 8080
          readinessProbe:
            httpGet:
              path: /ready
              port: http
            periodSeconds: 10
```

The placeholder registry is intentionally not a usable production image. In a real repository, the team pins a controlled image reference and ensures the cluster can authenticate to its registry. Before applying the manifest, reviewers check that the namespace exists, the selector matches the Pod template labels, and the readiness endpoint reflects the application’s ability to serve traffic. They also verify resource requests and limits in the full workload definition.

A change is submitted through the normal review process. The pipeline validates the manifest and deploys a new revision. Operators inspect status and events rather than assuming that a successful API submission means the application is healthy:

```sh
kubectl apply --dry-run=server -f appointments-api.yaml
kubectl diff -f appointments-api.yaml
kubectl apply -f appointments-api.yaml
kubectl rollout status deployment/appointments-api -n scheduling
kubectl get pods -n scheduling -l app=appointments-api -o wide
kubectl describe deployment appointments-api -n scheduling
```

The commands are examples for a cluster where the operator has appropriate permissions. Server-side dry run checks whether the API server accepts the object without persisting it. `kubectl diff` helps review the change against live state. Neither command tests downstream behavior. Rollout status and Pod conditions show progress, while application metrics and traces determine whether user requests work correctly.

The team then runs a controlled failure exercise in a nonproduction environment. It deletes one API Pod and checks whether another instance serves requests, whether alerts report the event accurately, and whether latency stays within the service target. It separately tests database recovery because replacing an API Pod does not restore database state. These tests convert vague claims such as “the platform is resilient” into evidence tied to documented failure assumptions.

:::warning Common pitfalls
- Treating cloud native as a synonym for public cloud. The architecture and operating model matter more than the hosting location.
- Assuming Kubernetes guarantees application availability. Controllers can recreate workloads, but capacity, topology, dependencies, and state determine recovery.
- Splitting every application into microservices. Additional network boundaries create latency and partial failure that must be justified by independent ownership or scaling needs.
- Treating a successful manifest apply as proof of a healthy release. Check rollout state and service behavior after the API accepts the object.
- Retrying every failed request indefinitely. Retries can increase load during an outage; apply bounded, deliberate policies.
- Putting credentials into versioned manifests. Use a controlled secret delivery mechanism and limit access to the resulting values.
:::

:::exam-lens Exam focus
- Explain how declarative configuration and reconciliation relate to desired state.
- Recognize that Kubernetes provides orchestration mechanisms but does not guarantee application reliability.
- Compare loosely coupled components with designs that depend on internal implementation details.
- Connect automation, observability, and security to cloud native operations.
- Identify why replicas alone do not prove availability or recoverability.
:::

:::predict At 14:20, a report-generation deployment succeeds but one replica cannot reach its queue, while the other replicas process jobs; the manifest declares three replicas and a health check, and the queue endpoint is unchanged. Which design property should the team investigate first?

Investigate loose coupling and resilience at the queue integration boundary: verify each replica’s service configuration, readiness behavior, and retry policy. A successful declarative rollout proves desired state was applied, not that every dependency path works.
:::

## Summary

- Cloud native is an architectural and operational approach, not a cloud location requirement.
- Declarative intent and reconciliation make desired state repeatable, while review and validation control changes.
- Independent components can improve change flexibility but introduce network and failure complexity.
- Resilience depends on failure domains, spare capacity, state recovery, and tested procedures.
- Automation should include validation, access controls, and a recovery plan.
- Metrics, logs, traces, and security controls belong in the design from the start.
