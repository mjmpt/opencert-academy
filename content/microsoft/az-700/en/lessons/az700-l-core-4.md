---
id: az700-l-core-4
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-core-4]
lang: en
title: "Diagnose and monitor Azure network health"
summary: "Choose Network Watcher diagnostics, Connection Monitor and network insights based on the scope and duration of the network problem."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/network-watcher/network-watcher-overview
    title: "Azure Network Watcher overview (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["provides a suite of tools to monitor, diagnose, view metrics"]
  - url: https://learn.microsoft.com/en-us/azure/network-watcher/network-insights-overview
    title: "Azure Monitor Network Insights (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["It also provides access to network monitoring capabilities like Connection monitor"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A retail platform team receives reports that checkout VMs in one region intermittently fail to reach a payment endpoint. The help desk has screenshots of a green VM health indicator, but no evidence about packet loss, route selection, or the responsible network component. The operations lead asks for a repeatable diagnosis and a monitoring view that can catch the next incident.
:::

## What you need to know

### Separate point-in-time diagnostics from ongoing monitoring

Azure Network Watcher provides network diagnostics and monitoring capabilities for Azure virtual network resources. Its tools answer focused questions about a specific flow or interface. Azure Monitor collects and presents operational telemetry, while network insights surfaces resource health, connectivity and traffic context in the Azure portal. The exam expects you to select the tool that matches the symptom, not treat every monitoring blade as interchangeable.

IP flow verify evaluates an NSG decision for a specified interface and packet tuple, including source, destination, protocol and ports. It can name the rule that produced the decision. It cannot prove that the destination application is listening or that a firewall appliance permits the flow. The Next hop diagnostic resolves the route target Azure will use for a destination from a VM interface. Use it to distinguish a path toward the internet, a gateway, an NVA, or an unreachable target.

Connection troubleshoot tests connectivity from an Azure VM to a target. It can help identify a connectivity failure along the tested path. Connection Monitor provides continuous monitoring between configured endpoints and reports measures such as packet loss and latency. It is the better fit when the requirement is to observe a connection over time and detect degradation, rather than run one diagnostic at the moment of a ticket.

Packet capture records network traffic for deeper protocol analysis when simpler diagnostics do not explain a failure. It can produce sensitive data, so limit the scope, duration and access to captures under the organization's incident procedure. A flow log provides metadata about network flows for later analysis and trends. It is not a packet capture and does not contain application payloads.

### Use network insights for resource context

Network insights brings together views for network resources and their connectivity or traffic information. A topology view can help an operator understand relationships among resources and regions. The view is an operational aid, not a substitute for checking effective routes or security policy. If a visualization suggests a path, confirm the route and policy at the resources that actually forward or filter packets.

Network health, resource metrics, diagnostic results and logs have different time horizons. A health signal may report a platform or resource condition. A metric can show a change in throughput or connection behavior. A diagnostic tool tests a specified flow. A log records events or flow metadata over time. Correlate timestamps and resource identifiers before drawing conclusions from multiple views.

Azure Monitor for Networks and Network Watcher complement one another. Network Watcher supplies targeted network diagnostics and connection monitoring. Azure Monitor provides broader metric and log analysis and alerting. Network insights can provide resource-level visualization. Choose the most direct signal for the incident, then use centralized monitoring to detect recurrence and alert the owning team.

### Build a useful diagnostic sequence

Start with a precise five-tuple when applicable: source address, source port, destination address, destination port, and protocol. Establish whether name resolution is involved by testing the resolved target address. Check the effective route for the source interface. If the route is correct, test the security rules. If the packet is allowed and routed, inspect the firewall or NVA logs and then the destination listener. Test the return path as well.

A diagnostic result is only as good as its inputs. IP flow verify can report an NSG decision only for the specified interface and flow direction. A test to an IP address does not test DNS. A connection monitor endpoint using a hostname can incorporate name resolution, depending on its configuration and agent behavior. Record whether the target was an IP address or fully qualified domain name so future comparisons are valid.

## How it works in practice

The checkout VM at 10.70.2.8 connects to a payment API at 198.51.100.40 on TCP port 443. First, the operator confirms the application resolved the expected endpoint address. In Network Watcher, the engineer runs IP flow verify on the VM NIC with outbound direction, TCP protocol, local address 10.70.2.8, local port 51000, remote address 198.51.100.40 and remote port 443. If the tool identifies an NSG deny, the team reviews the named rule and its priority before changing policy.

Next, the operator uses Next hop for 198.51.100.40. If it reports a virtual appliance, the team checks the NVA route and logs. If it reports Internet, the team checks the expected egress design and outbound policy. If the next hop is unexpected, inspect the subnet route table and effective routes before changing the NSG. A security rule cannot correct a wrong route.

For ongoing observation, the team creates a Connection Monitor test from representative application VMs to the payment endpoint. It tracks reachability and performance over time. The team chooses a test frequency and alert threshold based on its service objective, then routes alerts to the on-call group. A short point-in-time successful test should not clear an incident if the reported failure is intermittent.

A useful incident record includes the test source, target, protocol, port, time window, route result, NSG result, monitoring graph and any NVA log reference. That evidence lets a second engineer reproduce the diagnosis. It also distinguishes a network path failure from a payment service outage or a DNS change.

| Tool or view | Main question | Typical evidence |
| --- | --- | --- |
| IP flow verify | Did an NSG rule allow or deny this flow? | Decision and matching rule |
| Next hop | Where does Azure route this destination? | Selected next-hop type and address |
| Connection troubleshoot | Can this source reach the specified target now? | Connectivity assessment and issue clues |
| Connection Monitor | Does connectivity remain healthy over time? | Reachability, latency, packet loss and path view |
| Network insights | What resource and topology context helps explain the issue? | Resource view, topology and diagnostic entry points |
| Packet capture | What packets are present at the selected interface? | Protocol-level capture for scoped analysis |

:::predict The checkout VM reports intermittent TCP 443 failures, IP flow verify allows the specified outbound tuple, and Next hop selects the expected virtual appliance. Which evidence should the team collect next to distinguish a transient path problem from an application outage?
Run Connection Monitor from representative checkout VMs to the payment endpoint over a useful observation window, and correlate its reachability, latency, and packet-loss results with the appliance logs and application timestamps. The allowed NSG decision and expected route narrow the remaining question, but neither proves that the appliance forwarded the flow or that the payment listener responded. A single successful Connection troubleshoot result also cannot rule out intermittent loss. Keep the test endpoint and protocol consistent, record whether it uses a hostname or address, and compare the same time range across monitoring and service logs. If monitoring shows a stable path while application errors continue, the application owner can investigate listener or dependency health. If degradation aligns with appliance events, the network team has a focused path issue to investigate.
:::

:::warning Common pitfalls
- Using IP flow verify to prove end-to-end application health. It reports a security-rule decision, not listener state.
- Running Next hop when the problem is an NSG deny. It reports routing, not rule evaluation.
- Using a single connection troubleshoot test for an intermittent issue. Configure ongoing monitoring for repeated observation.
- Treating a topology visualization as proof of the selected route. Confirm effective routes at the source interface.
- Confusing flow logs with packet capture. Flow records are metadata and do not show application payloads.
- Comparing monitoring data from different time ranges or targets. Align endpoint, protocol and timestamp before correlating.
:::

:::exam-lens Exam focus
- Match IP flow verify to NSG allow or deny questions.
- Match Next hop to route selection questions.
- Distinguish point-in-time troubleshoot tests from continuous Connection Monitor tests.
- Use network insights for topology and resource context, then verify route and policy directly.
- Select packet capture when protocol-level evidence is needed and control capture scope.
:::

## Summary

- Network Watcher tools inspect specific connectivity and routing questions.
- Connection Monitor is designed for ongoing endpoint monitoring.
- Network insights provides resource and topology context for operators.
- Metrics, flow logs, diagnostics and packet captures represent different evidence.
- A reproducible investigation records endpoints, protocol, time, route and security findings.
