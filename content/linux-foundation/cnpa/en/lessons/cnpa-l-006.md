---
id: cnpa-l-006
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-1.4
lang: en
title: Identify platform architecture and its capabilities
summary: Trace a developer request across platform interfaces, control planes, and infrastructure services.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/architecture/
  title: Cluster Architecture (Kubernetes)
  checked: '2026-12-13'
  expect:
  - A Kubernetes cluster consists of a control plane plus a set of worker machines
  - The API server is the front end for the Kubernetes control plane
- url: https://kubernetes.io/docs/concepts/overview/components/
  title: Kubernetes Components
  checked: '2026-12-13'
  expect:
  - A Kubernetes cluster consists of a control plane and one or more worker nodes
  - Looks for Pods not yet bound to a node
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

A media company has several product teams that each maintain their own deployment scripts, cluster credentials, and monitoring dashboards. New services take weeks to launch, and a routine node upgrade has different procedures in each team. The platform group proposes a shared platform that offers approved capabilities through a supported interface while keeping application ownership with product teams.

## What you need to know

### Platform architecture is a set of cooperating layers

A platform is not a single portal or Kubernetes cluster. It is an operating model and a set of technical capabilities that help teams build, deliver, and operate services. Its architecture commonly includes an entry point for developers, service templates or APIs, automation and policy, runtime infrastructure, and operational feedback. The exact products vary. The important task is to understand which component accepts a request, which component performs it, and which team owns the result.

A developer interface may be a portal, command-line tool, API, or repository template. It should make a supported action discoverable and provide useful defaults. The interface does not itself provision a database or schedule a Pod. It calls a workflow, controller, or service API that has the required authority. That execution layer validates inputs, applies organizational controls, and coordinates dependencies such as identity, networking, and secrets.

### Kubernetes runtime architecture

In Kubernetes, the API server exposes the cluster API. The control plane makes cluster-wide decisions and responds to events. The scheduler assigns eligible Pods to nodes. Controllers compare observed objects with declared specifications and take actions to reduce differences. The cluster data store holds API state. Worker nodes run Pods and node services, including a kubelet that works to keep the specified containers running.

These responsibilities should not be confused. The scheduler chooses placement; it does not build application images. The kubelet manages Pods assigned to its node; it does not decide the organization's release approval. A Service gives a stable API abstraction for reaching a set of backends; it does not replace all external ingress, DNS, or firewall design. Cloud integrations may provide load balancers, storage, and network attachment, depending on the cluster and provider configuration.

### Capabilities and interfaces

A platform capability is a repeatable service that reduces undifferentiated work while preserving necessary controls. Examples include creating a repository from a supported template, requesting a namespace, deploying an application, binding approved storage, or viewing service health. Each capability needs an owner, an interface contract, input validation, access rules, a lifecycle, and a support path.

Self-service means a developer can complete an approved task without a manual ticket for every routine action. It does not mean unrestricted access or the absence of review. A platform API can enforce allowed regions, naming rules, resource ceilings, identity requirements, and expiration. A good interface returns status and actionable errors. If it only starts a hidden workflow and gives no durable result, teams will create side channels and operators will struggle to support it.

### Shared services and boundaries

Platforms often integrate identity, source control, build systems, artifact registries, secrets, policy, telemetry, and runtime clusters. These are dependencies, not necessarily components owned by one team. Document the contract and failure behavior for each integration. If the identity service is unavailable, can an existing workload continue? Can a new environment be created? Can an operator still access audit records? These questions expose coupling before an incident.

Shared components can increase consistency but can also create a larger blast radius. A central image registry or cluster management service may serve many teams. Set availability expectations, access controls, backup or recovery responsibilities, and change procedures according to its role. Standardization should avoid turning one team's emergency into a platform-wide outage.

| Layer | Example responsibility | Typical owner question |
|---|---|---|
| Developer interface | Discover and request supported capabilities | Are inputs and outcomes clear to the team? |
| Automation and policy | Validate, provision, and record a request | Who can approve or change the workflow? |
| Runtime and infrastructure | Run workloads and supply network or storage | What failure and capacity boundaries apply? |
| Operations feedback | Collect health, events, and delivery outcomes | Who responds when a signal crosses a threshold? |

### Architecture quality

A platform architecture should be evaluated by user outcomes and operational behavior, not by the number of components. A useful design reduces repeated toil, gives teams a reliable paved path, and leaves room for justified exceptions. It should not hide important consequences. Developers need to know where a service runs, how it receives identity and secrets, where its data lives, and how to get support.

Interfaces should be versioned and have a compatibility plan. A template that silently changes a service's security defaults can affect every new repository. A provisioning API that changes a field or lifecycle may break existing automation. Communicate deprecations, provide migration guidance, and measure adoption. An undocumented portal workflow is difficult to test and can become a critical dependency with no clear contract.

## How it works in practice

The media team's platform offers a catalog entry called “HTTP service.” A developer supplies a repository, owning team, runtime profile, and data classification. The catalog validates the request and opens a change in the team's source repository. A pipeline builds and scans the image, then a deployment controller applies approved Kubernetes objects to the selected cluster. Identity policy grants the service access only to its declared dependencies. Metrics and logs appear in a standard service view.

The platform team documents the flow as a chain of responsibility:

```text
Developer request
  -> catalog validation
  -> repository and pipeline configuration
  -> image build and policy checks
  -> deployment API and Kubernetes control plane
  -> nodes, network, and storage
  -> health signals and support ownership
```

When a deployment remains pending, an operator does not assume the portal is the problem. They inspect the request status, pipeline output, and Kubernetes events. If the Pod has no assigned node, scheduling constraints or capacity may be relevant. If the Pod is assigned but cannot start, image access, runtime configuration, or node conditions may be involved. The interface should correlate its request identifier with those systems so support can follow the same operation across layers.

The platform group then tests a node upgrade in a representative environment. It checks which workloads have placement constraints, whether capacity remains for rescheduling, and which teams receive maintenance notices. It verifies the control-plane and node procedures for the chosen distribution, then publishes a change window and rollback conditions. A platform cannot guarantee a safe upgrade merely by offering a button; the underlying runtime, workloads, and operational policy must support the action.

For each offered capability, the team creates a short contract: eligible users, required inputs, resulting resources, limits, data handling, expected completion signal, and support owner. It adds telemetry for request success, failure, and duration. If developers repeatedly abandon a request because they cannot understand an error, the team improves the interface and error message instead of instructing users to bypass it. If a capability is rarely used, the team checks whether it solves a real need before adding more infrastructure.

## Common pitfalls

- **Calling the portal the platform.** Trace the workflow through APIs, automation, runtime, and operations.
- **Giving every developer cluster-admin credentials for self-service.** Expose scoped capabilities through a controlled interface.
- **Assuming Kubernetes performs every delivery task.** Image building, approval, secrets integration, and release policy usually involve other systems.
- **Ignoring shared-service failure modes.** Define what existing workloads and new requests can do when dependencies fail.
- **Optimizing for component count.** Evaluate whether each capability improves delivery, reliability, or supportability.
- **Changing templates without compatibility planning.** Version interfaces and communicate migrations that affect downstream teams.

## Exam focus

- Describe the relationship between a developer interface, automation, Kubernetes, and underlying infrastructure.
- Distinguish control-plane functions from node functions and application delivery work.
- Identify common platform capabilities and the controls needed for safe self-service.
- Explain why shared integrations, ownership, failure modes, and feedback signals matter.
- Evaluate architecture through developer outcomes and operational responsibilities.

## Summary

- A platform combines interfaces, automation, policy, runtime infrastructure, and operational feedback.
- Kubernetes components have distinct responsibilities across API, control plane, and worker nodes.
- Self-service exposes approved actions with explicit inputs, boundaries, and support ownership.
- Shared services improve consistency but require clear contracts and failure planning.
- Useful architecture makes routine work easier while keeping consequences and ownership visible.
