---
id: awsscs-l-024
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.3
lang: en
title: Secure hybrid paths and reduce unnecessary reachability
summary: Select private connectivity and segmentation controls for hybrid environments,
  then identify and remove paths that are not required.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: SCS-C03 Infrastructure Security task 3.3
  checked: '2026-12-13'
  expect:
  - Design secure connectivity between hybrid and multi-cloud networks
  - Identify unnecessary network access
- url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
  title: What is Amazon VPC?
  checked: '2026-12-13'
  expect:
  - Use a transit gateway
  - which acts as a central hub
  - Connect your VPCs to your on-premises networks using AWS Virtual Private Network
- url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
  title: What is AWS Site-to-Site VPN?
  checked: '2026-12-13'
  expect:
  - AWS Site-to-Site VPN
- url: https://docs.aws.amazon.com/vpc/latest/network-access-analyzer/what-is-network-access-analyzer.html
  title: What is Network Access Analyzer?
  checked: '2026-12-13'
  expect:
  - identify potential network paths that do not meet your specified requirements
- url: https://docs.aws.amazon.com/verified-access/latest/ug/what-is-verified-access.html
  title: What is AWS Verified Access?
  checked: '2026-12-13'
  expect:
  - you can provide secure access to your applications without requiring the use of
    a virtual private network (VPN)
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
A manufacturer connects its plant network to AWS for a production telemetry application. A second cloud environment is being added for analytics, and the original VPN design gives several broad office networks access to the VPC. Security operations needs resilient connectivity while limiting which users and workloads can reach each application.
:::

## What you need to know

### Choose connectivity for the network requirement

AWS Site-to-Site VPN provides an IPsec connection between a VPC or network and an external network. It can suit encrypted connectivity over the internet and can be deployed with multiple tunnels for availability. AWS Direct Connect provides a dedicated network connection from a location to AWS. It is often used for consistent private connectivity or higher throughput needs, with encryption requirements considered separately. Direct Connect is not itself a firewall and does not define which applications a connected network may access.

Transit Gateway acts as a central hub for routing among VPCs and on-premises connections. A hub can reduce the number of point-to-point attachments, but it also concentrates routing decisions. Route table associations and propagations should reflect trust zones. Avoid advertising every network to every attachment by default. Overlapping address ranges complicate routing and should be resolved or deliberately translated before connecting environments.

MAC Security (MACsec) protects supported point-to-point Ethernet links at the data link layer. It is relevant to certain Direct Connect connections where the service and physical location support it. It does not replace IP-layer filtering, identity checks, or application authorization. Choose the connection type based on availability, throughput, latency, encryption, and operational requirements, then add controls at the workload boundary.

### Separate network reachability from user access

A VPN establishes network connectivity. That does not automatically mean every person on the connected network should reach every application. AWS Verified Access provides access to applications without requiring a traditional VPN connection, evaluating configured access policies and identity and device context. It is appropriate for application access use cases where user and device context should affect authorization. It is not a general route replacement for every workload protocol.

Workload-to-workload paths still need network controls. A data center service may call an API in AWS, while an AWS worker may need a distinct path back to a plant database. Define direction and initiation clearly. Use security groups and network segmentation to restrict permitted service flows. For user access, use an identity-aware access pattern where it fits, then ensure network routes do not leave a broader bypass around it.

### Find and remove paths that exceed the requirement

Network Access Analyzer helps identify network paths to and from resources based on specified access scopes. Use it to test whether a resource is reachable from an internet gateway, a particular network, or another defined boundary. Amazon Inspector network reachability findings can identify exposure paths associated with supported resources. These findings are inputs to investigation, not automatic proof that a vulnerable application is exploitable.

Compare observed or modeled paths against the approved flow inventory. An access path may exist through a route, peering connection, transit gateway, internet gateway, load balancer, or security group. The path could be intentional but undocumented, or it could be stale. Determine the owner and business need before removal. A control that deletes a valid emergency path without an operational replacement can cause an outage.

### Design segmentation across hybrid environments

Create a trust-zone diagram showing on-premises networks, cloud VPCs, shared services, and external providers. Assign each connection a purpose, source range, destination range, protocol, owner, and review date. Keep management, production application, development, and partner traffic distinct. A shared routing hub should not erase those boundaries. Use separate route tables or attachments where needed, and avoid broad route propagation that creates accidental transitive reachability.

Hybrid controls require testing both routing directions and failure behavior. A redundant tunnel or link only helps if routes converge as expected and the remote network has a return route. Test failover during a controlled window. Verify DNS behavior separately because name resolution can direct clients to an unreachable or unintended endpoint. Use monitoring for tunnel state and application-level health, while recognizing that a green tunnel does not prove a specific service is reachable.

| Need | Candidate control | Security question |
|---|---|---|
| Encrypted connectivity over an IP network | Site-to-Site VPN | Which CIDRs and routes are exchanged, and how is failover tested? |
| Dedicated link to AWS | Direct Connect | What encryption and filtering controls protect the traffic? |
| Many VPC and external attachments | Transit Gateway | Which route table exposes each attachment to which networks? |
| User access to selected applications | Verified Access | Which identity and device context grants the application session? |
| Analyze unintended network paths | Network Access Analyzer | Which modeled path violates the approved flow inventory? |

## How it works in practice

The manufacturer starts with a connectivity requirement: plant controllers send telemetry to an AWS ingestion service, while only a named operations group can access a maintenance portal. The plant network must not initiate sessions to the analytics VPC. Engineers document separate CIDRs, application ports, owners, and data direction before choosing a connection.

For the plant-to-AWS path, the architecture team compares Site-to-Site VPN with Direct Connect. The existing site already has redundant internet connectivity and moderate bandwidth, so VPN is selected for the initial private routed connection. It uses two tunnels and routes only the plant telemetry source range to the ingestion subnets. The destination team ensures replies return through the expected connection. When throughput or predictable private transport becomes a requirement, the team can evaluate Direct Connect and separately document encryption and filtering controls.

The new analytics VPC attaches to a Transit Gateway. The network team places it in a route table that receives only the shared data service route it needs. It does not associate the analytics attachment with the plant route table. A security group on the ingestion interface accepts the telemetry listener only from the plant source range. A separate application group controls calls from the ingestion tier to analytics. This creates layered enforcement: route visibility limits paths, and security groups constrain the workloads that can use them.

A quarterly review uses Network Access Analyzer with scopes representing the approved external and internal boundaries. One result shows a legacy test instance can receive traffic from an internet gateway because its subnet route and security group permit a path. The instance owner confirms the test ended months earlier. The team removes the public path and verifies that the analyzer no longer reports it. Another finding involves an approved public load balancer, which is documented as an exception with an owner and review date rather than removed blindly.

During a planned tunnel failover, the operations team checks tunnel status, route selection, and a synthetic request from the plant to the ingestion endpoint. The application owner confirms that records arrive. The team also verifies that the analytics VPC still cannot initiate a connection to plant controllers. Both positive and negative tests are included in change evidence. This catches accidental route propagation that a simple “tunnel is up” metric would miss.



:::predict Evidence check: A partner service is reachable through a broad hybrid route, although the workload needs one managed service endpoint. How should the team reduce exposure?
Document the required source, destination, protocol, and service authorization, then use an appropriate private endpoint or PrivateLink path where supported. Inspect routes and security boundaries for remaining broad access, and use Network Access Analyzer to identify paths that violate the stated requirement.
:::

```oca-lab
{
  "id": "awsscs-024-private-path",
  "type": "branch",
  "title": "Review a hybrid service path",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A workload needs one supported managed service, but its hybrid route permits broad network reachability. What is the preferred design review?",
      "choices": [
        {
          "label": "Retain the broad hybrid route because the application already reaches the service.",
          "verdict": "avoid",
          "outcome": "The workload keeps access to unrelated destinations.",
          "explain": "A working request demonstrates connectivity. The review must also address the scope of the route."
        },
        {
          "label": "Assess a supported private endpoint path and scope routes and authorization to the required service.",
          "verdict": "best",
          "outcome": "The design narrows network reachability while retaining service authorization checks.",
          "explain": "Private connectivity can reduce exposure but does not grant service access by itself.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Network Access Analyzer identifies an unintended path from a partner subnet. What should the owner do?",
      "choices": [
        {
          "label": "Confirm the path is outside the requirement, adjust the responsible route or boundary, and rerun the analysis.",
          "verdict": "best",
          "outcome": "The review ties the remediation to the path and confirms the requirement afterward.",
          "explain": "A finding is a potential path to assess, and a rerun checks the revised design."
        },
        {
          "label": "Dismiss the unexpected path because recent flow logs show no matching traffic.",
          "verdict": "avoid",
          "outcome": "The partner subnet still has a possible route.",
          "explain": "A configuration finding describes potential reachability. Lack of observed traffic in a sample does not resolve it."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating VPN or Direct Connect as an authorization control. Use routes and workload filters to restrict network flows.
- Assuming a dedicated link provides encryption automatically. Check the selected service and link requirements.
- Advertising all routes through a transit hub. Limit route visibility to documented communication needs.
- Using a tunnel-up alert as the only health test. Verify a real application flow and expected return path.
- Removing a path from an analyzer finding without confirming ownership. Validate the business requirement and replacement path first.
- Confusing user application access with workload networking. Use identity-aware access for user sessions where suitable and separate workload controls.
:::

:::exam-lens Exam focus
- Select VPN, Direct Connect, and Transit Gateway based on topology and connection requirements.
- Recognize MACsec as link protection with a limited scope, not an application policy.
- Distinguish network connectivity from user authorization to an application.
- Use reachability analysis to identify paths that violate an approved access design.
- Segment hybrid routes and verify both failover and prohibited flows.
:::

## Summary

- Connectivity services create paths; they do not define every permitted application action.
- Transit routing must preserve trust boundaries through deliberate route tables.
- Verified Access addresses application access decisions for users, while workload flows need their own controls.
- Reachability tools help reveal paths that should be reviewed against business intent.
- Validate forward flow, return routing, failover, and negative cases.
