---
id: saa-l-3.4b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: en
title: "Edge and hybrid networking: CloudFront, Global Accelerator, load balancer choice, VPN and Direct Connect"
summary: "Choose separate edge and hybrid network paths and verify traffic, readiness and failover for each."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront?"
    checked: 2026-12-23
    expect: ["edge location", "origin"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator?"
    checked: 2026-12-23
    expect: ["static ip", "anycast"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/about-endpoint-groups-traffic-dial.html
    title: "Use traffic dials to adjust traffic flow to Regions"
    checked: 2026-12-23
    expect: ["traffic dial", "new connections"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html
    title: "Tunnel options for AWS Site-to-Site VPN"
    checked: 2026-12-23
    expect: ["1.25 gbps", "5 gbps", "transit gateway"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html
    title: "AWS Direct Connect Resiliency Toolkit"
    checked: 2026-12-23
    expect: ["maximum resiliency", "failover test"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/monitoring-cloudwatch.html
    title: "Monitor AWS Direct Connect with CloudWatch"
    checked: 2026-12-23
    expect: ["connectionstate", "connectionbpsingress"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html
    title: "AWS CLI reference: directconnect describe-connections"
    checked: 2026-12-23
    expect: ["connectionstate", "bandwidth"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
    title: "AWS PrivateLink concepts"
    checked: 2026-12-23
    expect: ["endpoint network interfaces", "endpoint policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Three traffic paths have three different deadlines
A parts supplier publishes its web catalog globally, serves a TCP integration used by distributors, and sends five decimal terabytes of warehouse records to AWS each day. Customers need responsive image downloads. Distributors allowlist fixed entry addresses and want to reconnect if a Region fails. The warehouse team wants data to arrive by the morning processing window even during a connectivity incident.
:::

## Pick the edge service from the protocol and the entry point

| Requirement | Option | Verification |
|---|---|---|
| Deliver reusable HTTP objects near viewers | Amazon CloudFront | Cache behavior, origin requests and client response time |
| Present fixed global IP addresses for supported applications | AWS Global Accelerator | Entry addresses, endpoint readiness and a successful new connection after failover |
| Route HTTP requests by hostname or path within a Region | Application Load Balancer | Listener rule and target health for each path |
| Carry a TCP flow to a Regional target with a fixed-address requirement | Network Load Balancer | Listener protocol, addresses and a real client connection |
| Expose one private service to another VPC | An appropriate AWS PrivateLink endpoint | DNS resolution, endpoint policy where supported, and permitted service requests |

CloudFront caches eligible HTTP responses close to viewers. A product image with a version in the URL can use a longer cache lifetime. A signed-in order status response needs an appropriate behavior and authorization. Measure cache hits and origin load independently because low latency for one cached object does not tell you how an uncached request performs. Use an ALB behind the edge when the application needs HTTP routing to multiple target groups.

A Global Accelerator standard accelerator offers static anycast entry addresses. The AWS network routes relevant traffic to a Regional endpoint according to endpoint health, client location and accelerator configuration. This can suit the distributors' fixed global address requirement for TCP. It does not provide an HTTP response cache. Test both static addresses and a fresh client connection from a representative distributor network. A client with a long-running TCP connection can still need to reconnect after an endpoint becomes unavailable. Include that client behavior in the time measurement.

A traffic dial controls the percentage of traffic that would already be routed to one Regional endpoint group. It is not a percentage of every request received by the whole accelerator. When the team changes it, the setting applies to new connections and existing connections are not terminated to move traffic. In a sandbox, compare where a new connection goes with where a previously established connection continues to run. Confirm that endpoint health and the application path agree. Changing the traffic dial cannot correct an endpoint that does not implement the required application protocol.

## Size the hybrid link using usable throughput

At five decimal terabytes per day, the average network traffic for the payload alone is about 463 megabits per second when distributed over 24 hours. If transfers are permitted only during a six-hour window, the average is about 1.85 gigabits per second before overhead. The second number is the relevant minimum for the warehouse deadline. Observe the source disk, protocol overhead and retries. A connection includes other applications that might use part of its bandwidth during the same window. Budget for catch-up transfers after disruptions and test the backup capacity with the actual dataset.

AWS Site-to-Site VPN can provide a backup or primary path according to the latency and capacity requirements. Each connection includes two tunnels. Test them individually and check independent equipment or connectivity if the requirement includes surviving an on-premises device failure. The [AWS VPN tunnel guide](https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html) documents up to 1.25 Gbps for a standard tunnel and up to 5 Gbps for an eligible Large Bandwidth Tunnel attached to Transit Gateway or Cloud WAN. Published maxima and usable transfer rate can differ. The selected attachment topology, available bandwidth and routing policy determine which backup design meets the six-hour window.

AWS Direct Connect can provide dedicated connectivity with capacity chosen for the workload. Use the [Resiliency Toolkit](https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html) to compare connection redundancy models and rehearse failover. Two circuits with a shared location, device or provider path can still fail together. Inspect the physical path, virtual interface and routing state, then test the redundant route from a warehouse client. When replacing an internet-based VPN with Direct Connect as the normal data path, verify the organization's traffic protection requirements separately from the physical capacity.

## Inspect the connection metadata in the change window

The [AWS CLI describe-connections reference](https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html) documents the connection state, port bandwidth and location returned for each connection. This read-only version selects a sandbox connection. Replace the illustrative ID and use the owning Region.

```bash
aws directconnect describe-connections --region eu-west-1 \
  --connection-id dxcon-01234567 \
  --query 'connections[].{Id:connectionId,State:connectionState,PortBandwidth:bandwidth,Location:location}' \
  --output json
```

This simulated projection shows the connection state and a nominal port bandwidth. The location is an illustrative code. The result does not report the usable bandwidth for a warehouse transfer or the state of a virtual interface.

```json
[
  {"Id":"dxcon-01234567","State":"available","PortBandwidth":"10Gbps","Location":"example-dx-site"}
]
```

Compare the two circuits before an approved failover rehearsal. For the physical path, the CloudWatch `ConnectionState` metric is one when a connection is up and zero when it is down. Check virtual interface health and the BGP routes the on-premises router sends and receives for the AWS destination. Then transfer a known bundle of warehouse records and measure its byte count, elapsed time and verified completion. Re-run the same transfer on the redundant path or measure a representative sample to estimate catch-up time. Capture the route selected and the time at which the application is usable again.

Suppose the backup route is usable after two minutes but only sustains 700 megabits per second. It would take over fifteen hours to move the full daily payload at that rate. Reconnecting quickly would satisfy a short network availability objective while still missing the warehouse's morning deadline. Test a fallback that moves the critical records first and only sends the remainder when capacity permits. Use each group's verified completion time as a separate outcome in the continuity plan.

## Use private service access where broader routing is unnecessary

If a workload in another VPC only needs the distributor validation service, an interface endpoint backed by an appropriate PrivateLink configuration can give access to a service without opening full VPC-to-VPC connectivity. Provision endpoint network interfaces in the required subnets and verify the DNS names the application resolves in each network. Check who can use the endpoint and how the service identifies permitted callers. A successful response from the private endpoint should remain distinguishable from a response routed across a broader connection such as a Transit Gateway attachment.

The edge and warehouse paths can fail independently. Simulate an endpoint becoming unavailable, verify that a new distributor connection reaches the recovery Region, and compare the time with the partner requirement. In the hybrid rehearsal, test the backup transport with the expected traffic volume. Close the ticket with the observed application behavior and separate measurements for routing, reconnect and transfer time.

:::exam-lens Match the bottleneck to the path
CloudFront caches HTTP content. Global Accelerator provides static entry points and routes new connections to regional endpoints. Site-to-Site VPN and Direct Connect connect networks, while PrivateLink gives access to a selected service. Verify actual throughput and path diversity before relying on a backup link for a deadline.
:::
