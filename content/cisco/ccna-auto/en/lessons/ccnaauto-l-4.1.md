---
id: ccnaauto-l-4.1
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-4.1, ccnaauto-4.2, ccnaauto-4.3]
title: "Choose an application deployment location and form"
summary: "A monitoring application must continue to collect data during a WAN interruption and send only summaries to a central service."
scenario: "A monitoring application must continue to collect data during a WAN interruption and send only summaries to a central service. The team is comparing edge, private cloud, public cloud, hybrid cloud, virtual machine, bare metal, and container deployments."
sources:
  - url: https://www.cisco.com/site/us/en/learn/topics/computing/what-is-edge-computing.html
    title: "What Is Edge Computing? Cisco"
    checked: 2026-12-19
    expect: ["Benefits of edge computing", "reduces latency"]
  - url: https://developer.cisco.com/docs/intersight/
    title: "Intersight API Overview"
    checked: 2026-12-19
    expect: ["physical and virtual infrastructure", "Cisco UCS"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
A monitoring application at a remote facility must keep collecting local sensor data when the WAN is unavailable. It sends summaries to a central dashboard when connectivity returns. The operations team must choose where to run the application and how to package it. The choice affects latency, connectivity, hardware ownership, resilience, and how the team patches and scales the service.
:::

## What you need to know
### Edge computing places processing near the source
Edge computing runs compute and storage close to where data is generated or used. A local application can respond to sensors or equipment without sending every event to a distant data center first. This can reduce latency and WAN traffic. It can also keep selected functions available during a link outage. Cisco describes edge benefits including faster local decisions and reduced dependence on continuous high-bandwidth connectivity.

Edge does not mean “no cloud.” A common architecture runs latency-sensitive collection and filtering locally while a cloud service handles fleet-wide analytics, reporting, or model updates. Define what the application does during disconnection, what it buffers, how long storage lasts, and how it reconciles data after reconnection. Duplicate events, clock drift, limited local disk, and delayed policy updates need explicit handling.

Local placement adds operational responsibilities. Remote sites may have constrained power, cooling, physical access, and support. A good design provides central monitoring, authenticated remote administration, consistent patching, and a tested recovery process. Do not select edge deployment solely because a workload handles a large data volume. Measure latency sensitivity, data transfer cost, privacy requirements, and outage impact first.

### Cloud deployment models describe ownership and location
Public cloud services run on infrastructure provided by a cloud provider and are consumed over a service interface. The provider operates the underlying facilities and managed components according to the service model. The customer still owns workload configuration, identity, data handling, and application security responsibilities.

Private cloud provides cloud-style resource pooling and self-service for one organization, often on infrastructure dedicated to that organization. It can support control over placement, network integration, and data locality, but the organization may operate more of the stack. A data center is not automatically a private cloud; automation, pooling, and service management matter.

Hybrid cloud connects private and public cloud environments so workloads or data can use both. This can support local control with elastic public capacity, but it introduces identity, networking, data movement, observability, and policy coordination needs. Plan for where state is authoritative and what happens if one environment cannot reach another.

Edge describes a placement pattern near the data source, not a mutually exclusive ownership model. An edge node can be owned by the enterprise, managed as a private cloud extension, or connected to public cloud services. The same application can have an edge component and a central component. Choose location per component based on response time, connectivity, data residency, cost, and operations.

| Model | Typical location and owner | Design questions |
| --- | --- | --- |
| Public cloud | Provider-operated environment | Which services, region, identity, and data controls apply? |
| Private cloud | Dedicated organizational environment | Who operates capacity, lifecycle, and recovery? |
| Hybrid cloud | Connected private and public environments | How are identity, data, and network failures handled? |
| Edge | Near the users, devices, or data source | What continues locally during WAN loss? |

### Bare metal, virtual machines, and containers package workloads differently
Bare-metal deployment runs an application directly on a physical server's operating system without a hypervisor guest layer. It can provide direct access to hardware and predictable allocation, but the application environment is tied more closely to that host. Capacity expansion, isolation, and replacement require server-level planning. Multiple independent applications on one operating system can also create dependency conflicts.

A virtual machine runs a guest operating system on a hypervisor. It gives the workload an isolated operating-system environment and can package different guest operating systems on shared physical infrastructure. VM images can be provisioned and backed up as units. The team must manage guest patches, image size, hypervisor capacity, and VM lifecycle. A VM is not automatically portable if it depends on special hardware, network attachment, or environment-specific configuration.

A container packages an application and its user-space dependencies while sharing the host operating-system kernel. Containers can start quickly and provide a repeatable application image. They do not contain a separate kernel in the same way a full VM does. The host still needs compatible runtime and kernel features. Containers require careful image provenance, patching, resource limits, secrets, network policy, and persistent storage design.

An image is a packaged template. A running container is an instance created from an image. Changing a running instance manually can make it differ from the image and disappear at recreation. Build a new versioned image through the development pipeline and deploy it using configuration. Do not store durable data only in a container's writable layer. Use a volume or external service according to the deployment design.

### Match the form to the application boundary
A legacy application that requires a specific operating system or kernel extension may fit a VM or bare metal. A simple stateless API worker may fit a container. A high-throughput packet application may need direct hardware resources, but that is a measured requirement rather than a default. A remote sensor collector may run in a small VM or container at the edge, with durable buffering on a local disk or service.

Consider operational ownership. Who builds the image or VM template? Who applies security updates? Who can restart or restore the workload? Can the team observe health when the site is offline? How are credentials rotated? How is data replicated or deleted? Deployment packaging does not replace operational design.

Test failure behavior, not just normal launch. Disconnect the WAN, restart the host, run out of local disk, expire a credential, and deploy a new version in a lab. Check startup time, recovery, duplicate data handling, and safe rollback. For edge, include remote recovery because a technician may not be present. For cloud, verify region outage and access controls. For containers, ensure an orchestrator's restart policy does not create an uncontrolled crash loop.

## How it works in practice
For the remote monitoring application, place acquisition and a bounded local buffer at the site. On reconnection, send idempotent batches with event timestamps and a unique key so the central service can detect duplicates. Keep centralized dashboards and fleet administration in the selected cloud environment. If the collector is a container, persist the buffer on an explicit volume and expose only the required port. If the device hardware or local operating environment requires more isolation, package it in a VM. Select edge placement because response and outage behavior require it, not because containers are fashionable.

:::warning Common pitfalls
- Treating edge, private cloud, and public cloud as mutually exclusive labels.
- Assuming edge eliminates the need for cloud connectivity or central operations.
- Selecting a deployment model without testing WAN-loss behavior.
- Confusing a container image with a running container instance.
- Storing persistent data only inside a container's writable layer.
- Assuming VMs or containers remove patching and security responsibilities.
- Choosing bare metal for performance without measuring workload requirements.
:::

:::exam-lens Exam focus
- Explain why local processing can reduce latency and WAN dependence.
- Compare private, public, hybrid, and edge placement by ownership and connectivity.
- Distinguish bare metal, VM, and container isolation and packaging.
- Match workload requirements to a deployment form and location.
- Identify buffering, persistence, lifecycle, and recovery concerns.
:::

:::predict A telemetry collector at a wind farm buffers readings during a three-hour WAN outage. Its service owner proposes moving all processing to the central public cloud because the dashboard is already hosted there. Site logs show that local alarms continued, but a cloud-only prototype missed alarms until connectivity returned. The private cloud team says its cluster is too far away to meet the local response target. The field devices have limited storage, and the current edge host has a persistent disk plus scheduled patch windows. Which deployment decision fits the evidence, and what boundary should remain centralized?
Keep time-sensitive collection, alarm evaluation, and bounded buffering at the edge, with explicit disk limits and recovery tests. Send summaries and fleet-level reporting to the central service when the WAN returns. The prototype demonstrates that cloud-only placement misses the local response requirement, while the private cluster does not meet the stated latency target. Edge placement does not remove patching or capacity duties, so retain the planned patch window and monitor buffer utilization.
:::

## Summary
- Edge places processing near data and can support local response during connectivity loss.
- Public, private, and hybrid cloud describe ownership and connected environments.
- Bare metal, VMs, and containers provide different isolation and lifecycle tradeoffs.
- Package the application according to hardware, operating system, persistence, and operations needs.
- Test outages, recovery, updates, and rollback in the deployment environment.
