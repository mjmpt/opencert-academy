---
id: otca-l-021
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-3.2
lang: en
title: Choosing an OpenTelemetry Collector deployment pattern
summary: Match agent, sidecar, and gateway deployments to telemetry location, ownership, and processing needs.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/collector/deploy/
  title: Deploy the Collector (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - single binary
  - Agent deployment pattern
  - Gateway deployment pattern
- url: https://opentelemetry.io/docs/collector/architecture/
  title: Collector architecture (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - receive telemetry, process it, and export
  - Running as an agent
  - Running as a gateway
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

A regional hospital group has applications on virtual machines and Kubernetes nodes. Its security team wants credentials and filtering managed centrally, while application teams need telemetry to keep flowing during brief network interruptions. The platform team must select Collector deployment patterns that fit both requirements without placing one central process on every application host.

## What you need to know

### Deployment is a placement decision

The OpenTelemetry Collector is a binary that can receive, process, and export telemetry. Deployment describes where instances run and how applications reach them. It does not change the basic pipeline model: receivers accept or obtain data, processors may modify it, and exporters send it onward. The deployment choice affects network paths, failure boundaries, configuration ownership, and the number of components the team operates.

Two common patterns are agents and gateways. An agent runs close to the application, such as a process on a virtual machine, a DaemonSet on Kubernetes nodes, or a sidecar in a pod. A gateway is a shared Collector tier that receives telemetry from agents or instrumented applications and forwards it to one or more backends. Many environments combine them. An agent can attach local host information or buffer a short outage, while a gateway can centralize filtering, routing, or exporter credentials.

There is no rule that every deployment needs both tiers. A small environment may send application telemetry directly to a gateway. A node-level agent may be sufficient when its job is simple and the backend is reachable. The decision should follow the data path and operational constraints, rather than a blanket preference for more layers.

### Agent placement and responsibility

An agent is useful when telemetry originates near the machine or pod and local collection matters. A node agent can collect host-level signals and receive telemetry from multiple workloads on that node. A sidecar places a Collector container in the workload pod, which can isolate that workload's Collector lifecycle and configuration. A process agent on a virtual machine can be managed as a service alongside other host services.

Nearby placement reduces the distance between application and receiver. It may support collection during a brief route interruption, depending on components and queues. Local placement does not guarantee durable buffering. Check queue and storage configuration before promising outage tolerance.

Agents create operational costs. A node rollout touches each node, while sidecars add resource use to each pod. Configuration changes must reach the agents, and receiver endpoints must be scoped. Credentials held by an agent are present on its host or pod. Use least privilege and do not assume local placement makes a receiver private.

### Gateway placement and responsibility

A gateway is a shared service endpoint. It can apply common processing and routing before sending data to backends. Centralization makes it easier to manage backend credentials and policies in one tier, but it also creates a dependency. If all applications send to one gateway instance and it fails, many services can lose their export path. Production gateways therefore need suitable availability, capacity, and network controls.

Gateways are often deployed as a pool. Client configuration or a load balancer directs traffic to the pool. The team must understand the protocol and connection behavior. For OTLP over gRPC, a generic connection-level balancer may keep a long-lived connection attached to one backend. The official scaling guidance discusses using a gRPC-aware Layer 7 load balancer for this case. A deployment drawing that shows a load balancer is incomplete unless its behavior matches the traffic protocol.

Agent and gateway configurations can differ. The agent may receive from a local application and export to a gateway. The gateway may receive OTLP and export to storage. The gateway does not automatically know which application or host produced telemetry; resource attributes and propagated context must be retained through the pipeline. Choose components and processors that preserve the data needed by downstream queries.

### Compare common patterns

| Pattern | Placement and scope | Useful when | Main operational concern |
|---|---|---|---|
| Host or node agent | One Collector near a host or node | Collecting host signals and serving local workloads | Rollout and configuration across nodes |
| Sidecar | Collector container alongside one application pod | Per-workload isolation or pod-local routing | Extra container resources and lifecycle |
| Gateway | Shared service receiving from many senders | Central processing, routing, or credentials | Availability, capacity, and traffic distribution |
| Direct to backend | Application or agent exports without a gateway tier | Small, simple paths with suitable backend access | Credentials and backend settings spread to senders |

These are patterns, not mutually exclusive products. A node agent can forward to a gateway. A sidecar can forward to a regional gateway. The team can also split signals if their operational needs differ, provided configuration, ownership, and context remain clear.

## How it works in practice

Suppose the hospital runs a Collector agent on each Kubernetes node and a gateway pool in the regional cluster. The agent receives application OTLP locally, adds a node identity, and exports to the gateway. The gateway routes the data to approved backends. First, document the path and owners: application to node agent, agent to gateway service, gateway to backend. This reveals where firewall rules, certificates, and alerts belong.

Next, keep the example pipeline minimal and valid for a traces signal. The snippets below illustrate component roles, not a complete production configuration. The actual deployment must include the receiver, exporter, and service pipeline sections supported by the selected distribution.

```yaml
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317
exporters:
  otlp/gateway:
    endpoint: otel-gateway.observability.svc:4317
    tls:
      insecure: false
service:
  pipelines:
    traces:
      receivers: [otlp]
      exporters: [otlp/gateway]
```

The node agent listens on its pod network interface in this example. In a real cluster, restrict access with network policy or bind to an appropriate interface. Configure TLS and authentication according to the Collector components and platform identity controls in use. Do not copy a sample endpoint without confirming name resolution and certificate names in the target environment.

Then deploy the gateway tier independently. Its configuration should accept only intended senders, apply the shared processing needed by policy, and export to the approved backend. Observe receiver errors, queue behavior, memory, and exporter failures during a staged rollout. A successful readiness probe only shows that the process is ready under its probe conditions. It does not prove that the backend accepts data or that all telemetry signals are preserved.

For a small virtual-machine estate, the same reasoning applies without Kubernetes. Install an agent service on each host if host collection or local collection is required. Configure it to send to a gateway hostname backed by a redundant service. If the fleet is small and the backend can safely accept direct exports, the gateway may not be justified. Record the credential boundary and failure behavior before removing a tier.

### Rollout and failure boundaries

Use a staged rollout. Start with a canary node or noncritical workload. Compare received and exported telemetry where available, inspect errors, and verify representative traces in the backend. Expand in batches and retain a rollback path. A configuration that parses can still point to the wrong service or drop a signal because pipeline type and component capabilities do not match.

Plan for process restarts and node replacement. Reproduce agent configuration as hosts or pods are recreated. Monitor gateway replica health and capacity. Confirm whether a local queue survives process or node loss, and describe outage behavior accurately.

## Common pitfalls

- **Treating a gateway as automatically highly available.** Run multiple instances or provide a documented recovery plan, and verify traffic distribution.
- **Putting every function in one central tier.** Local host collection may require agents even when processing is centralized.
- **Adding sidecars without sizing pods.** Include Collector CPU and memory in workload requests and capacity review.
- **Assuming queues are durable.** Verify queue type and storage behavior before promising delivery through restarts.
- **Using a load balancer without checking protocol behavior.** Confirm how it handles long-lived OTLP gRPC connections.
- **Exposing an agent receiver broadly.** Restrict who can send telemetry and protect credentials at each placement boundary.

## Exam focus

- Distinguish an agent's near-workload role from a gateway's shared-service role.
- Select node, sidecar, or central placement based on collection scope and ownership.
- Recognize that combining agents and gateways is a valid architecture.
- Identify availability, network, credentials, and resource consequences of placement.

## Summary

- Collector deployment patterns describe where instances run and how telemetry reaches them.
- Agents collect near workloads; gateways provide a shared processing and export tier.
- A deployment can combine both patterns or use one tier when it meets the requirements.
- Placement affects ownership, failure boundaries, capacity, credentials, and network policy.
- Validate protocol-aware traffic distribution and real export behavior during rollout.
