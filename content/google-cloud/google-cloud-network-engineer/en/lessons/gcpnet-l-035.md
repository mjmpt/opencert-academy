---
id: gcpnet-l-035
exam: google-cloud-network-engineer
objective_ids:
- gcp-nw-5.3
lang: en
title: Trace a failed path with Network Intelligence Center
summary: Combine Connectivity Tests, Network Topology, and Performance Dashboard to separate configuration reachability
  from observed network performance.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-intelligence-center/docs/connectivity-tests/concepts/overview
  title: Connectivity Tests overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - simulates the expected forwarding path of a packet
  - For continuous monitoring of connectivity and packet loss, use Performance Dashboard
- url: https://cloud.google.com/network-intelligence-center/docs/network-topology/concepts/overview
  title: Network Topology overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Network Topology shows the Cloud VPN gateway connections
- url: https://cloud.google.com/network-intelligence-center/docs/performance-dashboard/concepts/overview
  title: Performance Dashboard overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - latency
  - packet loss
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
---

:::brief Scenario
A media company moved a transcoding worker to a new subnet, and jobs can no longer reach a private storage service. The team sees no obvious outage in its VPN dashboard and asks whether the cause is a missing route, a firewall rule, or packet loss on a Google Cloud path. The network engineer needs a repeatable diagnostic that separates the configured forwarding path from live performance observations.
:::

## What you need to know

### Connectivity Tests model a defined path

Connectivity Tests simulates the expected forwarding path of a packet through supported Google Cloud network resources. A test describes a source, destination, and packet attributes such as protocol and port. The result can explain whether the modeled path is reachable and identify a configuration component that blocks or changes forwarding. The tool can analyze paths involving VPC networks, Cloud VPN tunnels, and VLAN attachments. Some scenarios also use live data-plane analysis, so read the test result details to understand which evidence applies.

A test is a model of a specific flow, not a generic verdict that two systems can communicate. A test for TCP port 443 from one VM to a destination does not prove that UDP works, that another subnet has the same route, or that the application is listening. Create tests that represent the actual client, destination, protocol, and port. If the endpoint is represented by a resource name, confirm that it resolves to the intended current resource.

Configuration analysis and live reachability have different limits. A simulated path can reveal a misconfigured route or firewall rule before a packet is sent. A reachability test from a supported source can provide additional evidence about actual data-plane behavior. Neither substitutes for application-level validation. Interpret the trace component by component and follow any unsupported or unknown segment with another tool or owner.

### Network Topology gives a service-level view

Network Topology visualizes VPC networks and their relationships to hybrid connectivity resources. It can display Cloud VPN gateway connections and associated metrics. This view is useful when the question is broad: which network or link changed, and where should a focused test begin? It can help an operator see resource relationships that are difficult to reconstruct from separate pages.

Topology is an orientation aid. It does not show every packet decision or guarantee that a particular VM can reach a particular service. A visible VPN relationship does not establish that the route for a workload subnet is exchanged. Use the topology to choose the relevant resources, then inspect routes, tunnel details, firewall policy, and a Connectivity Test for the exact flow.

### Performance Dashboard measures observed conditions

Performance Dashboard provides network performance views for Google Cloud, including latency and packet loss information for supported paths and time ranges. This helps answer whether performance changed over time or differs between regions. It is especially useful when a user reports slowness rather than a complete configuration failure.

Performance metrics describe observed network behavior at the dashboard's scope. They do not prove which application component caused delay, and they may not match the path of a custom overlay or third-party appliance. Check the selected project, region, endpoint, and time range. Compare the incident interval with a baseline and correlate the timing with deployments or network changes.

The tools answer different questions. Connectivity Tests evaluates a particular expected forwarding path. Network Topology shows network relationships and selected metrics. Performance Dashboard helps evaluate network latency and packet loss over time. A useful diagnosis combines them, then checks workload telemetry and application health.

| Tool | Use it to answer | Follow-up evidence |
|---|---|---|
| Connectivity Tests | Does the modeled source-to-destination flow have a viable path? | Verify the actual request and application listener |
| Network Topology | Which networks and hybrid resources are related? | Inspect exact routes and resource configuration |
| Performance Dashboard | Did measured latency or packet loss change? | Correlate with workload metrics and change times |

## How it works in practice

For the transcoding outage, collect one failing worker's resource identity, destination service address, protocol, destination port, and approximate UTC time. Record a successful worker for comparison if one exists. That control helps show whether the issue is specific to the new subnet rather than a service-wide failure. Avoid starting with a project-wide search that mixes unrelated paths.

Open Connectivity Tests in Network Intelligence Center and create a test from the affected worker to the storage endpoint using the protocol and port reported by the application. Review each segment in the result. If the trace identifies a missing route, inspect the effective route table for the source network and the destination prefix. If it identifies a firewall decision, inspect the policy hierarchy and target selection. If the modeled path appears viable, compare with a live test where supported and confirm logging or packet evidence for the same tuple.

Next, view Network Topology for the project and relevant region. Confirm that the worker network and hybrid or service connectivity resources are the expected ones. Inspect any VPN or interconnect relationship shown, but treat the diagram as a map. If the topology reveals an unexpected connection or changed resource, open that resource's detailed configuration and compare it with the approved design.

Then use Performance Dashboard for the incident time range. Compare latency and packet loss for the relevant supported path against the preceding baseline and, where useful, a healthy region. A spike aligned with a deployment may indicate a broader network event. Normal regional metrics do not rule out a bad subnet route, a denied packet, a host firewall, or an unhealthy storage application. Keep the scope of each conclusion clear.

Finally, have the application owner repeat the same request and verify a successful job operation. Capture the diagnostic test definition, relevant result, topology observation, performance time range, and application outcome in the ticket. If you changed configuration, rerun the test after the change and retain before-and-after evidence. This makes later regression analysis possible and prevents a dashboard screenshot from becoming the only incident record.

:::warning Common pitfalls
- **Treating a test result as a full application check.** Confirm the real request and service health with the application owner.
- **Using the wrong protocol or port in the test.** Derive the tuple from a failing request or service definition.
- **Reading Network Topology as a packet trace.** Follow the diagram with route and policy checks for the exact flow.
- **Looking at performance outside the incident window.** Align the dashboard time range with the reported failure and compare a baseline.
- **Assuming normal metrics rule out configuration errors.** A wrong route or firewall policy can affect one subnet without regional degradation.
- **Changing settings before recording the diagnostic result.** Preserve the initial test and configuration evidence for the change review.
:::

:::predict A Connectivity Test for the exact VM, destination and TCP port models a viable path. During the reported window, Performance Dashboard shows a regional latency increase, while Network Topology still shows the expected connectivity relationship. Does this prove the application is healthy, and what competing explanation should be tested?
No. The modeled path establishes expected configuration reachability, not that the live application accepted the request. The latency increase supports a performance problem, while an application listener, host policy or workload saturation remains plausible. Correlate a real request and timestamp with workload metrics and application logs, then compare a known healthy endpoint. Keep the topology view as context and do not treat it as per-flow proof.
:::

:::exam-lens Exam focus
- Match a diagnostic tool to a reachability, topology, or performance question.
- Build a Connectivity Test from the actual source, destination, protocol, and port.
- Use Network Topology to orient investigation of VPC and hybrid relationships.
- Use Performance Dashboard for measured latency and packet loss trends, then correlate with workload evidence.
:::

## Summary

- Connectivity Tests evaluates an expected path for a defined flow.
- Network Topology helps visualize VPC and hybrid resource relationships.
- Performance Dashboard shows supported network performance observations over time.
- Each result has a scope and should be paired with application validation.
- Record the flow, time range, result, and post-change outcome in the incident ticket.
