---
id: otca-l-019
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-2.7
lang: en
title: Select and operate an OpenTelemetry agent
summary: Choose an agent deployment for local telemetry collection, understand its data path, and assess its operational
  trade-offs.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/collector/architecture/
  title: OpenTelemetry Collector architecture
  checked: '2026-12-13'
  expect:
  - Data receiving, processing, and exporting are done using pipelines
  - The same receiver can be included in multiple pipelines and multiple pipelines can include the same exporter
- url: https://opentelemetry.io/docs/collector/deploy/agent/
  title: Agent deployment pattern
  checked: '2026-12-13'
  expect:
  - The signals are sent to a Collector instance that runs alongside the application or on the same host
  - Limited scalability for teams and infrastructure resources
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

A regional hospital runs a scheduling service on several virtual machines. Its security team will not allow application processes to send telemetry directly to a public vendor endpoint. The platform team proposes a Collector agent beside each service, with agents forwarding data to a controlled backend. You need to explain the data path and identify when this pattern becomes difficult to operate.

## What you need to know

### Agent role

An OpenTelemetry Collector is a process that receives, processes, and exports telemetry. In an agent deployment, the Collector runs alongside an application or on the same host. The application SDK sends telemetry to that local or nearby Collector. The agent then forwards the data to one or more backends, or to another Collector tier.

This arrangement separates application instrumentation from backend credentials and endpoint details. The application can send to a stable local endpoint while platform administrators control the next hop. The agent can also provide a point for processing before export. An agent is still a Collector instance, so it uses the same component and pipeline model as other Collector deployments.

### Pipeline flow

A pipeline is configured for a signal type: traces, metrics, or logs. It names receivers, optional processors, and exporters. A receiver accepts or obtains telemetry. Processors run in order and may modify or drop data. Exporters send resulting telemetry onward. All configured components must support the pipeline's signal type. A mismatch causes a configuration loading error.

The receiver does not decide the final destination. It hands data into the pipeline, and the exporter controls the destination. A single receiver can be referenced by multiple pipelines. This can be useful when the same incoming signal needs different processing or destinations, but it can also duplicate exported data. Confirm the intended routing before reusing a receiver.

### Why run an agent

The agent pattern offers a clear relationship between an application or host and its local Collector. A team can keep the first telemetry hop within a host or cluster boundary. This can simplify local routing and reduce the need for every application team to know backend-specific configuration. The application still needs the SDK or another telemetry producer configured to use the Collector endpoint.

The local Collector can act as a controlled boundary. For example, an administrator can put network policy around the agent's outbound connections and keep backend credentials out of application configuration. This depends on the actual deployment and configuration. Merely installing a Collector does not secure the receiver or validate that sensitive fields are removed. Review access controls, TLS settings, data handling, and component configuration separately.

### Trade-offs and growth

An agent often provides a straightforward starting point. It also creates many Collector instances as the number of hosts or services grows. Each instance needs deployment, configuration, updates, health monitoring, and enough local resources. Different host configurations can drift. Teams may find a one-to-one mapping inflexible when the topology or processing rules evolve.

A gateway pattern centralizes a receiving endpoint in one or more Collector instances. Applications or agents send to that endpoint. A gateway can simplify shared processing and backend routing, but it becomes an infrastructure service that needs capacity, availability, access controls, and network reachability. Agents and gateways are not mutually exclusive. A two-tier deployment can use host agents for local collection and gateways for central processing.

## How it works in practice

Suppose the scheduling service exports traces over OTLP HTTP to an agent listening on the host. A minimal configuration needs an OTLP receiver, a trace pipeline, and an exporter available in the Collector distribution. The following illustrates the relationship; the actual exporter endpoint and credentials are environment-specific.

```yaml
receivers:
  otlp:
    protocols:
      http:
        endpoint: 127.0.0.1:4318

exporters:
  otlp/central:
    endpoint: telemetry-gateway.internal:4317

service:
  pipelines:
    traces:
      receivers: [otlp]
      exporters: [otlp/central]
```

The loopback bind limits which network interfaces accept connections on a host. It is appropriate only when the application shares that network namespace and can reach the address. A container or Kubernetes pod may have a different network boundary, so verify how the process resolves and reaches the endpoint. Do not copy a loopback address into a remote client configuration and expect it to refer to the agent host.

First, identify the installed Collector distribution and version, then check whether it contains the configured receiver and exporter. Component names in configuration are not proof that the executable includes those components. Next, check the trace pipeline's receiver and exporter signal compatibility. Start the Collector with the intended configuration and inspect startup output. The configuration must load before a pipeline can process data.

Then configure the application SDK to send OTLP to the agent's reachable endpoint. Send a test request through the service and confirm that a trace appears in the intended backend. If the Collector starts but no trace appears, check each handoff: application exporter endpoint, network path to the receiver, receiver protocol, pipeline signal name, processor behavior, exporter endpoint, and backend acceptance. A running process alone does not demonstrate end-to-end delivery.

For host fleets, manage the agent configuration as a versioned deployment artifact. Roll out a change to a small group first, observe both Collector health and telemetry volume, then expand. Track the deployed version and configuration hash. A rollback should restore a known working configuration and binary. Do not use a production incident as the first validation of a shared receiver or exporter change.

## Comparison

| Pattern | Where the first Collector runs | Main operational strength | Main operational cost |
| --- | --- | --- | --- |
| Agent | Beside an application or on its host | Local, clear application-to-Collector path | Many instances to configure and maintain |
| Gateway | As a central service reached by applications or agents | Shared processing and backend routing | Central capacity and availability must be managed |
| Agent plus gateway | Local agents forward to central Collectors | Keeps local collection while centralizing shared work | More tiers, network paths, and failure points |

## Common pitfalls

- Binding the receiver to loopback when the application runs in a separate network namespace. Verify reachability from the application environment.
- Assuming any Collector binary includes every component. Check the distribution's component list before deployment.
- Defining an exporter without referencing it from a pipeline. Components are configured separately from pipeline wiring.
- Reusing one receiver across pipelines without checking whether this causes duplicate delivery or different processing.
- Treating a healthy process as proof of delivery. Confirm telemetry reaches the backend.
- Scaling agents across a fleet without configuration management. Version and roll out agent settings consistently.

## Exam focus

- Recognize an agent as a Collector running alongside an application or on the same host.
- Trace telemetry from SDK to receiver, through optional processors, and to exporter destinations.
- Compare the simpler local mapping of agents with the shared endpoint and operational responsibilities of gateways.
- Identify when scale or changing deployment requirements make a one-to-one agent mapping harder to maintain.
- Remember that signal compatibility and component availability affect whether configuration loads.

## Summary

- An agent is a Collector instance deployed beside an application or on the same host.
- The application sends to the agent, which routes telemetry through configured pipelines.
- Pipelines connect receivers, optional processors, and exporters for a signal type.
- Agents can separate application telemetry from backend-specific routing, subject to correct security configuration.
- Large fleets add configuration and lifecycle work, so evaluate gateway or hybrid patterns as needs change.
